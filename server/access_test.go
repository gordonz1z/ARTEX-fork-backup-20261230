package server

import (
	"net/http/httptest"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestCompanyRouteGateFailsClosed(t *testing.T) {
	access := db.AccessProfile{Companies: map[int64]db.CompanyAccess{
		1: {Permissions: []string{"finding.view", "finding.status.manage"}},
	}}
	allowed := []struct{ method, path string }{
		{"GET", "/api/exploration/findings"},
		{"PATCH", "/api/exploration/findings/42"},
		{"POST", "/api/exploration/findings/bulk-status"},
	}
	for _, tc := range allowed {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		if !routeAllowed(r, access) {
			t.Errorf("%s %s should pass the route gate", tc.method, tc.path)
		}
	}
	denied := []struct{ method, path string }{
		{"GET", "/api/settings"},
		{"POST", "/api/llm"},
		{"POST", "/api/tasks"},
		{"GET", "/api/tasks/42/credentials"},
		{"GET", "/api/exploration/findings/retests/active"},
	}
	for _, tc := range denied {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		if routeAllowed(r, access) {
			t.Errorf("%s %s must remain administrator-only", tc.method, tc.path)
		}
	}
}

func TestJiraCloudSiteValidation(t *testing.T) {
	if got, err := validJiraCloudSite("https://Example.atlassian.net"); err != nil || got != "https://example.atlassian.net" {
		t.Fatalf("valid site = %q, %v", got, err)
	}
	for _, raw := range []string{
		"http://example.atlassian.net",
		"https://example.atlassian.net/path",
		"https://127.0.0.1",
		"https://user@example.atlassian.net",
	} {
		if _, err := validJiraCloudSite(raw); err == nil {
			t.Errorf("accepted unsafe Jira URL %q", raw)
		}
	}
}
