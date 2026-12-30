"use client";

import * as React from "react";

import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import type { AccessRole, AccessUser, Company, CompanyMember } from "@/lib/types";

const permissionLabels: Record<string, string> = {
  "company.view": "View company",
  "task.view": "View tasks",
  "asset.view": "View assets",
  "evidence.view": "View evidence and traffic",
  "finding.view": "View findings",
  "finding.edit": "Edit finding content",
  "finding.status.manage": "Change finding status",
  "report.view": "View reports",
  "report.edit": "Edit report content",
  "report.review": "Accept / reject submitted reports",
  "report.status.manage": "Change report status",
  "jira.view": "View Jira links",
  "jira.create": "Create Jira issues",
  "jira.link": "Link existing Jira issues",
};

function showRequestError(error: unknown) {
  toast.error(error instanceof Error ? error.message : "Request failed");
}

export default function AccessPage() {
  const [users, setUsers] = React.useState<AccessUser[]>([]);
  const [roles, setRoles] = React.useState<AccessRole[]>([]);
  const [companies, setCompanies] = React.useState<Company[]>([]);
  const [permissions, setPermissions] = React.useState<Record<string, boolean>>({});
  const [busy, setBusy] = React.useState(false);

  const [newUser, setNewUser] = React.useState({
    username: "",
    display_name: "",
    password: "",
    is_admin: false,
  });
  const [newRole, setNewRole] = React.useState({ name: "", description: "" });
  const [rolePermissions, setRolePermissions] = React.useState<string[]>([]);
  const [editingRoleId, setEditingRoleId] = React.useState<number | null>(null);
  const [companyId, setCompanyId] = React.useState<number | null>(null);
  const [members, setMembers] = React.useState<CompanyMember[]>([]);
  const [memberUserId, setMemberUserId] = React.useState<number | null>(null);
  const [memberRoleId, setMemberRoleId] = React.useState<number | null>(null);
  const [jira, setJira] = React.useState({ site_url: "", email: "", api_token: "", configured: false });
  const [jiraProject, setJiraProject] = React.useState({ project_key: "", issue_type_name: "Task" });

  const load = React.useCallback(async () => {
    try {
      const [access, jiraConfig] = await Promise.all([api.accessOverview(), api.jiraConfig()]);
      setUsers(access.users ?? []);
      setRoles(access.roles ?? []);
      setCompanies(access.companies ?? []);
      setPermissions(access.permissions);
      setJira({ ...jiraConfig });
      setCompanyId((current) => current ?? access.companies?.[0]?.id ?? null);
    } catch (error) {
      showRequestError(error);
    }
  }, []);

  React.useEffect(() => {
    void load();
  }, [load]);

  React.useEffect(() => {
    if (companyId == null) return;
    void Promise.all([api.companyMembers(companyId), api.companyJira(companyId)])
      .then(([memberResult, mappingResult]) => {
        setMembers(memberResult.members);
        setJiraProject({
          project_key: mappingResult.mapping?.project_key ?? "",
          issue_type_name: mappingResult.mapping?.issue_type_name ?? "Task",
        });
      })
      .catch(showRequestError);
  }, [companyId]);

  async function run(action: () => Promise<unknown>, success: string) {
    setBusy(true);
    try {
      await action();
      toast.success(success);
      await load();
      if (companyId != null) {
        const refreshed = await api.companyMembers(companyId);
        setMembers(refreshed.members);
      }
      return true;
    } catch (error) {
      showRequestError(error);
      return false;
    } finally {
      setBusy(false);
    }
  }

  const companyRoles = roles.filter((role) => !role.is_global);
  const passwordLength = Array.from(newUser.password).length;

  return (
    <div className="space-y-6 p-4 md:p-6">
      <div>
        <h1 className="font-semibold text-2xl">Users & Access</h1>
        <p className="text-muted-foreground text-sm">
          Company-scoped access. Global administration and credentials remain Admin-only.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Create local user</CardTitle>
          <CardDescription>The temporary password must be changed at first sign-in.</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-3 md:grid-cols-4">
          <div className="space-y-1">
            <Label>Username</Label>
            <Input
              value={newUser.username}
              onChange={(e) => setNewUser({ ...newUser, username: e.target.value })}
              autoComplete="off"
            />
          </div>
          <div className="space-y-1">
            <Label>Display name</Label>
            <Input
              value={newUser.display_name}
              onChange={(e) => setNewUser({ ...newUser, display_name: e.target.value })}
            />
          </div>
          <div className="space-y-1">
            <Label>Temporary password</Label>
            <Input
              type="password"
              value={newUser.password}
              onChange={(e) => setNewUser({ ...newUser, password: e.target.value })}
              autoComplete="new-password"
            />
            <p
              className={
                passwordLength > 0 && passwordLength < 12 ? "text-destructive text-xs" : "text-muted-foreground text-xs"
              }
            >
              At least 12 characters. The temporary password must be changed at first sign-in.
            </p>
          </div>
          <div className="flex items-end gap-3">
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={newUser.is_admin}
                onChange={(e) => setNewUser({ ...newUser, is_admin: e.target.checked })}
              />
              Global Admin
            </label>
            <Button
              disabled={busy || !newUser.username || passwordLength < 12}
              onClick={() =>
                run(
                  () =>
                    api.createAccessUser({
                      username: newUser.username,
                      display_name: newUser.display_name,
                      password: newUser.password,
                      is_admin: newUser.is_admin,
                      memberships: [],
                    }),
                  "User created",
                ).then((created) => {
                  if (created) setNewUser({ username: "", display_name: "", password: "", is_admin: false });
                })
              }
            >
              Create
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Accounts</CardTitle>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead>
              <tr className="border-b">
                <th className="p-2">Username</th>
                <th className="p-2">Name</th>
                <th className="p-2">Access</th>
                <th className="p-2">State</th>
                <th className="p-2">Actions</th>
              </tr>
            </thead>
            <tbody>
              {users.map((user) => (
                <tr key={user.id} className="border-b">
                  <td className="p-2 font-mono">{user.username}</td>
                  <td className="p-2">{user.display_name || "—"}</td>
                  <td className="p-2">{user.is_admin ? "Global Admin" : "Company roles"}</td>
                  <td className="p-2">
                    {user.disabled ? "Disabled" : user.must_change_password ? "Temp password" : "Active"}
                  </td>
                  <td className="flex gap-2 p-2">
                    {!user.is_admin && (
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={busy}
                        onClick={() => run(() => api.updateAccessUser(user.id, { is_admin: true }), "Admin granted")}
                      >
                        Make Admin
                      </Button>
                    )}
                    {user.disabled ? (
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={busy}
                        onClick={() => run(() => api.updateAccessUser(user.id, { disabled: false }), "User enabled")}
                      >
                        Enable
                      </Button>
                    ) : (
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={busy}
                        onClick={() => run(() => api.updateAccessUser(user.id, { disabled: true }), "User disabled")}
                      >
                        Disable
                      </Button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>

      <div className="grid gap-6 xl:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Company members</CardTitle>
            <CardDescription>One company-scoped role per user.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <select
              className="h-9 w-full rounded-md border bg-background px-3"
              value={companyId ?? ""}
              onChange={(e) => setCompanyId(Number(e.target.value))}
            >
              {companies.map((company) => (
                <option key={company.id} value={company.id}>
                  {company.name}
                </option>
              ))}
            </select>
            <div className="grid gap-2 md:grid-cols-[1fr_1fr_auto]">
              <select
                className="h-9 rounded-md border bg-background px-3"
                value={memberUserId ?? ""}
                onChange={(e) => setMemberUserId(Number(e.target.value))}
              >
                <option value="">Select user</option>
                {users.map((user) => (
                  <option key={user.id} value={user.id}>
                    {user.username}
                  </option>
                ))}
              </select>
              <select
                className="h-9 rounded-md border bg-background px-3"
                value={memberRoleId ?? ""}
                onChange={(e) => setMemberRoleId(Number(e.target.value))}
              >
                <option value="">Select role</option>
                {companyRoles.map((role) => (
                  <option key={role.id} value={role.id}>
                    {role.name}
                  </option>
                ))}
              </select>
              <Button
                disabled={busy || companyId == null || memberUserId == null || memberRoleId == null}
                onClick={() =>
                  companyId != null &&
                  memberUserId != null &&
                  memberRoleId != null &&
                  run(
                    () => api.setCompanyMember(companyId, { user_id: memberUserId, role_id: memberRoleId }),
                    "Company access saved",
                  )
                }
              >
                Assign
              </Button>
            </div>
            {members.map((member) => (
              <div key={member.user_id} className="flex items-center justify-between rounded-md border p-2 text-sm">
                <span>
                  <b>{member.username}</b> — {member.role_name}
                </span>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() =>
                    companyId != null &&
                    run(() => api.removeCompanyMember(companyId, member.user_id), "Company access removed")
                  }
                >
                  Remove
                </Button>
              </div>
            ))}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Custom company roles</CardTitle>
            <CardDescription>Global Admin is intentionally not assignable here.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid gap-2 md:grid-cols-2">
              <Input
                placeholder="Role name"
                value={newRole.name}
                onChange={(e) => setNewRole({ ...newRole, name: e.target.value })}
              />
              <Input
                placeholder="Description"
                value={newRole.description}
                onChange={(e) => setNewRole({ ...newRole, description: e.target.value })}
              />
            </div>
            <div className="grid gap-2 sm:grid-cols-2">
              {Object.entries(permissions).map(([permission]) => (
                <label key={permission} className="flex items-center gap-2 text-sm">
                  <input
                    type="checkbox"
                    checked={rolePermissions.includes(permission)}
                    onChange={(e) =>
                      setRolePermissions(
                        e.target.checked
                          ? [...rolePermissions, permission]
                          : rolePermissions.filter((item) => item !== permission),
                      )
                    }
                  />
                  {permissionLabels[permission] ?? permission}
                </label>
              ))}
            </div>
            <Button
              disabled={busy || !newRole.name}
              onClick={() =>
                run(
                  () =>
                    editingRoleId == null
                      ? api.createAccessRole({
                          name: newRole.name,
                          description: newRole.description,
                          permissions: rolePermissions,
                        })
                      : api.updateAccessRole(editingRoleId, {
                          name: newRole.name,
                          description: newRole.description,
                          permissions: rolePermissions,
                        }),
                  editingRoleId == null ? "Custom role created" : "Custom role updated",
                ).then((saved) => {
                  if (saved) {
                    setNewRole({ name: "", description: "" });
                    setRolePermissions([]);
                    setEditingRoleId(null);
                  }
                })
              }
            >
              {editingRoleId == null ? "Create role" : "Update role"}
            </Button>
            <div className="space-y-1 text-sm">
              {companyRoles.map((role) => (
                <div key={role.id} className="rounded-md border p-2">
                  <div className="flex items-center justify-between gap-2">
                    <span>
                      <b>{role.name}</b> {role.is_builtin ? "(built-in)" : "(custom)"}
                    </span>
                    {!role.is_builtin && (
                      <span className="flex gap-1">
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => {
                            setEditingRoleId(role.id);
                            setNewRole({ name: role.name, description: role.description });
                            setRolePermissions(role.permissions);
                          }}
                        >
                          Edit
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() =>
                            run(() => api.deleteAccessRole(role.id), "Custom role deleted").then((deleted) => {
                              if (deleted && editingRoleId === role.id) {
                                setEditingRoleId(null);
                                setNewRole({ name: "", description: "" });
                                setRolePermissions([]);
                              }
                            })
                          }
                        >
                          Delete
                        </Button>
                      </span>
                    )}
                  </div>
                  <div className="text-muted-foreground text-xs">{role.permissions.join(", ")}</div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Jira Cloud</CardTitle>
          <CardDescription>
            One site per installation. Issues are created or linked only; status, comments and assignees are not synced.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid gap-2 md:grid-cols-3">
            <Input
              placeholder="https://company.atlassian.net"
              value={jira.site_url}
              onChange={(e) => setJira({ ...jira, site_url: e.target.value })}
            />
            <Input
              placeholder="Service account email"
              value={jira.email}
              onChange={(e) => setJira({ ...jira, email: e.target.value })}
            />
            <Input
              type="password"
              placeholder={jira.configured ? "Token configured — leave blank to keep" : "API token"}
              value={jira.api_token}
              onChange={(e) => setJira({ ...jira, api_token: e.target.value })}
            />
          </div>
          <div className="flex gap-2">
            <Button
              disabled={busy}
              onClick={() =>
                run(
                  () =>
                    api.saveJiraConfig({
                      site_url: jira.site_url,
                      email: jira.email,
                      api_token: jira.api_token,
                    }),
                  "Jira configuration saved",
                )
              }
            >
              Save Jira
            </Button>
            <Button variant="outline" onClick={() => run(api.testJira, "Jira connection works")}>
              Test connection
            </Button>
          </div>
          <div className="grid gap-2 md:grid-cols-[1fr_1fr_auto]">
            <Input
              placeholder="Jira project key, e.g. SEC"
              value={jiraProject.project_key}
              onChange={(e) => setJiraProject({ ...jiraProject, project_key: e.target.value.toUpperCase() })}
            />
            <Input
              placeholder="Issue type, e.g. Task"
              value={jiraProject.issue_type_name}
              onChange={(e) => setJiraProject({ ...jiraProject, issue_type_name: e.target.value })}
            />
            <Button
              disabled={busy || companyId == null}
              onClick={() =>
                companyId != null &&
                run(() => api.saveCompanyJira(companyId, jiraProject), "Company Jira project saved")
              }
            >
              Save company mapping
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
