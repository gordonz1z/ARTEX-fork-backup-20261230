-- Multi-user access is scoped by company. Admin is a global role; every other
-- role is assigned at most once to a user inside one company.
ALTER TABLE users ADD COLUMN IF NOT EXISTS must_change_password BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS roles (
    id          BIGSERIAL PRIMARY KEY,
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_builtin  BOOLEAN NOT NULL DEFAULT FALSE,
    is_global   BOOLEAN NOT NULL DEFAULT FALSE,
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT roles_company_custom_only
        CHECK (NOT is_global OR (is_builtin AND slug = 'admin')),
    CONSTRAINT roles_permissions_array CHECK (jsonb_typeof(permissions) = 'array')
);

CREATE TABLE IF NOT EXISTS user_global_roles (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS company_memberships (
    company_id BIGINT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id    BIGINT NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (company_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_company_memberships_user ON company_memberships(user_id);
CREATE INDEX IF NOT EXISTS idx_company_memberships_role ON company_memberships(role_id);

INSERT INTO roles (slug, name, description, is_builtin, is_global, permissions) VALUES
('admin', 'Admin', 'Full access to the installation, users, companies and settings.', TRUE, TRUE, '["*"]'::jsonb),
('project_manager', 'Project Manager', 'Review company findings and reports, update workflow states and create Jira follow-ups.', TRUE, FALSE,
 '["company.view","task.view","finding.view","report.view","finding.status.manage","report.status.manage","jira.view","jira.create","jira.link"]'::jsonb),
('developer', 'Developer', 'Review evidence, edit findings and reports, and update their workflow states.', TRUE, FALSE,
 '["company.view","task.view","asset.view","evidence.view","finding.view","report.view","finding.edit","finding.status.manage","report.status.manage","report.edit"]'::jsonb),
('reviewer', 'Reviewer', 'Review evidence and accept, reject or mark submitted reports as duplicates.', TRUE, FALSE,
 '["company.view","task.view","asset.view","evidence.view","finding.view","report.view","report.review"]'::jsonb),
('viewer', 'Viewer', 'Read findings and accepted reports for assigned companies.', TRUE, FALSE,
 '["company.view","finding.view","report.view"]'::jsonb)
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name, description = EXCLUDED.description, is_builtin = TRUE,
    is_global = EXCLUDED.is_global, permissions = EXCLUDED.permissions, updated_at = now();

-- Preserve the existing single operator as the first global administrator.
INSERT INTO user_global_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
CROSS JOIN roles r
WHERE r.slug = 'admin'
  AND u.source = 'local'
  AND u.is_break_glass
  AND NOT EXISTS (SELECT 1 FROM user_global_roles ugr WHERE ugr.user_id = u.id)
ORDER BY u.id
LIMIT 1
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS company_jira_projects (
    company_id       BIGINT PRIMARY KEY REFERENCES companies(id) ON DELETE CASCADE,
    project_key      TEXT NOT NULL,
    issue_type_id    TEXT NOT NULL,
    issue_type_name  TEXT NOT NULL,
    updated_by       BIGINT REFERENCES users(id) ON DELETE SET NULL,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT company_jira_project_key_nonblank CHECK (btrim(project_key) <> ''),
    CONSTRAINT company_jira_issue_type_nonblank CHECK (btrim(issue_type_id) <> '')
);

CREATE TABLE IF NOT EXISTS finding_jira_links (
    id              BIGSERIAL PRIMARY KEY,
    finding_id      BIGINT NOT NULL REFERENCES findings(id) ON DELETE CASCADE,
    company_id      BIGINT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    site_url        TEXT NOT NULL,
    issue_key       TEXT NOT NULL,
    issue_url       TEXT NOT NULL,
    project_key     TEXT NOT NULL,
    issue_type_id   TEXT NOT NULL DEFAULT '',
    created_by      BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (site_url, issue_key)
);
CREATE INDEX IF NOT EXISTS idx_finding_jira_links_finding ON finding_jira_links(finding_id, created_at);

CREATE TABLE IF NOT EXISTS security_audit (
    id              BIGSERIAL PRIMARY KEY,
    actor_user_id   BIGINT REFERENCES users(id) ON DELETE SET NULL,
    actor_username  TEXT NOT NULL DEFAULT '',
    company_id      BIGINT REFERENCES companies(id) ON DELETE SET NULL,
    action          TEXT NOT NULL,
    resource_type   TEXT NOT NULL,
    resource_id     TEXT NOT NULL DEFAULT '',
    detail          JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_security_audit_created ON security_audit(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_security_audit_company ON security_audit(company_id, created_at DESC);
