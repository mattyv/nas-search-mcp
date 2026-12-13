package oauth

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHunchApprovalBrowserTarget(t *testing.T) {
	target := "/hunch/approve?request=" + strings.Repeat("a", 43)
	for _, tc := range []struct {
		url   string
		valid bool
	}{
		{target, true}, {target + "a", false}, {target + "&extra=1", false}, {target + "&request=a", false},
		{"/hunch/approve", false}, {"/hunch/delete?request=" + strings.Repeat("a", 43), false},
	} {
		got, ok := browserTarget(httptest.NewRequest("GET", tc.url, nil))
		if ok != tc.valid || ok && got != tc.url {
			t.Errorf("browserTarget(%s)=%q,%t", tc.url, got, ok)
		}
	}
}
