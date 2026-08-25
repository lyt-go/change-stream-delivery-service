package handler

import (
	"net/http"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/httpx"
)

func (s *Server) registerChangeEventRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/change-events", s.createChangeEvent)
	mux.HandleFunc("GET /api/change-events", s.listChangeEvent)
	mux.HandleFunc("GET /api/change-events/{id}", s.getChangeEvent)
	mux.HandleFunc("DELETE /api/change-events/{id}", s.deleteChangeEvent)
}

type createChangeEventRequest struct {
	TaskID    string `json:"task_id"`
	Table     string `json:"table"`
	Operation string `json:"operation"`
	Payload   string `json:"payload"`
	Timestamp int64  `json:"timestamp"`
}

func (s *Server) createChangeEvent(w http.ResponseWriter, r *http.Request) {
	var req createChangeEventRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateChangeEvent(model.ChangeEvent{TaskID: req.TaskID, Table: req.Table, Operation: req.Operation, Payload: req.Payload, Timestamp: req.Timestamp})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listChangeEvent(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ChangeEventFilter{
		TaskId:    r.URL.Query().Get("task_id"),
		Table:     r.URL.Query().Get("table"),
		Operation: r.URL.Query().Get("operation"),
	}
	items, total, err := s.svc.ListChangeEvents(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getChangeEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetChangeEvent(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteChangeEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteChangeEvent(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
