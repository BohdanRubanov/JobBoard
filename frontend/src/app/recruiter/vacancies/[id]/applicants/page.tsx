"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";

import { useListApplicantsQuery, useScheduleInterviewMutation, type ApplicantSummary } from "@/entities/application/api/applicationsApi";
import { useGetRecruiterVacancyQuery } from "@/entities/vacancy/api/vacanciesApi";
import { getApiErrorMessage } from "@/shared/api/error";
import { getApiBaseUrl } from "@/shared/config/env";
import { useT } from "@/shared/i18n";
import { Badge, Button, EmptyState, ErrorState, Modal, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./ApplicantsPage.module.scss";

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

async function downloadResume(fileId: string) {
  const token = window.localStorage.getItem("access_token");
  const response = await fetch(`${getApiBaseUrl()}/files/${fileId}/download`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined
  });
  if (!response.ok) {
    throw new Error("Resume download failed.");
  }
  const blob = await response.blob();
  const disposition = response.headers.get("content-disposition") ?? "";
  const match = disposition.match(/filename="?([^"]+)"?/);
  const filename = match?.[1] ?? "resume";
  const url = window.URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
}

async function exportApplicantsCSV(vacancyId: string) {
  const token = window.localStorage.getItem("access_token");
  const response = await fetch(`${getApiBaseUrl()}/vacancies/${vacancyId}/applicants/export.csv`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined
  });
  if (!response.ok) {
    throw new Error("CSV export failed.");
  }
  const blob = await response.blob();
  const url = window.URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `applicants-${vacancyId}.csv`;
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
}

function toLocalDateTimeValue(date: Date): string {
  const offset = date.getTimezoneOffset();
  const local = new Date(date.getTime() - offset * 60_000);
  return local.toISOString().slice(0, 16);
}

function ScheduleInterviewModal({
  applicant,
  open,
  onClose
}: {
  applicant: ApplicantSummary | null;
  open: boolean;
  onClose: () => void;
}) {
  const t = useT();
  const [scheduleInterview, scheduleState] = useScheduleInterviewMutation();
  const [scheduledAt, setScheduledAt] = useState(() => toLocalDateTimeValue(new Date(Date.now() + 24 * 60 * 60 * 1000)));
  const [duration, setDuration] = useState("30");
  const [location, setLocation] = useState("");
  const [meetingUrl, setMeetingUrl] = useState("");
  const [notes, setNotes] = useState("");
  const [error, setError] = useState("");

  async function handleSave() {
    if (!applicant) return;
    setError("");
    const parsedDate = new Date(scheduledAt);
    if (Number.isNaN(parsedDate.getTime()) || parsedDate <= new Date()) {
      setError(t.recruiter.applicants.chooseFuture);
      return;
    }
    try {
      await scheduleInterview({
        applicationId: applicant.id,
        body: {
          scheduled_at: parsedDate.toISOString(),
          duration_minutes: Number(duration) || 30,
          location: location.trim(),
          meeting_url: meetingUrl.trim(),
          notes: notes.trim()
        }
      }).unwrap();
      onClose();
    } catch (err) {
      setError(getApiErrorMessage(err));
    }
  }

  const name = applicant ? `${applicant.candidate.first_name} ${applicant.candidate.last_name}`.trim() : "candidate";

  return (
    <Modal open={open} title={`${t.recruiter.applicants.scheduleModal.prefix} ${name}`} onClose={scheduleState.isLoading ? () => undefined : onClose}>
      <div className={styles.modalGrid}>
        <label>
          <span>{t.recruiter.applicants.scheduleModal.dateTime}</span>
          <input type="datetime-local" value={scheduledAt} onChange={(event) => setScheduledAt(event.target.value)} />
        </label>
        <label>
          <span>{t.recruiter.applicants.scheduleModal.duration}</span>
          <select value={duration} onChange={(event) => setDuration(event.target.value)}>
            <option value="30">{t.recruiter.applicants.scheduleModal.min30}</option>
            <option value="45">{t.recruiter.applicants.scheduleModal.min45}</option>
            <option value="60">{t.recruiter.applicants.scheduleModal.min60}</option>
            <option value="90">{t.recruiter.applicants.scheduleModal.min90}</option>
          </select>
        </label>
        <label>
          <span>{t.recruiter.applicants.scheduleModal.location}</span>
          <input value={location} onChange={(event) => setLocation(event.target.value)} placeholder={t.recruiter.applicants.scheduleModal.locationPlaceholder} />
        </label>
        <label>
          <span>{t.recruiter.applicants.scheduleModal.meetingLink}</span>
          <input value={meetingUrl} onChange={(event) => setMeetingUrl(event.target.value)} placeholder={t.recruiter.applicants.scheduleModal.meetingLinkPlaceholder} />
        </label>
        <label className={styles.full}>
          <span>{t.recruiter.applicants.scheduleModal.notes}</span>
          <textarea value={notes} onChange={(event) => setNotes(event.target.value)} rows={3} />
        </label>
      </div>
      {error ? <div className={styles.errorNotice}>{error}</div> : null}
      <div className={styles.modalActions}>
        <Button type="button" variant="secondary" disabled={scheduleState.isLoading} onClick={onClose}>
          {t.recruiter.applicants.scheduleModal.cancel}
        </Button>
        <Button type="button" loading={scheduleState.isLoading} onClick={handleSave}>
          {t.recruiter.applicants.scheduleModal.schedule}
        </Button>
      </div>
    </Modal>
  );
}

function ApplicantsContent({ vacancyId }: { vacancyId: string }) {
  const t = useT();
  const [stageFilter, setStageFilter] = useState("");
  const [search, setSearch] = useState("");
  const [downloadError, setDownloadError] = useState("");
  const [exportError, setExportError] = useState("");
  const [isExporting, setIsExporting] = useState(false);
  const [scheduleTarget, setScheduleTarget] = useState<ApplicantSummary | null>(null);

  const { data: vacancy } = useGetRecruiterVacancyQuery(vacancyId);
  const { data, isLoading, error, refetch } = useListApplicantsQuery({
    vacancyId,
    query: { stage: stageFilter || undefined, q: search || undefined, limit: 100 }
  });

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1rem" }}>
        <Skeleton rows={3} />
        <Skeleton rows={3} />
        <Skeleton rows={3} />
      </div>
    );
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{t.common.retry}</Button>} />;
  }

  const applicants = data?.items ?? [];
  const stages = ["submitted", "reviewing", "interview", "offer", "hired", "rejected"];

  return (
    <div className={styles.stack}>
      {downloadError ? <div className={styles.errorNotice}>{downloadError}</div> : null}
      {exportError ? <div className={styles.errorNotice}>{exportError}</div> : null}
      <div className={styles.vacancyTitle}>
        <Link href={`/recruiter/vacancies/${vacancyId}`} className={styles.backLink}>
          {t.recruiter.applicants.backTo} {vacancy?.title ?? "vacancy"}
        </Link>
        <Badge tone="neutral">{applicants.length} {t.recruiter.applicants.title.toLowerCase()}</Badge>
        <Button
          type="button"
          size="sm"
          variant="secondary"
          loading={isExporting}
          onClick={() => {
            setExportError("");
            setIsExporting(true);
            exportApplicantsCSV(vacancyId)
              .catch(() => {
                setExportError(t.recruiter.applicants.csvExportFailed);
              })
              .finally(() => setIsExporting(false));
          }}
        >
          {t.recruiter.applicants.exportCSV}
        </Button>
      </div>

      <div className={styles.filters}>
        <input
          type="text"
          placeholder={t.recruiter.applicants.searchByName}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className={styles.searchInput}
        />
        <select
          value={stageFilter}
          onChange={(e) => setStageFilter(e.target.value)}
          className={styles.stageSelect}
        >
          <option value="">{t.recruiter.applicants.allStages}</option>
          {stages.map((s) => (
            <option key={s} value={s}>{formatStage(s)}</option>
          ))}
        </select>
      </div>

      {applicants.length === 0 ? (
        <EmptyState
          title={t.recruiter.applicants.noApplicants}
          description={t.recruiter.applicants.noApplicantsDesc}
        />
      ) : (
        <div className={styles.list}>
          {applicants.map((applicant) => {
            const name = `${applicant.candidate.first_name} ${applicant.candidate.last_name}`.trim();
            const filteredName = search
              ? name.toLowerCase().includes(search.toLowerCase())
              : true;

            if (!filteredName) return null;

            return (
              <article className={styles.card} key={applicant.id}>
                <div className={styles.avatar} aria-hidden="true">
                  {applicant.candidate.first_name.slice(0, 1).toUpperCase()}
                </div>
                <div className={styles.main}>
                  <h2>{name || t.recruiter.applicants.unknown}</h2>
                  <p className={styles.title}>{applicant.candidate.current_title || t.recruiter.applicants.noTitle}</p>
                  <p className={styles.location}>
                    {[applicant.candidate.city, applicant.candidate.country].filter(Boolean).join(", ") || t.recruiter.applicants.locationUnknown}
                  </p>
                  <p className={styles.date}>{t.recruiter.applicants.appliedOn} {formatDate(applicant.applied_at)}</p>
                  {applicant.match_score != null ? (
                    <p className={styles.score}>{t.recruiter.applicants.match} {applicant.match_score}%</p>
                  ) : null}
                </div>
                <div className={styles.side}>
                  <Badge tone={stageTone(applicant.stage)}>{formatStage(applicant.stage)}</Badge>
                  {applicant.resume_file_id ? (
                    <Button
                      type="button"
                      size="sm"
                      variant="secondary"
                      onClick={() => {
                        setDownloadError("");
                        downloadResume(applicant.resume_file_id!).catch((requestError: unknown) => {
                          setDownloadError(t.recruiter.applicants.resumeDownloadFailed);
                        });
                      }}
                    >
                      {t.recruiter.applicants.resume}
                    </Button>
                  ) : null}
                  <Button href={`/recruiter/applications/${applicant.id}`} size="sm">{t.recruiter.applicants.viewDetails}</Button>
                  {applicant.status === "active" && applicant.stage !== "rejected" && applicant.stage !== "hired" ? (
                    <Button type="button" size="sm" variant="secondary" onClick={() => setScheduleTarget(applicant)}>
                      {t.recruiter.applicants.schedule}
                    </Button>
                  ) : null}
                </div>
              </article>
            );
          })}
        </div>
      )}
      <ScheduleInterviewModal
        applicant={scheduleTarget}
        open={Boolean(scheduleTarget)}
        onClose={() => setScheduleTarget(null)}
      />
    </div>
  );
}

export default function RecruiterApplicantsPage() {
  const t = useT();
  const params = useParams<{ id: string }>();
  const vacancyId = params?.id ?? "";

  return (
    <>
      <DashboardPageHeading title={t.recruiter.applicants.title} subtitle={t.recruiter.applicants.subtitle} />
      <ApplicantsContent vacancyId={vacancyId} />
    </>
  );
}
