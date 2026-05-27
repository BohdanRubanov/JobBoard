"use client";

import { useState } from "react";

import { useGetMyApplicationsQuery } from "@/entities/application/api/applicationsApi";
import { getApiErrorMessage } from "@/shared/api/error";
import { useT } from "@/shared/i18n";
import { Badge, Button, EmptyState, ErrorState, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./ApplicationsPage.module.scss";

const PAGE_LIMIT = 20;

function stageTone(stage: string): "neutral" | "success" | "warning" | "danger" {
  if (stage === "offer" || stage === "hired") return "success";
  if (stage === "interview") return "warning";
  if (stage === "rejected") return "danger";
  return "neutral";
}

function formatDate(isoDate: string): string {
  try {
    return new Date(isoDate).toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric" });
  } catch {
    return isoDate;
  }
}

function ApplicationsList() {
  const t = useT();
  const [offset, setOffset] = useState(0);
  const { data, isLoading, isFetching, error, refetch } = useGetMyApplicationsQuery({ limit: PAGE_LIMIT, offset });

  function formatStage(stage: string): string {
    const labels: Record<string, string> = {
      submitted: t.stages.submitted,
      reviewing: t.stages.reviewing,
      interview: t.stages.interview,
      offer: t.stages.offer,
      hired: t.stages.hired,
      rejected: t.stages.rejected
    };
    return labels[stage] ?? stage;
  }

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1rem" }}>
        <Skeleton rows={3} />
        <Skeleton rows={3} />
        <Skeleton rows={3} />
        <Skeleton rows={3} />
      </div>
    );
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{t.common.retry}</Button>} />;
  }

  if (!data || data.items.length === 0) {
    return (
      <EmptyState
        title={t.candidate.applications.noApps}
        description={t.candidate.applications.noAppsDesc}
        action={<Button href="/jobs">{t.candidate.applications.browseJobs}</Button>}
      />
    );
  }

  return (
    <div>
      <div className={styles.list} style={{ opacity: isFetching ? 0.6 : 1, transition: "opacity 0.15s" }}>
        {data.items.map((app) => (
          <article className={styles.card} key={app.id}>
            <div className={styles.main}>
              <h2 className={styles.title}>{app.vacancy.title}</h2>
              <p className={styles.company}>{app.vacancy.company.name}</p>
              <p className={styles.date}>{t.candidate.applications.appliedOn} {formatDate(app.applied_at)}</p>
            </div>
            <div className={styles.side}>
              <Badge tone={stageTone(app.stage)}>{formatStage(app.stage)}</Badge>
              <Button href={`/candidate/applications/${app.id}`} variant="secondary" size="sm">{t.candidate.applications.view}</Button>
            </div>
          </article>
        ))}
      </div>

      {(data.meta.nextOffset !== undefined || offset > 0) ? (
        <div className={styles.pagination}>
          <Button type="button" variant="secondary" disabled={offset <= 0} onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}>
            {t.candidate.applications.previous}
          </Button>
          <span>{t.candidate.applications.page} {Math.floor(offset / PAGE_LIMIT) + 1}</span>
          <Button type="button" variant="secondary" disabled={data.meta.nextOffset === undefined} onClick={() => setOffset(data.meta.nextOffset ?? offset)}>
            {t.candidate.applications.next}
          </Button>
        </div>
      ) : null}
    </div>
  );
}

export default function CandidateApplicationsPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading title={t.candidate.applications.title} subtitle={t.candidate.applications.subtitle} />
      <ApplicationsList />
    </>
  );
}
