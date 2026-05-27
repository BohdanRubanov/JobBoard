"use client";

import { useParams } from "next/navigation";
import { useState } from "react";

import {
  type Interview,
  useCancelInterviewMutation,
  useChangeApplicationStageMutation,
  useGetRecruiterApplicationQuery,
  useRejectApplicationMutation,
  useScheduleInterviewMutation,
  useUpdateInterviewMutation
} from "@/entities/application/api/applicationsApi";
import { getApiErrorMessage, getApiErrorStatus } from "@/shared/api/error";
import { getApiBaseUrl } from "@/shared/config/env";
import { text } from "@/shared/text";
import { Badge, Button, EmptyState, ErrorState, Modal, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./ApplicantDetailPage.module.scss";

const STAGES = [
  { value: "submitted", label: text.stages.submitted },
  { value: "reviewing", label: text.stages.reviewing },
  { value: "interview", label: text.stages.interview },
  { value: "offer", label: text.stages.offer },
  { value: "hired", label: text.stages.hired }
];

function stageTone(stage: string): "neutral" | "success" | "warning" | "danger" {
  if (stage === "offer" || stage === "hired") return "success";
  if (stage === "interview") return "warning";
  if (stage === "rejected") return "danger";
  return "neutral";
}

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

function toLocalDateTimeValue(value: string | Date): string {
  const date = typeof value === "string" ? new Date(value) : value;
  const offset = date.getTimezoneOffset();
  const local = new Date(date.getTime() - offset * 60_000);
  return local.toISOString().slice(0, 16);
}

async function downloadResume(fileId: string, filename: string) {
  const token = window.localStorage.getItem("access_token");
  const response = await fetch(`${getApiBaseUrl()}/files/${fileId}/download`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined
  });
  if (!response.ok) {
    throw new Error(text.recruiter.applicants.resumeDownloadFailed);
  }
  const blob = await response.blob();
  const url = window.URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
}

function InterviewModal({
  applicationId,
  interview,
  open,
  onClose,
  onSaved
}: {
  applicationId: string;
  interview: Interview | null;
  open: boolean;
  onClose: () => void;
  onSaved: (message: string) => void;
}) {
  const [scheduleInterview, scheduleState] = useScheduleInterviewMutation();
  const [updateInterview, updateState] = useUpdateInterviewMutation();
  const [scheduledAt, setScheduledAt] = useState(() => toLocalDateTimeValue(interview?.scheduled_at ?? new Date(Date.now() + 24 * 60 * 60 * 1000)));
  const [duration, setDuration] = useState(() => String(interview?.duration_minutes ?? 30));
  const [location, setLocation] = useState(() => interview?.location ?? "");
  const [meetingUrl, setMeetingUrl] = useState(() => interview?.meeting_url ?? "");
  const [notes, setNotes] = useState(() => interview?.notes ?? "");
  const [error, setError] = useState("");

  async function handleSave() {
    setError("");
    const parsedDate = new Date(scheduledAt);
    if (Number.isNaN(parsedDate.getTime()) || parsedDate <= new Date()) {
      setError(text.recruiter.applicationDetail.interviewModal.chooseFuture);
      return;
    }

    const body = {
      scheduled_at: parsedDate.toISOString(),
      duration_minutes: Number(duration) || 30,
      location: location.trim(),
      meeting_url: meetingUrl.trim(),
      notes: notes.trim()
    };

    try {
      if (interview) {
        await updateInterview({ id: interview.id, applicationId, body }).unwrap();
        onSaved(text.recruiter.applicationDetail.interviewModal.updated);
      } else {
        await scheduleInterview({ applicationId, body }).unwrap();
        onSaved(text.recruiter.applicationDetail.interviewModal.scheduled);
      }
      onClose();
    } catch (err) {
      setError(getApiErrorMessage(err));
    }
  }

  const saving = scheduleState.isLoading || updateState.isLoading;

  return (
    <Modal
      open={open}
      title={interview ? text.recruiter.applicationDetail.interviewModal.rescheduleTitle : text.recruiter.applicationDetail.interviewModal.scheduleTitle}
      onClose={saving ? () => undefined : onClose}
    >
      <div className={styles.modalGrid}>
        <label>
          <span>{text.recruiter.applicants.scheduleModal.dateTime}</span>
          <input type="datetime-local" value={scheduledAt} onChange={(event) => setScheduledAt(event.target.value)} />
        </label>
        <label>
          <span>{text.recruiter.applicants.scheduleModal.duration}</span>
          <select value={duration} onChange={(event) => setDuration(event.target.value)}>
            <option value="30">{text.recruiter.applicants.scheduleModal.min30}</option>
            <option value="45">{text.recruiter.applicants.scheduleModal.min45}</option>
            <option value="60">{text.recruiter.applicants.scheduleModal.min60}</option>
            <option value="90">{text.recruiter.applicants.scheduleModal.min90}</option>
          </select>
        </label>
        <label>
          <span>{text.recruiter.applicants.scheduleModal.location}</span>
          <input value={location} onChange={(event) => setLocation(event.target.value)} placeholder={text.recruiter.applicants.scheduleModal.locationPlaceholder} />
        </label>
        <label>
          <span>{text.recruiter.applicants.scheduleModal.meetingLink}</span>
          <input value={meetingUrl} onChange={(event) => setMeetingUrl(event.target.value)} placeholder={text.recruiter.applicants.scheduleModal.meetingLinkPlaceholder} />
        </label>
        <label className={styles.full}>
          <span>{text.recruiter.applicants.scheduleModal.notes}</span>
          <textarea value={notes} onChange={(event) => setNotes(event.target.value)} rows={3} />
        </label>
      </div>
      {error ? <div className={styles.errorNotice}>{error}</div> : null}
      <div className={styles.modalActions}>
        <Button type="button" variant="secondary" disabled={saving} onClick={onClose}>
          {text.recruiter.applicants.scheduleModal.cancel}
        </Button>
        <Button type="button" loading={saving} onClick={handleSave}>
          {interview ? text.recruiter.applicationDetail.interviewModal.saveChanges : text.recruiter.applicants.scheduleModal.schedule}
        </Button>
      </div>
    </Modal>
  );
}

function ApplicantDetailContent({ id }: { id: string }) {
  const { data: app, isLoading, error, refetch } = useGetRecruiterApplicationQuery(id);
  const [changeStage, changeStageState] = useChangeApplicationStageMutation();
  const [rejectApp, rejectState] = useRejectApplicationMutation();
  const [cancelInterview, cancelState] = useCancelInterviewMutation();

  const [showStageModal, setShowStageModal] = useState(false);
  const [showRejectModal, setShowRejectModal] = useState(false);
  const [interviewTarget, setInterviewTarget] = useState<Interview | null | undefined>(undefined);
  const [selectedStage, setSelectedStage] = useState("");
  const [rejectReason, setRejectReason] = useState("");
  const [actionError, setActionError] = useState("");
  const [actionSuccess, setActionSuccess] = useState("");
  const [downloadError, setDownloadError] = useState("");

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
        title={text.recruiter.applicationDetail.notFound}
        description={text.recruiter.applicationDetail.notFoundDesc}
        action={
          <Button type="button" variant="secondary" onClick={() => history.back()}>
            {text.recruiter.applicationDetail.goBack}
          </Button>
        }
      />
    );
  }

  if (error || !app) {
    return (
      <ErrorState
        message={error ? getApiErrorMessage(error) : text.recruiter.applicationDetail.couldNotLoad}
        action={<Button onClick={() => refetch()}>{text.common.retry}</Button>}
      />
    );
  }

  async function handleChangeStage() {
    if (!selectedStage) return;
    setActionError("");
    setActionSuccess("");
    try {
      await changeStage({ id, stage: selectedStage }).unwrap();
      setActionSuccess(`${text.recruiter.applicationDetail.stageUpdatedPrefix} ${formatStage(selectedStage)}.`);
      setShowStageModal(false);
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  async function handleReject() {
    setActionError("");
    setActionSuccess("");
    try {
      await rejectApp({ id, reason: rejectReason }).unwrap();
      setActionSuccess(text.recruiter.applicationDetail.appRejected);
      setShowRejectModal(false);
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  async function handleCancelInterview(interview: Interview) {
    setActionError("");
    setActionSuccess("");
    try {
      await cancelInterview({ id: interview.id, applicationId: id }).unwrap();
      setActionSuccess(text.recruiter.applicationDetail.interviewCancelled);
    } catch (err) {
      setActionError(getApiErrorMessage(err));
    }
  }

  const candidateName = `${app.candidate.first_name} ${app.candidate.last_name}`.trim();
  const isRejected = app.stage === "rejected";
  const isHired = app.stage === "hired";
  const isFinalized = isRejected || isHired;
  const interviews = [...(app.interviews ?? [])].sort((a, b) => new Date(a.scheduled_at).getTime() - new Date(b.scheduled_at).getTime());

  return (
    <div className={styles.stack}>
      {actionError ? <div className={styles.errorNotice}>{actionError}</div> : null}
      {actionSuccess ? <div className={styles.successNotice}>{actionSuccess}</div> : null}

      <section className={styles.panel}>
        <div className={styles.header}>
          <div>
            <h2>{candidateName || text.recruiter.applicationDetail.unknownCandidate}</h2>
            <p className={styles.subtle}>{app.candidate.current_title || text.recruiter.applicationDetail.noTitle}</p>
            {(app.candidate.city || app.candidate.country) ? (
              <p className={styles.subtle}>
                {[app.candidate.city, app.candidate.country].filter(Boolean).join(", ")}
              </p>
            ) : null}
          </div>
          <Badge tone={stageTone(app.stage)}>{formatStage(app.stage)}</Badge>
        </div>
      </section>

      <section className={styles.panel}>
        <h3>{text.recruiter.applicationDetail.appDetails}</h3>
        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>{text.recruiter.applicationDetail.appliedFor}</span>
            <strong>{app.vacancy.title}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.recruiter.applicationDetail.appliedOn}</span>
            <strong>{formatDate(app.applied_at)}</strong>
          </div>
          {app.reviewed_at ? (
            <div className={styles.fact}>
              <span>{text.recruiter.applicationDetail.reviewed}</span>
              <strong>{formatDate(app.reviewed_at)}</strong>
            </div>
          ) : null}
          <div className={styles.fact}>
            <span>{text.recruiter.applicationDetail.status}</span>
            <strong style={{ textTransform: "capitalize" }}>{app.status}</strong>
          </div>
        </div>
      </section>

      <section className={styles.panel}>
        <h3>{text.recruiter.applicationDetail.contactAndResume}</h3>
        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>{text.recruiter.applicationDetail.email}</span>
            <strong>{app.candidate.email || text.recruiter.applicationDetail.notAvailable}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.recruiter.applicationDetail.phone}</span>
            <strong>{app.candidate.phone || text.recruiter.applicationDetail.notAvailable}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.recruiter.applicationDetail.resume}</span>
            <strong>{app.resume_file?.original_name ?? text.recruiter.applicationDetail.noResumeAttached}</strong>
          </div>
        </div>
        {app.resume_file ? (
          <Button
            type="button"
            variant="secondary"
            onClick={() => {
              setDownloadError("");
              downloadResume(app.resume_file!.id, app.resume_file!.original_name).catch((requestError: unknown) => {
                setDownloadError(text.recruiter.applicants.resumeDownloadFailed);
              });
            }}
          >
            {text.recruiter.applicationDetail.downloadResume}
          </Button>
        ) : null}
        {downloadError ? <div className={styles.errorNotice}>{downloadError}</div> : null}
      </section>

      <section className={styles.panel}>
        <h3>{text.recruiter.applicationDetail.skills}</h3>
        {app.candidate.skills && app.candidate.skills.length > 0 ? (
          <div className={styles.pills}>
            {app.candidate.skills.map((skill) => <span key={skill.id}>{skill.name}</span>)}
          </div>
        ) : (
          <p className={styles.subtle}>{text.recruiter.applicationDetail.noSkillsFromCandidate}</p>
        )}
      </section>

      {app.cover_letter ? (
        <section className={styles.panel}>
          <h3>{text.recruiter.applicationDetail.coverLetter}</h3>
          <p className={styles.coverLetter}>{app.cover_letter}</p>
        </section>
      ) : null}

      <section className={styles.panel}>
        <div className={styles.sectionHeader}>
          <div>
            <h3>{text.recruiter.applicationDetail.interviews}</h3>
            <p className={styles.subtle}>{text.recruiter.applicationDetail.scheduledMeetings}</p>
          </div>
          {!isFinalized ? (
            <Button type="button" size="sm" onClick={() => setInterviewTarget(null)}>
              {text.recruiter.applicationDetail.scheduleInterviewBtn}
            </Button>
          ) : null}
        </div>
        {interviews.length > 0 ? (
          <div className={styles.interviewsList}>
            {interviews.map((interview) => {
              const canChange = interview.status !== "cancelled" && interview.status !== "completed" && !isFinalized;
              return (
                <article key={interview.id} className={styles.interviewCard}>
                  <div>
                    <strong>{formatDateTime(interview.scheduled_at)}</strong>
                    <p>{interview.duration_minutes} minutes · {interview.status}</p>
                    {interview.location ? <p>{interview.location}</p> : null}
                    {interview.meeting_url ? (
                      <a href={interview.meeting_url} target="_blank" rel="noreferrer">
                        {text.recruiter.applicationDetail.meetingLink}
                      </a>
                    ) : null}
                    {interview.notes ? <p className={styles.interviewNotes}>{interview.notes}</p> : null}
                  </div>
                  {canChange ? (
                    <div className={styles.interviewActions}>
                      <Button type="button" size="sm" variant="secondary" onClick={() => setInterviewTarget(interview)}>
                        {text.recruiter.applicationDetail.reschedule}
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        variant="danger"
                        loading={cancelState.isLoading}
                        onClick={() => handleCancelInterview(interview)}
                      >
                        {text.common.cancel}
                      </Button>
                    </div>
                  ) : null}
                </article>
              );
            })}
          </div>
        ) : (
          <p className={styles.subtle}>{text.recruiter.applicationDetail.noInterviewsYet}</p>
        )}
      </section>

      <div className={styles.actions}>
        <Button href={`/recruiter/vacancies/${app.vacancy_id}/applicants`} variant="secondary">{text.recruiter.applicationDetail.backToApplicants}</Button>
        {!isFinalized ? (
          <>
            <Button
              type="button"
              onClick={() => { setSelectedStage(app.stage); setShowStageModal(true); }}
            >
              {text.recruiter.applicationDetail.changeStage}
            </Button>
            <Button type="button" variant="secondary" onClick={() => setInterviewTarget(null)}>
              {text.recruiter.applicationDetail.scheduleInterviewBtn}
            </Button>
            <Button
              type="button"
              variant="danger"
              onClick={() => setShowRejectModal(true)}
            >
              {text.recruiter.applicationDetail.reject}
            </Button>
          </>
        ) : null}
      </div>

      <Modal
        open={showStageModal}
        title={text.recruiter.applicationDetail.stageModal.title}
        onClose={() => setShowStageModal(false)}
      >
        <div className={styles.stageSelect}>
          {STAGES.map((s) => (
            <button
              key={s.value}
              type="button"
              className={`${styles.stageOption} ${selectedStage === s.value ? styles.selected : ""}`}
              onClick={() => setSelectedStage(s.value)}
            >
              {s.label}
            </button>
          ))}
        </div>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setShowStageModal(false)}>
            {text.common.cancel}
          </Button>
          <Button
            type="button"
            loading={changeStageState.isLoading}
            disabled={!selectedStage || selectedStage === app.stage}
            onClick={handleChangeStage}
          >
            {text.recruiter.applicationDetail.stageModal.update}
          </Button>
        </div>
      </Modal>

      <Modal
        open={showRejectModal}
        title={text.recruiter.applicationDetail.rejectModal.title}
        onClose={() => setShowRejectModal(false)}
      >
        <p>{candidateName}&apos;s {text.recruiter.applicationDetail.rejectModal.intro} {app.vacancy.title}?</p>
        <div className={styles.field}>
          <label htmlFor="reject_reason">{text.recruiter.applicationDetail.rejectModal.reasonLabel}</label>
          <textarea
            id="reject_reason"
            className={styles.rejectReason}
            value={rejectReason}
            onChange={(e) => setRejectReason(e.target.value)}
            placeholder={text.recruiter.applicationDetail.rejectModal.placeholder}
            rows={3}
            maxLength={2000}
          />
        </div>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setShowRejectModal(false)}>
            {text.common.cancel}
          </Button>
          <Button
            type="button"
            variant="danger"
            loading={rejectState.isLoading}
            onClick={handleReject}
          >
            {text.recruiter.applicationDetail.rejectModal.rejectBtn}
          </Button>
        </div>
      </Modal>

      <InterviewModal
        key={interviewTarget === undefined ? "closed" : interviewTarget?.id ?? "new"}
        applicationId={id}
        interview={interviewTarget ?? null}
        open={interviewTarget !== undefined}
        onClose={() => setInterviewTarget(undefined)}
        onSaved={setActionSuccess}
      />
    </div>
  );
}

export default function RecruiterApplicantDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";

  return (
    <>
      <DashboardPageHeading title={text.recruiter.applicationDetail.title} subtitle={text.recruiter.applicationDetail.subtitle} />
      <ApplicantDetailContent id={id} />
    </>
  );
}
