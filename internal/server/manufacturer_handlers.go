package server

import (
	"net/http"

	"github.com/TylerDurham/caisson/internal/web/views"
)

func (s *Server) handleManufacturerForm(w http.ResponseWriter, r *http.Request) {

}

func (s *Server) handleManufacturerPage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	record, err := s.queries.GetManufacturerBySlug(r.Context(), slug)

	if err != nil {
		s.serverError(w, r, err)
		return
	}

	model := views.MFGsPageModel{
		Record: record,
	}
	s.render(w, r, http.StatusOK, views.MFGPage(model))
}

func (s *Server) handleManufacturersPage(w http.ResponseWriter, r *http.Request) {
	table, err := s.queries.ListManufacturers(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	model := views.MFGsPageModel{
		Table: table,
	}

	s.render(w, r, http.StatusOK, views.MFGsPage(model))
}
