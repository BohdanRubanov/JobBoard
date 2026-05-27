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
import { useT } from "@/shared/i18n";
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
  const t = useT();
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
      setSuccess(t.recruiter.vacancyDetail.publishedSuccess);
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
        setSuccess(t.recruiter.vacancyDetail.closedSuccess);
      } else {
        await archiveVacancy(vacancy.id).unwrap();
        setSuccess(t.recruiter.vacancyDetail.archivedSuccess);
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
    return <ErrorState message={error ? getApiErrorMessage(error) : t.recruiter.vacancyDetail.notFound} action={<Button onClick={() => refetch()}>{t.recruiter.vacancyDetail.retry}</Button>} />;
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
            <span>{t.recruiter.vacancyDetail.salary}</span>
            <strong>{formatVacancySalary(vacancy) ?? t.recruiter.vacancyDetail.notListed}</strong>
          </div>
          <div className={styles.fact}>
            <span>{t.recruiter.vacancyDetail.workplace}</span>
            <strong>{formatVacancyEnum(vacancy.workplaceType)}</strong>
          </div>
          <div className={styles.fact}>
            <span>{t.recruiter.vacancyDetail.published}</span>
            <strong>{formatPublishedDate(vacancy.publishedAt)}</strong>
          </div>
          <div className={styles.fact}>
            <span>{t.recruiter.vacancyDetail.updated}</span>
            <strong>{formatPublishedDate(vacancy.updatedAt)}</strong>
          </div>
        </div>
      </section>

      <section className={styles.panel}>
        <h2>{t.recruiter.vacancyDetail.overview}</h2>
        <div className={styles.copyBlock}>{vacancy.description || t.recruiter.vacancyDetail.noDesc}</div>
      </section>

      <section className={styles.panel}>
        <h2>{t.recruiter.vacancyDetail.requirements}</h2>
        <div className={styles.copyBlock}>{vacancy.requirements || t.recruiter.vacancyDetail.noReqs}</div>
      </section>

      <section className={styles.panel}>
        <h2>{t.recruiter.vacancyDetail.benefits}</h2>
        <div className={styles.copyBlock}>{vacancy.benefits || t.recruiter.vacancyDetail.noBenefits}</div>
        <div className={styles.actions}>
          <Button href={`/recruiter/vacancies/${vacancy.id}/edit`} variant="secondary">{t.recruiter.vacancyDetail.edit}</Button>
          <Button href={`/recruiter/vacancies/${vacancy.id}/applicants`} variant="secondary">{t.recruiter.vacancyDetail.viewApplicants}</Button>
          {vacancy.status === "draft" ? (
            <>
              {publishIssues.length > 0 ? (
                <p className={styles.inlineWarning}>
                  {t.recruiter.vacancyDetail.addBeforePublishing} {publishIssues.join(` ${t.recruiter.vacancyDetail.andBeforePublishing} `)} {t.recruiter.vacancyDetail.beforePublishing}
                </p>
              ) : null}
              <Button type="button" loading={isMutating} disabled={publishIssues.length > 0} onClick={() => runPublish(vacancy)}>
                {t.recruiter.vacancyDetail.publishVacancy}
              </Button>
            </>
          ) : null}
          {vacancy.status === "published" ? (
            <Button type="button" variant="secondary" onClick={() => setConfirmAction("close")}>
              {t.recruiter.vacancyDetail.closeVacancy}
            </Button>
          ) : null}
          {vacancy.status !== "archived" ? (
            <Button type="button" variant="danger" onClick={() => setConfirmAction("archive")}>
              {t.recruiter.vacancyDetail.archiveVacancy}
            </Button>
          ) : null}
        </div>
      </section>

      <Modal
        open={Boolean(confirmAction)}
        title={confirmAction === "close" ? t.recruiter.vacancyDetail.closeModal.title : t.recruiter.vacancyDetail.archiveModal.title}
        onClose={() => setConfirmAction(null)}
      >
        <p>
          {confirmAction === "close"
            ? `"${vacancy.title}" ${t.recruiter.vacancyDetail.closeModal.desc}`
            : `"${vacancy.title}". ${t.recruiter.vacancyDetail.archiveModal.desc}`}
        </p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setConfirmAction(null)}>
            {t.recruiter.vacancyDetail.closeModal.cancel}
          </Button>
          <Button type="button" variant="danger" loading={isMutating} onClick={runConfirmedAction}>
            {confirmAction === "close" ? t.recruiter.vacancyDetail.closeModal.confirm : t.recruiter.vacancyDetail.archiveModal.confirm}
          </Button>
        </div>
      </Modal>
    </div>
  );
}
