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
import { text } from "@/shared/text";
import { Badge, Button, CompanyLogo, ErrorState, Modal, Skeleton } from "@/shared/ui";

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
      setSuccess(text.recruiter.vacancyDetail.publishedSuccess);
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
        setSuccess(text.recruiter.vacancyDetail.closedSuccess);
      } else {
        await archiveVacancy(vacancy.id).unwrap();
        setSuccess(text.recruiter.vacancyDetail.archivedSuccess);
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
    return <ErrorState message={error ? getApiErrorMessage(error) : text.recruiter.vacancyDetail.notFound} action={<Button onClick={() => refetch()}>{text.recruiter.vacancyDetail.retry}</Button>} />;
  }

  return (
    <div className={styles.stack}>
      {actionError ? <div className={`${styles.notice} ${styles.error}`}>{actionError}</div> : null}
      {success ? <div className={`${styles.notice} ${styles.success}`}>{success}</div> : null}

      <section className={styles.panel}>
        <div className={styles.detailHeader}>
          <div className={styles.detailTitleCell}>
            <CompanyLogo name={vacancy.company.name} logoUrl={vacancy.company.logoUrl} size="md" />
            <div>
              <h2>{vacancy.title}</h2>
              <p className={styles.subtle}>
                {vacancy.company.name} · {formatVacancyLocation(vacancy)} · {formatVacancyEnum(vacancy.employmentType)}
              </p>
            </div>
          </div>
          <Badge tone={statusTone(vacancy.status)}>{formatVacancyEnum(vacancy.status ?? "draft")}</Badge>
        </div>

        <div className={styles.facts}>
          <div className={styles.fact}>
            <span>{text.recruiter.vacancyDetail.salary}</span>
            <strong>{formatVacancySalary(vacancy) ?? text.recruiter.vacancyDetail.notListed}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.recruiter.vacancyDetail.workplace}</span>
            <strong>{formatVacancyEnum(vacancy.workplaceType)}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.recruiter.vacancyDetail.published}</span>
            <strong>{formatPublishedDate(vacancy.publishedAt)}</strong>
          </div>
          <div className={styles.fact}>
            <span>{text.recruiter.vacancyDetail.updated}</span>
            <strong>{formatPublishedDate(vacancy.updatedAt)}</strong>
          </div>
        </div>
      </section>

      <section className={styles.panel}>
        <h2>{text.recruiter.vacancyDetail.overview}</h2>
        <div className={styles.copyBlock}>{vacancy.description || text.recruiter.vacancyDetail.noDesc}</div>
      </section>

      <section className={styles.panel}>
        <h2>{text.recruiter.vacancyDetail.requirements}</h2>
        <div className={styles.copyBlock}>{vacancy.requirements || text.recruiter.vacancyDetail.noReqs}</div>
      </section>

      <section className={styles.panel}>
        <h2>{text.recruiter.vacancyDetail.benefits}</h2>
        <div className={styles.copyBlock}>{vacancy.benefits || text.recruiter.vacancyDetail.noBenefits}</div>
        <div className={styles.actions}>
          <Button href={`/recruiter/vacancies/${vacancy.id}/edit`} variant="secondary">{text.recruiter.vacancyDetail.edit}</Button>
          <Button href={`/recruiter/vacancies/${vacancy.id}/applicants`} variant="secondary">{text.recruiter.vacancyDetail.viewApplicants}</Button>
          {vacancy.status === "draft" ? (
            <>
              {publishIssues.length > 0 ? (
                <p className={styles.inlineWarning}>
                  {text.recruiter.vacancyDetail.addBeforePublishing} {publishIssues.join(` ${text.recruiter.vacancyDetail.andBeforePublishing} `)} {text.recruiter.vacancyDetail.beforePublishing}
                </p>
              ) : null}
              <Button type="button" loading={isMutating} disabled={publishIssues.length > 0} onClick={() => runPublish(vacancy)}>
                {text.recruiter.vacancyDetail.publishVacancy}
              </Button>
            </>
          ) : null}
          {vacancy.status === "published" ? (
            <Button type="button" variant="secondary" onClick={() => setConfirmAction("close")}>
              {text.recruiter.vacancyDetail.closeVacancy}
            </Button>
          ) : null}
          {vacancy.status !== "archived" ? (
            <Button type="button" variant="danger" onClick={() => setConfirmAction("archive")}>
              {text.recruiter.vacancyDetail.archiveVacancy}
            </Button>
          ) : null}
        </div>
      </section>

      <Modal
        open={Boolean(confirmAction)}
        title={confirmAction === "close" ? text.recruiter.vacancyDetail.closeModal.title : text.recruiter.vacancyDetail.archiveModal.title}
        onClose={() => setConfirmAction(null)}
      >
        <p>
          {confirmAction === "close"
            ? `"${vacancy.title}" ${text.recruiter.vacancyDetail.closeModal.desc}`
            : `"${vacancy.title}". ${text.recruiter.vacancyDetail.archiveModal.desc}`}
        </p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => setConfirmAction(null)}>
            {text.recruiter.vacancyDetail.closeModal.cancel}
          </Button>
          <Button type="button" variant="danger" loading={isMutating} onClick={runConfirmedAction}>
            {confirmAction === "close" ? text.recruiter.vacancyDetail.closeModal.confirm : text.recruiter.vacancyDetail.archiveModal.confirm}
          </Button>
        </div>
      </Modal>
    </div>
  );
}
