package routineweb

import (
	"context"
	"net/http"
)

// GoogleLink is only installed behind the private parent identity check.
type GoogleLink interface {
	LinkGoogle(ctx context.Context, clientID, secret, refresh, calendarID string) error
	UnlinkGoogle() error
}

func (s *server) googleConnection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Use the calendar setup helper.", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.RawQuery != "" {
		badForm(w)
		return
	}
	if !s.readForm(w, r) {
		return
	}
	fields := r.PostForm
	for _, values := range fields {
		if len(values) != 1 || values[0] == "" {
			badForm(w)
			return
		}
	}
	switch {
	case fields.Get("action") == "connect" && len(fields) == 5:
		id, secret, refresh, calendar := fields.Get("client_id"), fields.Get("client_secret"), fields.Get("refresh_token"), fields.Get("calendar_id")
		if id == "" || secret == "" || refresh == "" || calendar == "" {
			badForm(w)
			return
		}
		if err := s.google.LinkGoogle(r.Context(), id, secret, refresh, calendar); err != nil {
			http.Error(w, "Could not verify and save Google Calendar access.", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case fields.Get("action") == "disconnect" && len(fields) == 1:
		if err := s.google.UnlinkGoogle(); err != nil {
			unavailable(w)
			return
		}
		http.Redirect(w, r, calendarPath, http.StatusSeeOther)
	default:
		badForm(w)
	}
}
