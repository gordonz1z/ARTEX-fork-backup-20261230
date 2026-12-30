package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Autumn-27/artex/db"
	"golang.org/x/crypto/bcrypt"
)

var companyPermissions = map[string]bool{
	"company.view": true, "task.view": true, "asset.view": true, "evidence.view": true,
	"finding.view": true, "finding.edit": true, "finding.status.manage": true,
	"report.view": true, "report.edit": true, "report.review": true, "report.status.manage": true,
	"jira.view": true, "jira.create": true, "jira.link": true,
}

func validCompanyPermissions(in []string) ([]string, bool) {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, p := range in {
		p = strings.TrimSpace(p)
		if !companyPermissions[p] {
			return nil, false
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out, true
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.m.pg.ListUsers()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	roles, err := s.m.pg.ListRoles()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	companies, err := s.companyStore().ListCompanies()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if users == nil {
		users = []map[string]any{}
	}
	if roles == nil {
		roles = []db.Role{}
	}
	if companies == nil {
		companies = []*db.CompanyWithScope{}
	}
	writeJSON(w, 200, map[string]any{"users": users, "roles": roles, "companies": companies, "permissions": companyPermissions})
}

func (s *Server) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
		IsAdmin     bool   `json:"is_admin"`
		Memberships []struct {
			CompanyID int64 `json:"company_id"`
			RoleID    int64 `json:"role_id"`
		} `json:"memberships"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "password encryption failed")
		return
	}
	u, err := s.m.pg.CreateUser(db.NewUser{Username: req.Username, DisplayName: strings.TrimSpace(req.DisplayName), PasswordHash: string(hash)})
	if err != nil {
		if errors.Is(err, db.ErrUsernameTaken) {
			writeErr(w, 409, "username already exists")
			return
		}
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.m.pg.SetMustChangePassword(u.ID, true); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if req.IsAdmin {
		if err := s.m.pg.SetGlobalAdmin(u.ID, true); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	for _, m := range req.Memberships {
		if err := s.m.pg.SetCompanyMembership(m.CompanyID, u.ID, m.RoleID); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
	}
	_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), nil, "user.create", "user", strconv.FormatInt(u.ID, 10), map[string]any{"username": u.Username, "is_admin": req.IsAdmin})
	writeJSON(w, 201, map[string]any{"id": u.ID, "username": u.Username})
}

func (s *Server) adminUpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, 400, "invalid id")
		return
	}
	var req struct {
		DisplayName *string `json:"display_name"`
		Disabled    *bool   `json:"disabled"`
		IsAdmin     *bool   `json:"is_admin"`
		Password    *string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if req.IsAdmin != nil {
		if err := s.m.pg.SetGlobalAdmin(id, *req.IsAdmin); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
	}
	if req.Disabled != nil {
		if *req.Disabled {
			if _, err := s.m.pg.DisableUser(id); err != nil {
				writeErr(w, 400, err.Error())
				return
			}
		} else if _, err := s.m.pg.EnableUser(id); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
	}
	if req.Password != nil {
		if msg := validatePassword(*req.Password); msg != "" {
			writeErr(w, 400, msg)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			writeErr(w, 500, "password encryption failed")
			return
		}
		ok, err := s.m.pg.SetUserPassword(id, string(hash))
		if err != nil || !ok {
			writeErr(w, 400, "could not set password")
			return
		}
		_ = s.m.pg.SetMustChangePassword(id, true)
		_, _ = s.m.pg.RevokeUserSessions(id)
	}
	_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), nil, "user.update", "user", strconv.FormatInt(id, 10), map[string]any{
		"disabled_changed": req.Disabled != nil, "admin_changed": req.IsAdmin != nil, "password_reset": req.Password != nil,
	})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) adminCreateRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad json")
		return
	}
	perms, ok := validCompanyPermissions(req.Permissions)
	if !ok {
		writeErr(w, 400, "unknown permission")
		return
	}
	role, err := s.m.pg.CreateCompanyRole(req.Name, req.Description, perms)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), nil, "role.create", "role", strconv.FormatInt(role.ID, 10), role)
	writeJSON(w, 201, role)
}

func (s *Server) adminUpdateRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, 400, "invalid id")
		return
	}
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad json")
		return
	}
	perms, ok := validCompanyPermissions(req.Permissions)
	if !ok {
		writeErr(w, 400, "unknown permission")
		return
	}
	role, err := s.m.pg.UpdateCompanyRole(id, req.Name, req.Description, perms)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, role)
}

func (s *Server) adminDeleteRole(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.m.pg.DeleteCompanyRole(id); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	w.WriteHeader(204)
}

func (s *Server) adminCompanyMembers(w http.ResponseWriter, r *http.Request) {
	companyID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	members, err := s.m.pg.CompanyMemberships(companyID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"members": members})
}

func (s *Server) adminSetCompanyMember(w http.ResponseWriter, r *http.Request) {
	companyID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		UserID int64 `json:"user_id"`
		RoleID int64 `json:"role_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad json")
		return
	}
	if err := s.m.pg.SetCompanyMembership(companyID, req.UserID, req.RoleID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, 404, "user, company or role not found")
			return
		}
		writeErr(w, 400, err.Error())
		return
	}
	_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), &companyID, "company.member.set", "user", strconv.FormatInt(req.UserID, 10), map[string]any{"role_id": req.RoleID})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) adminRemoveCompanyMember(w http.ResponseWriter, r *http.Request) {
	companyID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	userID, _ := strconv.ParseInt(r.PathValue("userId"), 10, 64)
	if err := s.m.pg.RemoveCompanyMembership(companyID, userID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), &companyID, "company.member.remove", "user", strconv.FormatInt(userID, 10), nil)
	w.WriteHeader(204)
}
