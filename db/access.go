package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const PermissionAll = "*"

var (
	ErrRoleInvalid    = errors.New("invalid role")
	ErrRoleBuiltin    = errors.New("built-in roles cannot be changed")
	ErrMembershipRole = errors.New("role cannot be assigned to a company")
)

// Role is a global Admin role or a reusable company-role permission set.
type Role struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsBuiltin   bool      `json:"is_builtin"`
	IsGlobal    bool      `json:"is_global"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CompanyAccess is a role assignment in one company.
type CompanyAccess struct {
	CompanyID   int64    `json:"company_id"`
	CompanyName string   `json:"company_name"`
	RoleID      int64    `json:"role_id"`
	RoleName    string   `json:"role_name"`
	RoleSlug    string   `json:"role_slug"`
	Permissions []string `json:"permissions"`
}

// AccessProfile is computed from the database for each request. Permission
// changes therefore take effect without waiting for a new login.
type AccessProfile struct {
	UserID      int64
	IsAdmin     bool
	Companies   map[int64]CompanyAccess
	CompanyList []CompanyAccess
}

// Has reports whether the profile has a company-scoped permission. Admin
// satisfies every permission. A permission granted in one company does not
// grant it in another company.
func (a AccessProfile) Has(companyID int64, permission string) bool {
	if a.IsAdmin {
		return true
	}
	ca, ok := a.Companies[companyID]
	if !ok {
		return false
	}
	for _, p := range ca.Permissions {
		if p == PermissionAll || p == permission {
			return true
		}
	}
	return false
}

// HasAny reports whether the user holds permission in at least one company.
func (a AccessProfile) HasAny(permission string) bool {
	if a.IsAdmin {
		return true
	}
	for id := range a.Companies {
		if a.Has(id, permission) {
			return true
		}
	}
	return false
}

func decodePermissions(raw []byte) ([]string, error) {
	var permissions []string
	if err := json.Unmarshal(raw, &permissions); err != nil {
		return nil, fmt.Errorf("decode role permissions: %w", err)
	}
	if permissions == nil {
		permissions = []string{}
	}
	return permissions, nil
}

func scanRole(scanner interface{ Scan(...any) error }) (Role, error) {
	var r Role
	var raw []byte
	err := scanner.Scan(&r.ID, &r.Slug, &r.Name, &r.Description, &r.IsBuiltin, &r.IsGlobal, &raw, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return Role{}, err
	}
	r.Permissions, err = decodePermissions(raw)
	return r, err
}

const roleCols = `id, slug, name, description, is_builtin, is_global, permissions, created_at, updated_at`

// ListRoles returns the global Admin role and reusable company roles.
func (d *DB) ListRoles() ([]Role, error) {
	rows, err := d.Query(`SELECT ` + roleCols + ` FROM roles ORDER BY is_global DESC, is_builtin DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Role
	for rows.Next() {
		r, err := scanRole(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetRole returns one role by id.
func (d *DB) GetRole(id int64) (*Role, error) {
	r, err := scanRole(d.QueryRow(`SELECT `+roleCols+` FROM roles WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func cleanRoleInput(name, description string, permissions []string) (string, string, []string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" || len([]rune(name)) > 80 || len([]rune(description)) > 500 {
		return "", "", nil, ErrRoleInvalid
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(permissions))
	for _, p := range permissions {
		p = strings.TrimSpace(p)
		if p == "" || p == PermissionAll || strings.HasPrefix(p, "system.") || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return name, description, out, nil
}

// CreateCompanyRole creates a custom, non-global role.
func (d *DB) CreateCompanyRole(name, description string, permissions []string) (*Role, error) {
	name, description, permissions, err := cleanRoleInput(name, description, permissions)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(permissions)
	slug := fmt.Sprintf("custom_%d", time.Now().UnixNano())
	r, err := scanRole(d.QueryRow(`
INSERT INTO roles(slug, name, description, is_builtin, is_global, permissions)
VALUES($1,$2,$3,FALSE,FALSE,$4)
RETURNING `+roleCols, slug, name, description, raw))
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// UpdateCompanyRole changes a custom company role. Built-in roles and Admin
// are immutable.
func (d *DB) UpdateCompanyRole(id int64, name, description string, permissions []string) (*Role, error) {
	existing, err := d.GetRole(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, sql.ErrNoRows
	}
	if existing.IsBuiltin || existing.IsGlobal {
		return nil, ErrRoleBuiltin
	}
	name, description, permissions, err = cleanRoleInput(name, description, permissions)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(permissions)
	r, err := scanRole(d.QueryRow(`
UPDATE roles SET name=$2, description=$3, permissions=$4, updated_at=now()
WHERE id=$1 RETURNING `+roleCols, id, name, description, raw))
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// DeleteCompanyRole removes an unused custom role.
func (d *DB) DeleteCompanyRole(id int64) error {
	r, err := d.GetRole(id)
	if err != nil {
		return err
	}
	if r == nil {
		return sql.ErrNoRows
	}
	if r.IsBuiltin || r.IsGlobal {
		return ErrRoleBuiltin
	}
	tag, err := d.Exec(`DELETE FROM roles WHERE id=$1 AND NOT EXISTS (
SELECT 1 FROM company_memberships WHERE role_id=$1
)`, id)
	if err != nil {
		return err
	}
	n, _ := tag.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: role is in use", ErrRoleInvalid)
	}
	return nil
}

// AccessForUser loads global and company roles.
func (d *DB) AccessForUser(userID int64) (AccessProfile, error) {
	p := AccessProfile{UserID: userID, Companies: map[int64]CompanyAccess{}}
	if err := d.QueryRow(`
SELECT EXISTS (
  SELECT 1 FROM user_global_roles ugr JOIN roles r ON r.id=ugr.role_id
  WHERE ugr.user_id=$1 AND r.slug='admin'
)`, userID).Scan(&p.IsAdmin); err != nil {
		return p, err
	}
	rows, err := d.Query(`
SELECT cm.company_id, c.name, r.id, r.name, r.slug, r.permissions
FROM company_memberships cm
JOIN companies c ON c.id=cm.company_id
JOIN roles r ON r.id=cm.role_id
WHERE cm.user_id=$1
ORDER BY c.name`, userID)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var ca CompanyAccess
		var raw []byte
		if err := rows.Scan(&ca.CompanyID, &ca.CompanyName, &ca.RoleID, &ca.RoleName, &ca.RoleSlug, &raw); err != nil {
			return p, err
		}
		ca.Permissions, err = decodePermissions(raw)
		if err != nil {
			return p, err
		}
		p.Companies[ca.CompanyID] = ca
		p.CompanyList = append(p.CompanyList, ca)
	}
	return p, rows.Err()
}

// SetCompanyMembership assigns one company-scoped role to a user.
func (d *DB) SetCompanyMembership(companyID, userID, roleID int64) error {
	var global bool
	if err := d.QueryRow(`SELECT is_global FROM roles WHERE id=$1`, roleID).Scan(&global); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRoleInvalid
		}
		return err
	}
	if global {
		return ErrMembershipRole
	}
	var userExists, companyExists bool
	if err := d.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id=$1), EXISTS(SELECT 1 FROM companies WHERE id=$2)`, userID, companyID).Scan(&userExists, &companyExists); err != nil {
		return err
	}
	if !userExists || !companyExists {
		return ErrRoleInvalid
	}
	_, err := d.Exec(`INSERT INTO company_memberships(company_id,user_id,role_id)
VALUES($1,$2,$3) ON CONFLICT(company_id,user_id) DO UPDATE SET role_id=EXCLUDED.role_id,updated_at=now()`, companyID, userID, roleID)
	return err
}

// RemoveCompanyMembership removes access to one company.
func (d *DB) RemoveCompanyMembership(companyID, userID int64) error {
	_, err := d.Exec(`DELETE FROM company_memberships WHERE company_id=$1 AND user_id=$2`, companyID, userID)
	return err
}

// CompanyMemberships lists users assigned to a company.
func (d *DB) CompanyMemberships(companyID int64) ([]map[string]any, error) {
	rows, err := d.Query(`
SELECT u.id, u.username, COALESCE(u.display_name,''), u.disabled_at IS NOT NULL,
       r.id, r.name, r.slug, r.permissions
FROM company_memberships cm
JOIN users u ON u.id=cm.user_id
JOIN roles r ON r.id=cm.role_id
WHERE cm.company_id=$1 ORDER BY u.username`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var uid, rid int64
		var username, display, rname, rslug string
		var disabled bool
		var raw []byte
		if err := rows.Scan(&uid, &username, &display, &disabled, &rid, &rname, &rslug, &raw); err != nil {
			return nil, err
		}
		perms, err := decodePermissions(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"user_id": uid, "username": username, "display_name": display, "disabled": disabled,
			"role_id": rid, "role_name": rname, "role_slug": rslug, "permissions": perms})
	}
	return out, rows.Err()
}

// SetGlobalAdmin grants or removes the global Admin role while ensuring one
// enabled administrator remains.
func (d *DB) SetGlobalAdmin(userID int64, admin bool) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var adminRole int64
	if err := tx.QueryRow(`SELECT id FROM roles WHERE slug='admin' AND is_global`).Scan(&adminRole); err != nil {
		return err
	}
	if admin {
		_, err = tx.Exec(`INSERT INTO user_global_roles(user_id,role_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, userID, adminRole)
	} else {
		var others int
		if err := tx.QueryRow(`SELECT count(*) FROM user_global_roles ugr JOIN users u ON u.id=ugr.user_id
WHERE ugr.role_id=$1 AND ugr.user_id<>$2 AND u.disabled_at IS NULL`, adminRole, userID).Scan(&others); err != nil {
			return err
		}
		if others == 0 {
			return fmt.Errorf("%w: cannot remove the last administrator", ErrRoleInvalid)
		}
		_, err = tx.Exec(`DELETE FROM user_global_roles WHERE user_id=$1 AND role_id=$2`, userID, adminRole)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// SetMustChangePassword controls the first-login password prompt.
func (d *DB) SetMustChangePassword(userID int64, must bool) error {
	_, err := d.Exec(`UPDATE users SET must_change_password=$2, updated_at=now() WHERE id=$1`, userID, must)
	return err
}

// MustChangePassword reports whether the account still uses a temporary password.
func (d *DB) MustChangePassword(userID int64) (bool, error) {
	var must bool
	err := d.QueryRow(`SELECT must_change_password FROM users WHERE id=$1`, userID).Scan(&must)
	return must, err
}

// ListUsers returns account records without password hashes.
func (d *DB) ListUsers() ([]map[string]any, error) {
	rows, err := d.Query(`
SELECT u.id,u.username,COALESCE(u.display_name,''),u.source,u.disabled_at IS NOT NULL,
       u.must_change_password,u.created_at,u.last_login_at,
       EXISTS(SELECT 1 FROM user_global_roles ugr JOIN roles r ON r.id=ugr.role_id WHERE ugr.user_id=u.id AND r.slug='admin')
FROM users u ORDER BY u.username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var username, display, source string
		var disabled, must, admin bool
		var created time.Time
		var last sql.NullTime
		if err := rows.Scan(&id, &username, &display, &source, &disabled, &must, &created, &last, &admin); err != nil {
			return nil, err
		}
		m := map[string]any{"id": id, "username": username, "display_name": display, "source": source,
			"disabled": disabled, "must_change_password": must, "is_admin": admin, "created_at": created}
		if last.Valid {
			m["last_login_at"] = last.Time
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AuditSecurity records an access-control or external follow-up action.
func (d *DB) AuditSecurity(actorUserID int64, actorUsername string, companyID *int64, action, resourceType, resourceID string, detail any) error {
	if detail == nil {
		detail = map[string]any{}
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = d.Exec(`INSERT INTO security_audit(actor_user_id,actor_username,company_id,action,resource_type,resource_id,detail)
VALUES($1,$2,$3,$4,$5,$6,$7)`, nullableAuditID(actorUserID), actorUsername, companyID, action, resourceType, resourceID, raw)
	return err
}

func nullableAuditID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}
