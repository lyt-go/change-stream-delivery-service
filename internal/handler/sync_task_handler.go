package handler

import (
	"net/http"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/httpx"
)

func (s *Server) registerSyncTaskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/sync-tasks", s.createSyncTask)
	mux.HandleFunc("GET /api/sync-tasks", s.listSyncTask)
	mux.HandleFunc("GET /api/sync-tasks/{id}", s.getSyncTask)
	mux.HandleFunc("PUT /api/sync-tasks/{id}", s.updateSyncTask)
	mux.HandleFunc("DELETE /api/sync-tasks/{id}", s.deleteSyncTask)
	mux.HandleFunc("PATCH /api/sync-tasks/{id}/status", s.transitionSyncTask)
}

type createSyncTaskRequest struct {
	Name        string `json:"name"`
	SourceID    string `json:"source_id"`
	TargetID    string `json:"target_id"`
	Schedule    string `json:"schedule"`
	TableFilter string `json:"table_filter"`
}

func (s *Server) createSyncTask(w http.ResponseWriter, r *http.Request) {
	var req createSyncTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateSyncTask(model.SyncTask{Name: req.Name, SourceID: req.SourceID, TargetID: req.TargetID, Schedule: req.Schedule, TableFilter: req.TableFilter})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listSyncTask(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SyncTaskFilter{
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListSyncTasks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSyncTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetSyncTask(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateSyncTaskRequest struct {
	Name        string `json:"name"`
	SourceID    string `json:"source_id"`
	TargetID    string `json:"target_id"`
	Schedule    string `json:"schedule"`
	TableFilter string `json:"table_filter"`
}

func (s *Server) updateSyncTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateSyncTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateSyncTask(id, model.SyncTask{Name: req.Name, SourceID: req.SourceID, TargetID: req.TargetID, Schedule: req.Schedule, TableFilter: req.TableFilter})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteSyncTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSyncTask(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionSyncTaskRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionSyncTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionSyncTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionSyncTask(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
