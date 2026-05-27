"use client";

import { useState } from "react";

import { useGetMyApplicationsQuery } from "@/entities/application/api/applicationsApi";
import { getApiErrorMessage } from "@/shared/api/error";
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

function formatStage(stage: string): string {
  const labels: Record<string, string> = {
    submitted: "Submitted",
    reviewing: "In review",
    interview: "Interview",
    offer: "Offer",
    hired: "Hired",
    rejected: "Rejected"
  };
  return labels[stage] ?? stage;
}

function formatDate(isoDate: string): string {
  try {
    return new Date(isoDate).toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric" });
  } catch {
    return isoDate;
  }
}

function ApplicationsList() {
  const [offset, setOffset] = useState(0);
  const { data, isLoading, isFetching, error, refetch } = useGetMyApplicationsQuery({ limit: PAGE_LIMIT, offset });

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
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>Retry</Button>} />;
  }

  if (!data || data.items.length === 0) {
    return (
      <EmptyState
        title="No applications yet"
        description="Applications will appear after you apply to a published vacancy."
        action={<Button href="/jobs">Browse jobs</Button>}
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
              <p className={styles.date}>Applied {formatDate(app.applied_at)}</p>
            </div>
            <div className={styles.side}>
              <Badge tone={stageTone(app.stage)}>{formatStage(app.stage)}</Badge>
              <Button href={`/candidate/applications/${app.id}`} variant="secondary" size="sm">View</Button>
            </div>
          </article>
        ))}
      </div>

      {(data.meta.nextOffset !== undefined || offset > 0) ? (
        <div className={styles.pagination}>
          <Button type="button" variant="secondary" disabled={offset <= 0} onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}>
            Previous
          </Button>
          <span>Page {Math.floor(offset / PAGE_LIMIT) + 1}</span>
          <Button type="button" variant="secondary" disabled={data.meta.nextOffset === undefined} onClick={() => setOffset(data.meta.nextOffset ?? offset)}>
            Next
          </Button>
        </div>
      ) : null}
    </div>
  );
}

export default function CandidateApplicationsPage() {
  return (
    <>
      <DashboardPageHeading title="My Applications" subtitle="Track submitted job applications." />
      <ApplicationsList />
    </>
  );
}
