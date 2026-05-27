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
import { Badge, Button, EmptyState, ErrorState, Modal, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./ApplicantDetailPage.module.scss";

const STAGES = [
  { value: "submitted", label: "Submitted" },
  { value: "reviewing", label: "In review" },
  { value: "interview", label: "Interview" },
  { value: "offer", label: "Offer" },
  { value: "hired", label: "Hired" }
];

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
    throw new Error("Resume download failed.");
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
      setError("Choose a future date and time.");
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
        onSaved("Interview updated.");
      } else {
        await scheduleInterview({ applicationId, body }).unwrap();
        onSaved("Interview scheduled.");
      }
      onClose();
    } catch (err) {
      setError(getApiErrorMessage(err));
    }
  }

  const saving = scheduleState.isLoading || updateState.isLoading;

  return (
    <Modal open={open} title={interview ? "Reschedule interview" : "Schedule interview"} onClose={saving ? () => undefined : onClose}>
      <div className={styles.modalGrid}>
        <label>
          <span>Date and time</span>
          <input type="datetime-local" value={scheduledAt} onChange={(event) => setScheduledAt(event.target.value)} />
        </label>
        <label>
          <span>Duration</span>
          <select value={duration} onChange={(event) => setDuration(event.target.value)}>
            <option value="30">30 minutes</option>
            <option value="45">45 minutes</option>
            <option value="60">60 minutes</option>
            <option value="90">90 minutes</option>
          </select>
        </label>
        <label>
          <span>Location</span>
          <input value={location} onChange={(event) => setLocation(event.target.value)} placeholder="Office address or phone" />
        </label>
        <label>
          <span>Meeting link</span>
          <input value={meetingUrl} onChange={(event) => setMeetingUrl(event.target.value)} placeholder="https://meet.example.com/..." />
        </label>
        <label className={styles.full}>
          <span>Notes</span>
          <textarea value={notes} onChange={(event) => setNotes(event.target.value)} rows={3} />
        </label>
      </div>
      {error ? <div className={styles.errorNotice}>{error}</div> : null}
      <div className={styles.modalActions}>
        <Button type="button" variant="secondary" disabled={saving} onClick={onClose}>
          Cancel
        </Button>
        <Button type="button" loading={saving} onClick={handleSave}>
          {interview ? "Save changes" : "Schedule interview"}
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
        title="Application not found"
        description="This application may have been removed."
        action={
          <Button type="button" variant="secondary" onClick={() => history.back()}>
            Go back
          </Button>
        }
      />
    );
  }

  if (error || !app) {
    return (
      <ErrorState
        message={error ? getApiErrorMessage(error) : "Application could not be loaded."}
        action={<Button onClick={() => refetch()}>Retry</Button>}
      />
    );
  }

  async function handleChangeStage() {
    if (!selectedStage) return;
    setActionError("");
    setActionSuccess("");
    try {
      await changeStage({ id, stage: selectedStage }).unwrap();
      setActionSuccess(`Stage updated to ${formatStage(selectedStage)}.`);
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
      setActionSuccess("Application rejected.");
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
      setActionSuccess("Interview cancelled.");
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
            <h2>{candidateName || "Unknown candidate"}</h2>
            <p className={styles.subtle}>{app.candidate.current_title || "No title"}</p>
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
        <h3>Application details</h3>
        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>Applied for</span>
            <strong>{app.vacancy.title}</strong>
          </div>
          <div className={styles.fact}>
            <span>Applied on</span>
            <strong>{formatDate(app.applied_at)}</strong>
          </div>
          {app.reviewed_at ? (
            <div className={styles.fact}>
              <span>Reviewed</span>
              <strong>{formatDate(app.reviewed_at)}</strong>
            </div>
          ) : null}
          <div className={styles.fact}>
            <span>Status</span>
            <strong style={{ textTransform: "capitalize" }}>{app.status}</strong>
          </div>
        </div>
      </section>

      <section className={styles.panel}>
        <h3>Contact and resume</h3>
        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>Email</span>
            <strong>{app.candidate.email || "Not available"}</strong>
          </div>
          <div className={styles.fact}>
            <span>Phone</span>
            <strong>{app.candidate.phone || "Not available"}</strong>
          </div>
          <div className={styles.fact}>
            <span>Resume</span>
            <strong>{app.resume_file?.original_name ?? "No resume attached"}</strong>
          </div>
        </div>
        {app.resume_file ? (
          <Button
            type="button"
            variant="secondary"
            onClick={() => {
              setDownloadError("");
              downloadResume(app.resume_file!.id, app.resume_file!.original_name).catch((requestError: unknown) => {
                setDownloadError(requestError instanceof Error ? requestError.message : "Resume download failed.");
              });
            }}
          >
            Download resume
          </Button>
        ) : null}
        {downloadError ? <div className={styles.errorNotice}>{downloadError}</div> : null}
      </section>

      <section className={styles.panel}>
        <h3>Skills</h3>
        {app.candidate.skills && app.candidate.skills.length > 0 ? (
          <div className={styles.pills}>
            {app.candidate.skills.map((skill) => <span key={skill.id}>{skill.name}</span>)}
          </div>
        ) : (
          <p className={styles.subtle}>No skills added by candidate yet.</p>
        )}
      </section>

      {app.cover_letter ? (
        <section className={styles.panel}>
          <h3>Cover letter</h3>
          <p className={styles.coverLetter}>{app.cover_letter}</p>
        </section>
      ) : null}

      <section className={styles.panel}>
        <div className={styles.sectionHeader}>
          <div>
            <h3>Interviews</h3>
            <p className={styles.subtle}>Scheduled meetings with this applicant.</p>
          </div>
          {!isFinalized ? (
            <Button type="button" size="sm" onClick={() => setInterviewTarget(null)}>
              Schedule interview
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
                        Meeting link
                      </a>
                    ) : null}
                    {interview.notes ? <p className={styles.interviewNotes}>{interview.notes}</p> : null}
                  </div>
                  {canChange ? (
                    <div className={styles.interviewActions}>
                      <Button type="button" size="sm" variant="secondary" onClick={() => setInterviewTarget(interview)}>
                        Reschedule
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        variant="danger"
                        loading={cancelState.isLoading}
                        onClick={() => handleCancelInterview(interview)}
                      >
                        Cancel
                      </Button>
                    </div>
                  ) : null}
                </article>
              );
            })}
          </div>
        ) : (
          <p className={styles.subtle}>No interviews scheduled yet.</p>
        )}
      </section>

      <div className={styles.actions}>
        <Button href={`/recruiter/vacancies/${app.vacancy_id}/applicants`} variant="secondary">Back to applicants</Button>
        {!isFinalized ? (
          <>
            <Button
              type="button"
              onClick={() => { setSelectedStage(app.stage); setShowStageModal(true); }}
            >
              Change stage
            </Button>
            <Button type="button" variant="secondary" onClick={() => setInterviewTarget(null)}>
              Schedule interview
            </Button>
            <Button
              type="button"
              variant="danger"
              onClick={() => setShowRejectModal(true)}
            >
              Reject
            </Button>
          </>
        ) : null}
      </div>

      <Modal
        open={showStageModal}
        title="Change application stage"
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
            Cancel
          </Button>
          <Button
            type="button"
            loading={changeStageState.isLoading}
            disabled={!selectedStage || selectedStage === app.stage}
            onClick={handleChangeStage}
          >
            Update stage
          </Button>
        </div>
      </Modal>

      <Modal
        open={showRejectModal}
        title="Reject application?"
        onClose={() => setShowRejectModal(false)}
      >
        <p>Reject {candidateName}&apos;s application for {app.vacancy.title}?</p>
        <div className={styles.field}>
          <label htmlFor="reject_reason">Reason (optional)</label>
          <textarea
            id="reject_reason"
            className={styles.rejectReason}
            value={rejectReason}
            onChange={(e) => setRejectReason(e.target.value)}
            placeholder="Provide a reason for the candidate..."
            rows={3}
            maxLength={2000}
          />
        </div>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setShowRejectModal(false)}>
            Cancel
          </Button>
          <Button
            type="button"
            variant="danger"
            loading={rejectState.isLoading}
            onClick={handleReject}
          >
            Reject application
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
      <DashboardPageHeading title="Applicant details" subtitle="Review and manage this application." />
      <ApplicantDetailContent id={id} />
    </>
  );
}
