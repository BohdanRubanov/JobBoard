"use client";

import { useParams } from "next/navigation";
import { useState } from "react";

import {
  useGetMyApplicationByIdQuery,
  useWithdrawApplicationMutation
} from "@/entities/application/api/applicationsApi";
import { getApiErrorMessage, getApiErrorStatus } from "@/shared/api/error";
import { useT } from "@/shared/i18n";
import { Badge, Button, EmptyState, ErrorState, Modal, Skeleton } from "@/shared/ui";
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
  const t = useT();
  const { data: app, isLoading, error, refetch } = useGetMyApplicationByIdQuery(id);
  const [withdraw, withdrawState] = useWithdrawApplicationMutation();
  const [showConfirm, setShowConfirm] = useState(false);
  const [actionError, setActionError] = useState("");
  const [withdrawn, setWithdrawn] = useState(false);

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
      <div style={{ display: "grid", gap: "1.5rem" }}>
        <Skeleton rows={2} />
        <Skeleton rows={5} />
      </div>
    );
  }

  if (getApiErrorStatus(error) === 404) {
    return (
      <EmptyState
        title={t.candidate.applicationDetail.notFound}
        description={t.candidate.applicationDetail.notFoundDesc}
        action={<Button href="/candidate/applications" variant="secondary">{t.candidate.applicationDetail.backToApps}</Button>}
      />
    );
  }

  if (error || !app) {
    return (
      <ErrorState
        message={error ? getApiErrorMessage(error) : t.candidate.applicationDetail.couldNotLoad}
        action={<Button onClick={() => refetch()}>{t.common.retry}</Button>}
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
      {withdrawn ? <div className={styles.successNotice}>{t.candidate.applicationDetail.withdrawSuccess}</div> : null}

      <section className={styles.panel}>
        <div className={styles.header}>
          <div>
            <h2>{app.vacancy.title}</h2>
            <p className={styles.subtle}>{app.vacancy.company.name}</p>
          </div>
          <Badge tone={stageTone(app.stage)}>{formatStage(app.stage)}</Badge>
        </div>
      </section>

      <section className={styles.panel}>
        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>{t.candidate.applicationDetail.appliedOn}</span>
            <strong>{formatDate(app.applied_at)}</strong>
          </div>
          <div className={styles.fact}>
            <span>{t.candidate.applicationDetail.status}</span>
            <strong>{app.status}</strong>
          </div>
          <div className={styles.fact}>
            <span>{t.candidate.applicationDetail.stage}</span>
            <strong>{formatStage(app.stage)}</strong>
          </div>
          {app.reviewed_at ? (
            <div className={styles.fact}>
              <span>{t.candidate.applicationDetail.reviewed}</span>
              <strong>{formatDate(app.reviewed_at)}</strong>
            </div>
          ) : null}
        </div>
      </section>

      {app.cover_letter ? (
        <section className={styles.panel}>
          <h3>{t.candidate.applicationDetail.coverLetter}</h3>
          <p className={styles.coverLetter}>{app.cover_letter}</p>
        </section>
      ) : null}

      <section className={styles.panel}>
        <h3>{t.candidate.applicationDetail.interviews}</h3>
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
                        {t.candidate.applicationDetail.openMeetingLink}
                      </a>
                    ) : null}
                    {interview.notes ? <p className={styles.interviewNotes}>{interview.notes}</p> : null}
                  </div>
                </article>
              ))}
          </div>
        ) : (
          <p className={styles.subtle}>{t.candidate.applicationDetail.noInterviews}</p>
        )}
      </section>

      <div className={styles.actions}>
        <Button href="/candidate/applications" variant="secondary">{t.candidate.applicationDetail.back}</Button>
        {canWithdraw ? (
          <Button type="button" variant="danger" onClick={() => setShowConfirm(true)}>
            {t.candidate.applicationDetail.withdrawBtn}
          </Button>
        ) : null}
      </div>

      <Modal
        open={showConfirm}
        title={t.candidate.applicationDetail.confirmWithdrawTitle}
        onClose={() => setShowConfirm(false)}
      >
        <p>{t.candidate.applicationDetail.confirmWithdrawDesc} {app.vacancy.title}{t.candidate.applicationDetail.confirmWithdrawSuffix}</p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setShowConfirm(false)}>
            {t.candidate.applicationDetail.cancel}
          </Button>
          <Button
            type="button"
            variant="danger"
            loading={withdrawState.isLoading}
            onClick={handleWithdraw}
          >
            {t.candidate.applicationDetail.withdrawConfirm}
          </Button>
        </div>
      </Modal>
    </div>
  );
}

export default function CandidateApplicationDetailPage() {
  const t = useT();
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";

  return (
    <>
      <DashboardPageHeading title={t.candidate.applicationDetail.title} subtitle={t.candidate.applicationDetail.subtitle} />
      <ApplicationDetailContent id={id} />
    </>
  );
}
