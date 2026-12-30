package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

var jiraProjectKeyRE = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,19}$`)

func validJiraCloudSite(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("Jira site must be an https://<site>.atlassian.net URL without a path")
	}
	if !strings.HasSuffix(strings.ToLower(u.Hostname()), ".atlassian.net") || u.Port() != "" {
		return "", errors.New("only Jira Cloud *.atlassian.net sites are supported")
	}
	return "https://" + strings.ToLower(u.Hostname()), nil
}

type jiraCloudClient struct {
	site, email, token string
	http               *http.Client
}

func newJiraCloudClient(site, email, token string) *jiraCloudClient {
	return &jiraCloudClient{
		site: strings.TrimSuffix(site, "/"), email: email, token: token,
		http: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *jiraCloudClient) do(method, path string, body any) (map[string]any, int, error) {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.site+path, rd)
	if err != nil {
		return nil, 0, err
	}
	req.SetBasicAuth(c.email, c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return out, resp.StatusCode, fmt.Errorf("Jira returned HTTP %d", resp.StatusCode)
	}
	return out, resp.StatusCode, nil
}

func (s *Server) jiraClient() (*jiraCloudClient, string, error) {
	site, ok, err := s.m.pg.GetSetting(db.JiraSiteSetting)
	if err != nil || !ok || strings.TrimSpace(site) == "" {
		return nil, "", errors.New("Jira Cloud is not configured")
	}
	email, ok, err := s.m.pg.GetSetting(db.JiraEmailSetting)
	if err != nil || !ok || strings.TrimSpace(email) == "" {
		return nil, "", errors.New("Jira Cloud is not configured")
	}
	token, ok, err := s.m.pg.GetSetting(db.JiraTokenSetting)
	if err != nil || !ok || strings.TrimSpace(token) == "" {
		return nil, "", errors.New("Jira Cloud is not configured")
	}
	site, err = validJiraCloudSite(site)
	if err != nil {
		return nil, "", err
	}
	return newJiraCloudClient(site, strings.TrimSpace(email), token), site, nil
}

func (s *Server) adminJiraConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		site, _, _ := s.m.pg.GetSetting(db.JiraSiteSetting)
		email, _, _ := s.m.pg.GetSetting(db.JiraEmailSetting)
		configured, _, _ := s.m.pg.GetSetting(db.JiraTokenSetting)
		writeJSON(w, 200, map[string]any{"site_url": site, "email": email, "configured": configured != "",
			"api_token": map[bool]string{true: "••••••••", false: ""}[configured != ""]})
		return
	}
	var req struct {
		SiteURL  string `json:"site_url"`
		Email    string `json:"email"`
		APIToken string `json:"api_token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		writeErr(w, 400, "bad json")
		return
	}
	site, err := validJiraCloudSite(req.SiteURL)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if strings.TrimSpace(req.Email) == "" {
		writeErr(w, 400, "Jira account email is required")
		return
	}
	if err := s.m.pg.SetSetting(db.JiraSiteSetting, site); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := s.m.pg.SetSetting(db.JiraEmailSetting, strings.TrimSpace(req.Email)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if token := strings.TrimSpace(req.APIToken); token != "" && token != "••••••••" {
		if err := s.m.pg.SetSetting(db.JiraTokenSetting, token); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), nil, "jira.configure", "jira", "cloud", map[string]any{"site_url": site})
	writeJSON(w, 200, map[string]any{"ok": true, "site_url": site, "configured": true})
}

func (s *Server) adminJiraTest(w http.ResponseWriter, r *http.Request) {
	c, _, err := s.jiraClient()
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	me, _, err := c.do(http.MethodGet, "/rest/api/3/myself", nil)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "account": me["displayName"], "email": me["emailAddress"]})
}

func (s *Server) adminCompanyJira(w http.ResponseWriter, r *http.Request) {
	companyID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if r.Method == http.MethodGet {
		p, err := s.m.pg.CompanyJiraProject(companyID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"mapping": p})
		return
	}
	var req struct {
		ProjectKey    string `json:"project_key"`
		IssueTypeName string `json:"issue_type_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad json")
		return
	}
	req.ProjectKey = strings.ToUpper(strings.TrimSpace(req.ProjectKey))
	req.IssueTypeName = strings.TrimSpace(req.IssueTypeName)
	if !jiraProjectKeyRE.MatchString(req.ProjectKey) || req.IssueTypeName == "" {
		writeErr(w, 400, "a valid Jira project key and issue type are required")
		return
	}
	c, _, err := s.jiraClient()
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if _, _, err := c.do(http.MethodGet, "/rest/api/3/project/"+url.PathEscape(req.ProjectKey), nil); err != nil {
		writeErr(w, 502, "Jira project cannot be read: "+err.Error())
		return
	}
	if err := s.m.pg.SetCompanyJiraProject(companyID, req.ProjectKey, req.IssueTypeName, req.IssueTypeName, principalID(r)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) jiraFindingCompany(r *http.Request, findingID, companyID int64, permission string) bool {
	if !s.canAccessFinding(r, findingID, permission) {
		return false
	}
	companies, err := s.m.pg.FindingCompanyIDs(findingID)
	if err != nil {
		return false
	}
	for _, id := range companies {
		if id == companyID {
			access, ok := requestAccess(r)
			return !ok || access.Has(companyID, permission)
		}
	}
	return false
}

func (s *Server) jiraFindingLinks(w http.ResponseWriter, r *http.Request) {
	findingID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	access, ok := requestAccess(r)
	if !ok {
		writeErr(w, 500, "missing access context")
		return
	}
	if r.Method == http.MethodGet {
		companies, _ := s.m.pg.FindingCompanyIDs(findingID)
		allowed := false
		for _, id := range companies {
			if access.Has(id, "jira.view") {
				allowed = true
			}
		}
		if !allowed && !access.IsAdmin {
			writeErr(w, 403, "Forbidden")
			return
		}
		links, err := s.m.pg.FindingJiraLinks(findingID)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"links": links})
		return
	}
	var req struct {
		Action      string `json:"action"`
		CompanyID   int64  `json:"company_id"`
		Summary     string `json:"summary"`
		Description string `json:"description"`
		IssueKey    string `json:"issue_key"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&req); err != nil {
		writeErr(w, 400, "bad json")
		return
	}
	permission := "jira.create"
	if req.Action == "link" {
		permission = "jira.link"
	}
	if !s.jiraFindingCompany(r, findingID, req.CompanyID, permission) {
		writeErr(w, 403, "Forbidden")
		return
	}
	mapping, err := s.m.pg.CompanyJiraProject(req.CompanyID)
	if err != nil || mapping == nil {
		writeErr(w, 400, "this company has no Jira project mapping")
		return
	}
	c, site, err := s.jiraClient()
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	issueKey := strings.ToUpper(strings.TrimSpace(req.IssueKey))
	var issueURL string
	switch req.Action {
	case "create":
		req.Summary = strings.TrimSpace(req.Summary)
		if req.Summary == "" || len([]rune(req.Summary)) > 240 || len([]rune(req.Description)) > 30000 {
			writeErr(w, 400, "summary is required and issue text is too long")
			return
		}
		payload := map[string]any{"fields": map[string]any{
			"project":   map[string]any{"key": mapping.ProjectKey},
			"issuetype": map[string]any{"name": mapping.IssueTypeName},
			"summary":   req.Summary,
			"description": map[string]any{"type": "doc", "version": 1, "content": []any{
				map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": req.Description}}},
			}},
		}}
		out, _, err := c.do(http.MethodPost, "/rest/api/3/issue", payload)
		if err != nil {
			_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), &req.CompanyID, "jira.create_failed", "finding", strconv.FormatInt(findingID, 10), map[string]any{"error": err.Error()})
			writeErr(w, 502, err.Error())
			return
		}
		issueKey, _ = out["key"].(string)
		if issueKey == "" {
			writeErr(w, 502, "Jira returned no issue key")
			return
		}
		issueURL = site + "/browse/" + url.PathEscape(issueKey)
	case "link":
		if !regexp.MustCompile(`^[A-Z][A-Z0-9_]+-[0-9]+$`).MatchString(issueKey) {
			writeErr(w, 400, "issue key is invalid")
			return
		}
		out, _, err := c.do(http.MethodGet, "/rest/api/3/issue/"+url.PathEscape(issueKey)+"?fields=project", nil)
		if err != nil {
			writeErr(w, 502, "Jira issue cannot be read: "+err.Error())
			return
		}
		projectKey := ""
		if fields, ok := out["fields"].(map[string]any); ok {
			if project, ok := fields["project"].(map[string]any); ok {
				projectKey, _ = project["key"].(string)
			}
		}
		if projectKey != mapping.ProjectKey {
			writeErr(w, 400, "issue is not in this company's mapped Jira project")
			return
		}
		issueURL = site + "/browse/" + url.PathEscape(issueKey)
	default:
		writeErr(w, 400, "action must be create or link")
		return
	}
	link, err := s.m.pg.AddJiraLink(findingID, req.CompanyID, principalID(r), site, issueKey, issueURL, mapping.ProjectKey, mapping.IssueTypeID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.m.pg.AuditSecurity(principalID(r), principalUsername(r), &req.CompanyID, "jira."+req.Action, "finding", strconv.FormatInt(findingID, 10), map[string]any{"issue_key": issueKey})
	writeJSON(w, 201, link)
}

func (s *Server) jiraDeleteLink(w http.ResponseWriter, r *http.Request) {
	findingID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	linkID, _ := strconv.ParseInt(r.PathValue("linkId"), 10, 64)
	if !s.canAccessFinding(r, findingID, "jira.link") {
		writeErr(w, 403, "Forbidden")
		return
	}
	ok, err := s.m.pg.DeleteJiraLink(findingID, linkID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if !ok {
		writeErr(w, 404, "Jira link not found")
		return
	}
	w.WriteHeader(204)
}

func jiraReason(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
