package handler

import (
	"net/http"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/httpx"
)

func (s *Server) registerTargetRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/targets", s.createTarget)
	mux.HandleFunc("GET /api/targets", s.listTarget)
	mux.HandleFunc("GET /api/targets/{id}", s.getTarget)
	mux.HandleFunc("PUT /api/targets/{id}", s.updateTarget)
	mux.HandleFunc("DELETE /api/targets/{id}", s.deleteTarget)
	mux.HandleFunc("PATCH /api/targets/{id}/status", s.transitionTarget)
}

type createTargetRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Endpoint string `json:"endpoint"`
	Region   string `json:"region"`
}

func (s *Server) createTarget(w http.ResponseWriter, r *http.Request) {
	var req createTargetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateTarget(model.Target{Name: req.Name, Type: req.Type, Endpoint: req.Endpoint, Region: req.Region})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listTarget(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TargetFilter{
		Type:   r.URL.Query().Get("type"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListTargets(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTarget(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	x, err := s.svc.GetTarget(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

type updateTargetRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Endpoint string `json:"endpoint"`
	Region   string `json:"region"`
}

func (s *Server) updateTarget(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateTargetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateTarget(id, model.Target{Name: req.Name, Type: req.Type, Endpoint: req.Endpoint, Region: req.Region})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteTarget(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteTarget(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionTargetRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionTarget(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionTargetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionTarget(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
