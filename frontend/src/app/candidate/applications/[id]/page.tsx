"use client";

import { useParams } from "next/navigation";
import { useState } from "react";

import {
  useGetMyApplicationByIdQuery,
  useWithdrawApplicationMutation
} from "@/entities/application/api/applicationsApi";
import { getApiErrorMessage, getApiErrorStatus } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Badge, Button, CompanyLogo, EmptyState, ErrorState, Modal, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./ApplicationDetailPage.module.scss";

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

function formatDateTime(isoDate: string): string {
  try {
    return new Date(isoDate).toLocaleString("en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit"
    });
  } catch {
    return isoDate;
  }
}

function ApplicationDetailContent({ id }: { id: string }) {
  const { data: app, isLoading, error, refetch } = useGetMyApplicationByIdQuery(id);
  const [withdraw, withdrawState] = useWithdrawApplicationMutation();
  const [showConfirm, setShowConfirm] = useState(false);
  const [actionError, setActionError] = useState("");
  const [withdrawn, setWithdrawn] = useState(false);

  function formatStage(stage: string): string {
    const labels: Record<string, string> = {
      submitted: text.stages.submitted,
      reviewing: text.stages.reviewing,
      interview: text.stages.interview,
      offer: text.stages.offer,
      hired: text.stages.hired,
      rejected: text.stages.rejected
    };
    return labels[stage] ?? stage;
  }

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1.5rem" }}>
        <Skeleton rows={2} />
        <Skeleton rows={5} />
      </div>
    );
  }

  if (getApiErrorStatus(error) === 404) {
    return (
      <EmptyState
        title={text.candidate.applicationDetail.notFound}
        description={text.candidate.applicationDetail.notFoundDesc}
        action={<Button href="/candidate/applications" variant="secondary">{text.candidate.applicationDetail.backToApps}</Button>}
      />
    );
  }

  if (error || !app) {
    return (
      <ErrorState
        message={error ? getApiErrorMessage(error) : text.candidate.applicationDetail.couldNotLoad}
        action={<Button onClick={() => refetch()}>{text.common.retry}</Button>}
      />
    );
  }

  async function handleWithdraw() {
    setActionError("");
    try {
      await withdraw(id).unwrap();
      setWithdrawn(true);
      setShowConfirm(false);
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  const canWithdraw = !withdrawn && app.status === "active" && app.stage !== "hired" && app.stage !== "rejected";

  return (
    <div className={styles.stack}>
      {actionError ? <div className={styles.errorNotice}>{actionError}</div> : null}
      {withdrawn ? <div className={styles.successNotice}>{text.candidate.applicationDetail.withdrawSuccess}</div> : null}

      <section className={styles.panel}>
        <div className={styles.header}>
          <div className={styles.titleCell}>
            <CompanyLogo name={app.vacancy.company.name} logoUrl={app.vacancy.company.logo_url} size="md" />
            <div>
              <h2>{app.vacancy.title}</h2>
              <p className={styles.subtle}>{app.vacancy.company.name}</p>
            </div>
          </div>
          <Badge tone={stageTone(app.stage)}>{formatStage(app.stage)}</Badge>
        </div>
      </section>

      <section className={styles.panel}>
        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>{text.candidate.applicationDetail.appliedOn}</span>
            <strong>{formatDate(app.applied_at)}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.candidate.applicationDetail.status}</span>
            <strong>{app.status}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.candidate.applicationDetail.stage}</span>
            <strong>{formatStage(app.stage)}</strong>
          </div>
          {app.reviewed_at ? (
            <div className={styles.fact}>
              <span>{text.candidate.applicationDetail.reviewed}</span>
              <strong>{formatDate(app.reviewed_at)}</strong>
            </div>
          ) : null}
        </div>
      </section>

      {app.cover_letter ? (
        <section className={styles.panel}>
          <h3>{text.candidate.applicationDetail.coverLetter}</h3>
          <p className={styles.coverLetter}>{app.cover_letter}</p>
        </section>
      ) : null}

      <section className={styles.panel}>
        <h3>{text.candidate.applicationDetail.interviews}</h3>
        {app.interviews && app.interviews.length > 0 ? (
          <div className={styles.interviewsList}>
            {[...app.interviews]
              .sort((a, b) => new Date(a.scheduled_at).getTime() - new Date(b.scheduled_at).getTime())
              .map((interview) => (
                <article key={interview.id} className={styles.interviewCard}>
                  <div>
                    <strong>{formatDateTime(interview.scheduled_at)}</strong>
                    <p>{interview.duration_minutes} minutes · {interview.status}</p>
                    {interview.location ? <p>{interview.location}</p> : null}
                    {interview.meeting_url ? (
                      <a href={interview.meeting_url} target="_blank" rel="noreferrer">
                        {text.candidate.applicationDetail.openMeetingLink}
                      </a>
                    ) : null}
                    {interview.notes ? <p className={styles.interviewNotes}>{interview.notes}</p> : null}
                  </div>
                </article>
              ))}
          </div>
        ) : (
          <p className={styles.subtle}>{text.candidate.applicationDetail.noInterviews}</p>
        )}
      </section>

      <div className={styles.actions}>
        <Button href="/candidate/applications" variant="secondary">{text.candidate.applicationDetail.back}</Button>
        {canWithdraw ? (
          <Button type="button" variant="danger" onClick={() => setShowConfirm(true)}>
            {text.candidate.applicationDetail.withdrawBtn}
          </Button>
        ) : null}
      </div>

      <Modal
        open={showConfirm}
        title={text.candidate.applicationDetail.confirmWithdrawTitle}
        onClose={() => setShowConfirm(false)}
      >
        <p>{text.candidate.applicationDetail.confirmWithdrawDesc} {app.vacancy.title}{text.candidate.applicationDetail.confirmWithdrawSuffix}</p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setShowConfirm(false)}>
            {text.candidate.applicationDetail.cancel}
          </Button>
          <Button
            type="button"
            variant="danger"
            loading={withdrawState.isLoading}
            onClick={handleWithdraw}
          >
            {text.candidate.applicationDetail.withdrawConfirm}
          </Button>
        </div>
      </Modal>
    </div>
  );
}

export default function CandidateApplicationDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";

  return (
    <>
      <DashboardPageHeading title={text.candidate.applicationDetail.title} subtitle={text.candidate.applicationDetail.subtitle} />
      <ApplicationDetailContent id={id} />
    </>
  );
}
