package handler

import (
	"net/http"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/httpx"
)

func (s *Server) registerCheckpointRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/checkpoints", s.createCheckpoint)
	mux.HandleFunc("GET /api/checkpoints", s.listCheckpoint)
	mux.HandleFunc("GET /api/checkpoints/{id}", s.getCheckpoint)
	mux.HandleFunc("PUT /api/checkpoints/{id}", s.updateCheckpoint)
	mux.HandleFunc("DELETE /api/checkpoints/{id}", s.deleteCheckpoint)
	mux.HandleFunc("PATCH /api/checkpoints/{id}/status", s.transitionCheckpoint)
}

type createCheckpointRequest struct {
	TaskID   string `json:"task_id"`
	Position string `json:"position"`
	Sequence int64  `json:"sequence"`
}

func (s *Server) createCheckpoint(w http.ResponseWriter, r *http.Request) {
	var req createCheckpointRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateCheckpoint(model.Checkpoint{TaskID: req.TaskID, Position: req.Position, Sequence: req.Sequence})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listCheckpoint(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CheckpointFilter{
		Status: r.URL.Query().Get("status"),
		TaskId: r.URL.Query().Get("task_id"),
	}
	items, total, err := s.svc.ListCheckpoints(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCheckpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetCheckpoint(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateCheckpointRequest struct {
	TaskID   string `json:"task_id"`
	Position string `json:"position"`
	Sequence int64  `json:"sequence"`
}

func (s *Server) updateCheckpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCheckpointRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateCheckpoint(id, model.Checkpoint{TaskID: req.TaskID, Position: req.Position, Sequence: req.Sequence})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteCheckpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCheckpoint(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionCheckpointRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionCheckpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionCheckpointRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionCheckpoint(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
