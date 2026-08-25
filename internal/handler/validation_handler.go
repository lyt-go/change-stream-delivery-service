package handler

import (
	"net/http"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/httpx"
)

func (s *Server) registerValidationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/validations", s.createValidation)
	mux.HandleFunc("GET /api/validations", s.listValidation)
	mux.HandleFunc("GET /api/validations/{id}", s.getValidation)
	mux.HandleFunc("PUT /api/validations/{id}", s.updateValidation)
	mux.HandleFunc("DELETE /api/validations/{id}", s.deleteValidation)
	mux.HandleFunc("PATCH /api/validations/{id}/status", s.transitionValidation)
}

type createValidationRequest struct {
	TaskID    string `json:"task_id"`
	Type      string `json:"type"`
	Threshold int    `json:"threshold"`
	Expected  int64  `json:"expected"`
}

func (s *Server) createValidation(w http.ResponseWriter, r *http.Request) {
	var req createValidationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateValidation(model.Validation{TaskID: req.TaskID, Type: req.Type, Threshold: req.Threshold, Expected: req.Expected})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listValidation(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ValidationFilter{
		Type:   r.URL.Query().Get("type"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListValidations(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getValidation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetValidation(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateValidationRequest struct {
	TaskID    string `json:"task_id"`
	Type      string `json:"type"`
	Threshold int    `json:"threshold"`
	Expected  int64  `json:"expected"`
}

func (s *Server) updateValidation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateValidationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateValidation(id, model.Validation{TaskID: req.TaskID, Type: req.Type, Threshold: req.Threshold, Expected: req.Expected})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteValidation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteValidation(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionValidationRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionValidation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionValidationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionValidation(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
