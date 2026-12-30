package server

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/Autumn-27/artex/db"
)

type accessKey struct{}

func withAccess(r *http.Request, access db.AccessProfile) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), accessKey{}, access))
}

func requestAccess(r *http.Request) (db.AccessProfile, bool) {
	a, ok := r.Context().Value(accessKey{}).(db.AccessProfile)
	return a, ok
}

func principalUsername(r *http.Request) string {
	p, _ := requestPrincipal(r)
	return p.Username
}

func principalID(r *http.Request) int64 {
	p, _ := requestPrincipal(r)
	return p.UserID
}

var (
	findingResourceRE = regexp.MustCompile(`^/api/exploration/findings/[0-9]+(?:/.*)?$`)
	findingRouteRE    = regexp.MustCompile(`^/api/exploration/findings/([0-9]+)(?:/(.*))?$`)
	companyResourceRE = regexp.MustCompile(`^/api/companies/[0-9]+(?:/.*)?$`)
	taskResourceRE    = regexp.MustCompile(`^/api/tasks/[^/]+$`)
)

// allowCompanyRoute is the deny-by-default gate for non-admin users. It only
// admits the company-scoped read and editing surfaces. Resource handlers must
// still verify that the concrete task/finding belongs only to companies where
// the permission is held. Everything not named here remains Admin-only.
func allowCompanyRoute(r *http.Request, access db.AccessProfile) bool {
	p := r.URL.Path
	if p == "/api/me" {
		return true
	}
	switch {
	case r.Method == http.MethodGet && p == "/api/companies":
		return access.HasAny("company.view")
	case r.Method == http.MethodGet && companyResourceRE.MatchString(p):
		return access.HasAny("company.view")
	case r.Method == http.MethodGet && (p == "/api/tasks" || taskResourceRE.MatchString(p)):
		return access.HasAny("task.view")
	case r.Method == http.MethodGet && p == "/api/task-categories":
		return access.HasAny("task.view")
	case r.Method == http.MethodGet && (p == "/api/exploration/findings" ||
		findingResourceRE.MatchString(p) ||
		p == "/api/exploration/findings/groups" ||
		p == "/api/exploration/findings/asset-tree" ||
		p == "/api/exploration/findings/stats"):
		return access.HasAny("finding.view")
	case r.Method == http.MethodPatch && findingResourceRE.MatchString(p):
		return access.HasAny("finding.edit") || access.HasAny("finding.status.manage") ||
			access.HasAny("report.status.manage") || access.HasAny("report.review")
	case r.Method == http.MethodPost && p == "/api/exploration/findings/bulk-status":
		return access.HasAny("finding.status.manage")
	case r.Method == http.MethodPost && p == "/api/exploration/findings/bulk-report-state":
		return access.HasAny("report.status.manage") || access.HasAny("report.review")
	case r.Method == http.MethodGet && (p == "/api/report" || strings.HasPrefix(p, "/api/report?")):
		return access.HasAny("report.view")
	case strings.HasPrefix(p, "/api/jira/"):
		return access.HasAny("jira.view") || access.HasAny("jira.create") || access.HasAny("jira.link")
	}
	return false
}

func (s *Server) resourceRouteAllowed(r *http.Request, access db.AccessProfile) bool {
	if access.IsAdmin || s.m == nil || s.m.pg == nil {
		return true
	}
	m := findingRouteRE.FindStringSubmatch(r.URL.Path)
	if len(m) > 0 {
		findingID, _ := strconv.ParseInt(m[1], 10, 64)
		subpath := ""
		if len(m) > 2 {
			subpath = m[2]
		}
		permission := "finding.view"
		if strings.HasPrefix(subpath, "traffic") || strings.HasPrefix(subpath, "retests") {
			permission = "evidence.view"
		}
		return s.canAccessFinding(r, findingID, permission)
	}
	return true
}

// routePermissionResult is split out so tests can assert the fail-closed route
// gate without an HTTP server.
func routeAllowed(r *http.Request, access db.AccessProfile) bool {
	return access.IsAdmin || allowCompanyRoute(r, access)
}

func (s *Server) canAccessFinding(r *http.Request, findingID int64, permission string) bool {
	access, ok := requestAccess(r)
	if !ok || access.IsAdmin {
		return true
	}
	if s.m == nil || s.m.pg == nil {
		return false
	}
	companies, err := s.m.pg.FindingCompanyIDs(findingID)
	return err == nil && access.CanAccessAll(companies, permission)
}

func (s *Server) canAccessTask(r *http.Request, taskID int64, permission string) bool {
	access, ok := requestAccess(r)
	if !ok || access.IsAdmin {
		return true
	}
	if s.m == nil || s.m.pg == nil {
		return false
	}
	companies, err := s.m.pg.TaskCompanyIDs(taskID)
	return err == nil && access.CanAccessAll(companies, permission)
}

// sanitizeFinding removes raw evidence for roles without evidence.view. A
// Viewer additionally sees report content only after review accepted it.
func (s *Server) sanitizeFinding(r *http.Request, findingID int64, dto *FindingDTO) {
	access, ok := requestAccess(r)
	if !ok || access.IsAdmin || s.m == nil || s.m.pg == nil || dto == nil {
		return
	}
	companies, err := s.m.pg.FindingCompanyIDs(findingID)
	if err != nil {
		dto.Evidence = ""
		dto.Report = ""
		dto.TrafficBindings = nil
		return
	}
	for _, companyID := range companies {
		if !access.Has(companyID, "evidence.view") {
			dto.Evidence = ""
			dto.VerificationNote = ""
			dto.Counterevidence = ""
			dto.ConfidenceRationale = ""
			dto.TrafficBindings = nil
		}
		if access.Companies[companyID].RoleSlug == "viewer" && dto.ReportState != "accepted" {
			dto.Report = ""
			dto.ReportStale = false
		}
	}
}

func (s *Server) attachFindingPermissions(r *http.Request, findingID int64, dto *FindingDTO) {
	if dto == nil {
		return
	}
	access, ok := requestAccess(r)
	if !ok {
		return
	}
	if s.m == nil || s.m.pg == nil {
		return
	}
	companyIDs, err := s.m.pg.FindingCompanyIDs(findingID)
	if err != nil {
		return
	}
	if access.IsAdmin {
		dto.Permissions = []string{"*"}
		for _, companyID := range companyIDs {
			dto.AccessCompanies = append(dto.AccessCompanies, db.CompanyAccess{
				CompanyID: companyID, RoleName: "Admin", RoleSlug: "admin", Permissions: []string{"*"},
			})
		}
		return
	}
	for permission := range companyPermissions {
		allowed := len(companyIDs) > 0
		for _, companyID := range companyIDs {
			if !access.Has(companyID, permission) {
				allowed = false
				break
			}
		}
		if allowed {
			dto.Permissions = append(dto.Permissions, permission)
		}
	}
	for _, companyID := range companyIDs {
		if ca, ok := access.Companies[companyID]; ok {
			dto.AccessCompanies = append(dto.AccessCompanies, ca)
		}
	}
}
