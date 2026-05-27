"use client";

import { useState } from "react";

import {
  useArchiveVacancyMutation,
  useCloseVacancyMutation,
  useGetRecruiterVacancyQuery,
  usePublishVacancyMutation
} from "@/entities/vacancy/api/vacanciesApi";
import { formatPublishedDate, formatVacancyEnum, formatVacancyLocation, formatVacancySalary } from "@/entities/vacancy/model/format";
import type { Vacancy } from "@/entities/vacancy/model/types";
import { getApiErrorMessage } from "@/shared/api/error";
import { Badge, Button, ErrorState, Modal, Skeleton } from "@/shared/ui";

import styles from "./VacancyManagement.module.scss";

type RecruiterVacancyDetailProps = {
  id: string;
};

function statusTone(status?: string): "neutral" | "success" | "warning" | "danger" {
  if (status === "published") return "success";
  if (status === "draft") return "warning";
  if (status === "archived") return "danger";
  return "neutral";
}

function requirementCount(value?: string): number {
  return (value ?? "")
    .split(/\n|;|•/)
    .map((item) => item.trim().replace(/^[-*]\s*/, ""))
    .filter(Boolean).length;
}

export function RecruiterVacancyDetail({ id }: RecruiterVacancyDetailProps) {
  const { data: vacancy, isLoading, error, refetch } = useGetRecruiterVacancyQuery(id);
  const [publishVacancy, publishState] = usePublishVacancyMutation();
  const [closeVacancy, closeState] = useCloseVacancyMutation();
  const [archiveVacancy, archiveState] = useArchiveVacancyMutation();
  const [confirmAction, setConfirmAction] = useState<"close" | "archive" | null>(null);
  const [actionError, setActionError] = useState("");
  const [success, setSuccess] = useState("");
  const isMutating = publishState.isLoading || closeState.isLoading || archiveState.isLoading;
  const publishIssues =
    vacancy?.status === "draft"
      ? [
          !vacancy.salaryMax ? "salary max" : "",
          requirementCount(vacancy.requirements) < 3 ? "at least 3 requirements" : ""
        ].filter(Boolean)
      : [];

  async function runPublish(current: Vacancy) {
    setActionError("");
    setSuccess("");
    try {
      await publishVacancy(current.id).unwrap();
      setSuccess("Published successfully. Your vacancy is now live to candidates.");
    } catch (requestError) {
      setActionError(getApiErrorMessage(requestError));
    }
  }

  async function runConfirmedAction() {
    if (!vacancy || !confirmAction) {
      return;
    }

    setActionError("");
    setSuccess("");
    try {
      if (confirmAction === "close") {
        await closeVacancy(vacancy.id).unwrap();
        setSuccess("Vacancy closed successfully.");
      } else {
        await archiveVacancy(vacancy.id).unwrap();
        setSuccess("Vacancy archived successfully.");
      }
      setConfirmAction(null);
    } catch (requestError) {
      setActionError(getApiErrorMessage(requestError));
    }
  }

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1.5rem" }}>
        <Skeleton rows={2} />
        <Skeleton rows={6} />
      </div>
    );
  }

  if (error || !vacancy) {
    return <ErrorState message={error ? getApiErrorMessage(error) : "Vacancy not found."} action={<Button onClick={() => refetch()}>Retry</Button>} />;
  }

  return (
    <div className={styles.stack}>
      {actionError ? <div className={`${styles.notice} ${styles.error}`}>{actionError}</div> : null}
      {success ? <div className={`${styles.notice} ${styles.success}`}>{success}</div> : null}

      <section className={styles.panel}>
        <div className={styles.detailHeader}>
          <div>
            <h2>{vacancy.title}</h2>
            <p className={styles.subtle}>
              {vacancy.company.name} · {formatVacancyLocation(vacancy)} · {formatVacancyEnum(vacancy.employmentType)}
            </p>
          </div>
          <Badge tone={statusTone(vacancy.status)}>{formatVacancyEnum(vacancy.status ?? "draft")}</Badge>
        </div>

        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>Salary</span>
            <strong>{formatVacancySalary(vacancy) ?? "Not listed"}</strong>
          </div>
          <div className={styles.fact}>
            <span>Workplace</span>
            <strong>{formatVacancyEnum(vacancy.workplaceType)}</strong>
          </div>
          <div className={styles.fact}>
            <span>Published</span>
            <strong>{formatPublishedDate(vacancy.publishedAt)}</strong>
          </div>
          <div className={styles.fact}>
            <span>Updated</span>
            <strong>{formatPublishedDate(vacancy.updatedAt)}</strong>
          </div>
        </div>
      </section>

      <section className={styles.panel}>
        <h2>Overview</h2>
        <div className={styles.copyBlock}>{vacancy.description || "No description yet."}</div>
      </section>

      <section className={styles.panel}>
        <h2>Requirements</h2>
        <div className={styles.copyBlock}>{vacancy.requirements || "No requirements yet."}</div>
      </section>

      <section className={styles.panel}>
        <h2>Benefits</h2>
        <div className={styles.copyBlock}>{vacancy.benefits || "No benefits yet."}</div>
        <div className={styles.actions}>
          <Button href={`/recruiter/vacancies/${vacancy.id}/edit`} variant="secondary">Edit vacancy</Button>
          <Button href={`/recruiter/vacancies/${vacancy.id}/applicants`} variant="secondary">View applicants</Button>
          {vacancy.status === "draft" ? (
            <>
              {publishIssues.length > 0 ? (
                <p className={styles.inlineWarning}>Add {publishIssues.join(" and ")} before publishing.</p>
              ) : null}
              <Button type="button" loading={isMutating} disabled={publishIssues.length > 0} onClick={() => runPublish(vacancy)}>
                Publish vacancy
              </Button>
            </>
          ) : null}
          {vacancy.status === "published" ? (
            <Button type="button" variant="secondary" onClick={() => setConfirmAction("close")}>
              Close vacancy
            </Button>
          ) : null}
          {vacancy.status !== "archived" ? (
            <Button type="button" variant="danger" onClick={() => setConfirmAction("archive")}>
              Archive vacancy
            </Button>
          ) : null}
        </div>
      </section>

      <Modal
        open={Boolean(confirmAction)}
        title={confirmAction === "close" ? "Close vacancy?" : "Archive vacancy?"}
        onClose={() => setConfirmAction(null)}
      >
        <p>
          {confirmAction === "close"
            ? `Close "${vacancy.title}" so candidates no longer see it publicly.`
            : `Archive "${vacancy.title}". This is the available delete-like behavior for vacancies.`}
        </p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setConfirmAction(null)}>
            Cancel
          </Button>
          <Button type="button" variant="danger" loading={isMutating} onClick={runConfirmedAction}>
            {confirmAction === "close" ? "Close vacancy" : "Archive vacancy"}
          </Button>
        </div>
      </Modal>
    </div>
  );
}
