"use client";

import * as React from "react";

import { useQuery } from "@tanstack/react-query";
import { ExternalLinkIcon, UnlinkIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api } from "@/lib/api";
import type { Finding } from "@/lib/types";

export function JiraLinksPanel({ finding }: { finding: Finding }) {
  const permissions = finding.permissions ?? [];
  const canAll = permissions.includes("*");
  const can = (permission: string) => canAll || permissions.includes(permission);
  const jiraCompanies = (finding.access_companies ?? []).filter(
    (company) =>
      canAll ||
      company.permissions.includes("jira.view") ||
      company.permissions.includes("jira.create") ||
      company.permissions.includes("jira.link"),
  );
  const [companyId, setCompanyId] = React.useState<number | undefined>(jiraCompanies[0]?.company_id);
  const findingTitle = finding.name?.trim()
    ? finding.name
    : finding.vulnclass?.trim()
      ? finding.vulnclass
      : "security finding";
  const [summary, setSummary] = React.useState(`Follow up: ${findingTitle}`);
  const [description, setDescription] = React.useState(
    [
      `Severity: ${finding.severity}`,
      "",
      finding.summary || "No summary supplied.",
      "",
      `Open in GDLLMAgent: ${typeof window === "undefined" ? "" : window.location.href}`,
    ].join("\n"),
  );
  const [issueKey, setIssueKey] = React.useState("");
  const [busy, setBusy] = React.useState(false);
  const links = useQuery({
    queryKey: ["finding-jira-links", finding.finding_id],
    queryFn: () => api.findingJiraLinks(finding.finding_id as string),
    enabled: !!finding.finding_id && jiraCompanies.length > 0,
  });

  if (jiraCompanies.length === 0 || !finding.finding_id) return null;

  async function perform(action: () => Promise<unknown>, success: string) {
    setBusy(true);
    try {
      await action();
      toast.success(success);
      await links.refetch();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Jira request failed");
    } finally {
      setBusy(false);
    }
  }

  const selectedCompany = jiraCompanies.find((company) => company.company_id === companyId) ?? jiraCompanies[0];
  const companyIdValue = selectedCompany.company_id;
  const companyCan = (permission: string) =>
    selectedCompany.permissions.includes("*") || selectedCompany.permissions.includes(permission);

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Jira follow-up</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <select
          className="h-9 w-full rounded-md border bg-background px-3 text-sm"
          value={companyIdValue}
          onChange={(event) => setCompanyId(Number(event.target.value))}
        >
          {jiraCompanies.map((company) => (
            <option key={company.company_id} value={company.company_id}>
              {company.company_name} · {company.role_name}
            </option>
          ))}
        </select>

        {(links.data?.links ?? []).length > 0 && (
          <div className="space-y-2">
            {links.data?.links.map((link) => (
              <div key={link.id} className="flex items-center justify-between rounded-md border p-2 text-sm">
                <a
                  className="inline-flex items-center gap-1 text-primary hover:underline"
                  href={link.issue_url}
                  target="_blank"
                  rel="noreferrer"
                >
                  {link.issue_key} <ExternalLinkIcon className="size-3" />
                </a>
                {can("jira.link") && (
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label={`Remove ${link.issue_key}`}
                    onClick={() =>
                      perform(
                        () => api.deleteFindingJiraLink(finding.finding_id as string, link.id),
                        "Jira link removed",
                      )
                    }
                  >
                    <UnlinkIcon className="size-4" />
                  </Button>
                )}
              </div>
            ))}
          </div>
        )}

        {(can("jira.create") || canAll) && companyCan("jira.create") && (
          <div className="space-y-2 rounded-lg border p-3">
            <div className="font-medium text-sm">Create Jira issue</div>
            <Input value={summary} onChange={(event) => setSummary(event.target.value)} placeholder="Summary" />
            <Textarea
              rows={6}
              value={description}
              onChange={(event) => setDescription(event.target.value)}
              placeholder="Description — review before sending"
            />
            <p className="text-muted-foreground text-xs">
              Review this text. Traffic bodies, cookies, tokens and captured credentials are not filled in
              automatically.
            </p>
            <Button
              disabled={busy || !summary.trim()}
              onClick={() =>
                perform(
                  () =>
                    api.createFindingJiraIssue(finding.finding_id as string, {
                      action: "create",
                      company_id: companyIdValue,
                      summary,
                      description,
                    }),
                  "Jira issue created",
                )
              }
            >
              Create Jira issue
            </Button>
          </div>
        )}

        {(can("jira.link") || canAll) && companyCan("jira.link") && (
          <div className="flex gap-2 rounded-lg border p-3">
            <Input
              value={issueKey}
              onChange={(event) => setIssueKey(event.target.value.toUpperCase())}
              placeholder="Existing issue key, e.g. SEC-123"
            />
            <Button
              variant="outline"
              disabled={busy || !issueKey.trim()}
              onClick={() =>
                perform(
                  () =>
                    api.linkFindingJiraIssue(finding.finding_id as string, {
                      action: "link",
                      company_id: companyIdValue,
                      issue_key: issueKey,
                    }),
                  "Jira issue linked",
                ).then(() => setIssueKey(""))
              }
            >
              Verify & link
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
