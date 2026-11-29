package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/TylerDurham/caisson/internal/auth"
	"github.com/TylerDurham/caisson/internal/web/views"
)

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, views.HomePage(*userFrom(r.Context())))
}

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	needsSetup, err := s.auth.NeedsSetup(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if needsSetup {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}
	next := r.URL.Query().Get("next")
	if userFrom(r.Context()) != nil {
		http.Redirect(w, r, safeNext(next), http.StatusSeeOther)
		return
	}
	s.render(w, r, http.StatusOK, views.LoginPage(views.LoginForm{Next: next}))
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	form := views.LoginForm{Email: r.PostFormValue("email"), Next: r.PostFormValue("next")}

	if !s.loginLimiter.allow(clientIP(r)) {
		form.Error = "Too many sign-in attempts. Wait a minute and try again."
		s.render(w, r, http.StatusTooManyRequests, views.LoginPage(form))
		return
	}

	token, user, err := s.auth.Login(r.Context(), form.Email, r.PostFormValue("password"), r.UserAgent())
	if errors.Is(err, auth.ErrInvalidCredentials) {
		s.log.Info("sign-in failed", "email", auth.NormalizeEmail(form.Email), "ip", clientIP(r))
		form.Error = "Incorrect email address or password."
		s.render(w, r, http.StatusUnauthorized, views.LoginPage(form))
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.log.Info("signed in", "user_id", user.ID)
	setSessionCookie(w, r, token)
	http.Redirect(w, r, safeNext(form.Next), http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.auth.Logout(r.Context(), c.Value); err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	clearSessionCookie(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) handleSetupForm(w http.ResponseWriter, r *http.Request) {
	needsSetup, err := s.auth.NeedsSetup(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if !needsSetup {
		http.NotFound(w, r)
		return
	}
	s.render(w, r, http.StatusOK, views.SetupPage(views.SetupForm{}))
}

func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	form := views.SetupForm{
		Name:  strings.TrimSpace(r.PostFormValue("name")),
		Email: strings.TrimSpace(r.PostFormValue("email")),
	}
	switch {
	case form.Name == "":
		form.Error = "Enter your name."
	case !strings.Contains(form.Email, "@"):
		form.Error = "Enter a valid email address."
	}
	if form.Error != "" {
		s.render(w, r, http.StatusUnprocessableEntity, views.SetupPage(form))
		return
	}

	token, user, err := s.auth.CreateFirstAdmin(r.Context(), form.Name, form.Email, r.PostFormValue("password"), r.UserAgent())
	switch {
	case errors.Is(err, auth.ErrAlreadySetUp):
		http.NotFound(w, r)
		return
	case errors.Is(err, auth.ErrPasswordTooShort), errors.Is(err, auth.ErrPasswordTooLong), errors.Is(err, auth.ErrEmailTaken):
		form.Error = capitalize(err.Error()) + "."
		s.render(w, r, http.StatusUnprocessableEntity, views.SetupPage(form))
		return
	case err != nil:
		s.serverError(w, r, err)
		return
	}
	s.log.Info("first-run setup complete", "user_id", user.ID)
	setSessionCookie(w, r, token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
