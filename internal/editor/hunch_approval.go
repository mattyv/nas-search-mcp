package editor

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

var hunchRequestToken = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// The store resolves the scope, selection and versions from the token. No
// owner form may widen the selection, even by adding a second request field.
func (s *server) hunchDeleteApproval(w http.ResponseWriter, r *http.Request) {
	// Keep the token out of even same-origin referrers while retaining Origin on POST.
	w.Header().Set("Referrer-Policy", "strict-origin")
	if r.ParseForm() != nil {
		s.problem(w, r, http.StatusBadRequest, "Invalid deletion request.")
		return
	}
	req := memoryapi.HunchRequest{Op: "delete_review"}
	values := r.Form
	fields := 1
	if r.Method == http.MethodPost {
		req.Op = "delete_apply"
		values = r.PostForm
		fields = 2
		if r.URL.RawQuery != "" || len(values["confirm"]) != 1 || values.Get("confirm") == "" {
			s.problem(w, r, http.StatusBadRequest, "Type the exact key or prefix for confirmation.")
			return
		}
		req.Confirm = values.Get("confirm")
	}
	req.DeleteToken = values.Get("request")
	if len(values) != fields || len(values["request"]) != 1 || !hunchRequestToken.MatchString(req.DeleteToken) {
		s.problem(w, r, http.StatusBadRequest, "Invalid deletion request.")
		return
	}
	result, err := s.store.Hunch(r.Context(), s.roots, req)
	switch {
	case errors.Is(err, memoryapi.ErrNotFound):
		s.problem(w, r, http.StatusGone, "This approval link expired or was already used. Request a new preview.")
	case errors.Is(err, memoryapi.ErrConflict):
		s.problem(w, r, http.StatusConflict, "The selection or its dependencies changed. Nothing was deleted. Request a new preview.")
	case errors.Is(err, memoryapi.ErrInvalid):
		s.problem(w, r, http.StatusBadRequest, "Check your confirmation. Go back and type the exact key or prefix.")
	case err != nil:
		s.fail(w, r, err)
	case req.Op == "delete_apply":
		s.render(w, r, http.StatusOK, "hunch-deletion", page{Title: "Deletion complete"})
	default:
		p := result.DeletePreview
		if p == nil || len(p.Items) == 0 {
			s.problem(w, r, http.StatusGone, "The preview is unavailable. Request a new preview.")
			return
		}
		s.render(w, r, http.StatusOK, "hunch-deletion", page{Title: "Review Hunch deletion", Data: map[string]any{
			"Preview": p, "Token": req.DeleteToken,
		}})
	}
}
