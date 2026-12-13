package hub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSaaSAuthCheckKnowledgeExportDoesNotForwardContributorRegistrationToken(t *testing.T) {
	hits := withBearerProbeServer(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"login": "should-not-be-called"})
	})
	cleanupDirs := helperSetupTempDirs(t)
	defer cleanupDirs()
	s := newHandlerHub()

	req := httptest.NewRequest(http.MethodGet, "/api/saas/auth-check?hive=test-hive", nil)
	req.Header.Set("X-Original-URI", "/api/knowledge/export")
	// Contributor registration token: no GitHub token prefix.
	// Bug: forwarded to api.github.com/user as a Bearer credential.
	req.Header.Set("Authorization", "Bearer hive-reg-token-xyz")

	rec := httptest.NewRecorder()
	s.handleSaaSAuthCheck(rec, req)

	// /api/knowledge/export is public: 200, no identity headers for bad token.
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK (public path), got %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Hive-User"); got != "" {
		t.Fatalf("contributor token resolved to user %q; want anonymous", got)
	}
	if got := *hits; got != 0 {
		t.Fatalf("Expected 0 GitHub API calls (contributor token must not be forwarded), got %d", got)
	}
}
