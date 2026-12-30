package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	JiraSiteSetting  = "jira_cloud_site_url"
	JiraEmailSetting = "jira_cloud_email"
	JiraTokenSetting = "jira_cloud_api_token"
)

// CompanyJiraProject maps a company to the only Jira project its users may
// create or link issues in.
type CompanyJiraProject struct {
	CompanyID     int64     `json:"company_id"`
	ProjectKey    string    `json:"project_key"`
	IssueTypeID   string    `json:"issue_type_id"`
	IssueTypeName string    `json:"issue_type_name"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (d *DB) SetCompanyJiraProject(companyID int64, projectKey, issueTypeID, issueTypeName string, userID int64) error {
	_, err := d.Exec(`INSERT INTO company_jira_projects(company_id,project_key,issue_type_id,issue_type_name,updated_by)
VALUES($1,$2,$3,$4,$5)
ON CONFLICT(company_id) DO UPDATE SET project_key=EXCLUDED.project_key,issue_type_id=EXCLUDED.issue_type_id,
issue_type_name=EXCLUDED.issue_type_name,updated_by=EXCLUDED.updated_by,updated_at=now()`,
		companyID, projectKey, issueTypeID, issueTypeName, userID)
	return err
}

func (d *DB) CompanyJiraProject(companyID int64) (*CompanyJiraProject, error) {
	var p CompanyJiraProject
	err := d.QueryRow(`SELECT company_id,project_key,issue_type_id,issue_type_name,updated_at
FROM company_jira_projects WHERE company_id=$1`, companyID).Scan(&p.CompanyID, &p.ProjectKey, &p.IssueTypeID, &p.IssueTypeName, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

// JiraLink is a follow-up issue attached to a finding. It is a link only; no
// synchronisation state is stored.
type JiraLink struct {
	ID          int64     `json:"id"`
	FindingID   int64     `json:"finding_id"`
	CompanyID   int64     `json:"company_id"`
	SiteURL     string    `json:"site_url"`
	IssueKey    string    `json:"issue_key"`
	IssueURL    string    `json:"issue_url"`
	ProjectKey  string    `json:"project_key"`
	IssueTypeID string    `json:"issue_type_id"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

func (d *DB) AddJiraLink(findingID, companyID, actorID int64, siteURL, issueKey, issueURL, projectKey, issueTypeID string) (*JiraLink, error) {
	var existingFinding int64
	err := d.QueryRow(`SELECT finding_id FROM finding_jira_links WHERE site_url=$1 AND issue_key=$2`, siteURL, issueKey).Scan(&existingFinding)
	if err == nil && existingFinding != findingID {
		return nil, fmt.Errorf("Jira issue %s is already linked to another finding", issueKey)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if existingFinding == findingID {
		links, err := d.FindingJiraLinks(findingID)
		if err != nil {
			return nil, err
		}
		for i := range links {
			if links[i].IssueKey == issueKey && links[i].SiteURL == siteURL {
				return &links[i], nil
			}
		}
	}
	var l JiraLink
	err = d.QueryRow(`INSERT INTO finding_jira_links(finding_id,company_id,site_url,issue_key,issue_url,project_key,issue_type_id,created_by)
VALUES($1,$2,$3,$4,$5,$6,$7,$8)
RETURNING id,finding_id,company_id,site_url,issue_key,issue_url,project_key,issue_type_id,created_at`,
		findingID, companyID, siteURL, issueKey, issueURL, projectKey, issueTypeID, actorID).
		Scan(&l.ID, &l.FindingID, &l.CompanyID, &l.SiteURL, &l.IssueKey, &l.IssueURL, &l.ProjectKey, &l.IssueTypeID, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	_ = d.QueryRow(`SELECT COALESCE(u.username,'') FROM finding_jira_links l LEFT JOIN users u ON u.id=l.created_by WHERE l.id=$1`, l.ID).Scan(&l.CreatedBy)
	return &l, nil
}

func (d *DB) FindingJiraLinks(findingID int64) ([]JiraLink, error) {
	rows, err := d.Query(`SELECT l.id,l.finding_id,l.company_id,l.site_url,l.issue_key,l.issue_url,l.project_key,
l.issue_type_id,COALESCE(u.username,''),l.created_at
FROM finding_jira_links l LEFT JOIN users u ON u.id=l.created_by
WHERE l.finding_id=$1 ORDER BY l.created_at`, findingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []JiraLink{}
	for rows.Next() {
		var l JiraLink
		if err := rows.Scan(&l.ID, &l.FindingID, &l.CompanyID, &l.SiteURL, &l.IssueKey, &l.IssueURL, &l.ProjectKey,
			&l.IssueTypeID, &l.CreatedBy, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (d *DB) DeleteJiraLink(findingID, linkID int64) (bool, error) {
	res, err := d.Exec(`DELETE FROM finding_jira_links WHERE id=$2 AND finding_id=$1`, findingID, linkID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
