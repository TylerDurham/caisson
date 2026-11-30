package server

import (
	"errors"
	"net/http"

	"github.com/TylerDurham/caisson/internal/web/views"
	"github.com/jackc/pgx/v5"
)

func (s *Server) handleManufacturerForm(w http.ResponseWriter, r *http.Request) {

}

func (s *Server) handleManufacturerPage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	record, err := s.queries.GetManufacturerBySlug(r.Context(), slug)

	switch {
	case errors.Is(err, pgx.ErrNoRows):
		http.NotFound(w, r)
		return
	case err != nil:
		s.serverError(w, r, err)
		return
	}

	model := views.MFGsPageModel{
		Record: record,
		User:   *userFrom(r.Context()),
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
		User:  *userFrom(r.Context()),
		Table: table,
	}

	s.render(w, r, http.StatusOK, views.MFGsPage(model))
}
