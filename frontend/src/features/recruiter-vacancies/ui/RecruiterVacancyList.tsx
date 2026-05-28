"use client";

import { useState } from "react";

import {
  useArchiveVacancyMutation,
  useCloseVacancyMutation,
  useListRecruiterVacanciesQuery,
  usePublishVacancyMutation
} from "@/entities/vacancy/api/vacanciesApi";
import { formatPublishedDate, formatVacancyEnum, formatVacancyLocation, formatVacancySalary } from "@/entities/vacancy/model/format";
import type { Vacancy } from "@/entities/vacancy/model/types";
import { getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Badge, Button, CompanyLogo, EmptyState, ErrorState, Modal, Skeleton } from "@/shared/ui";

import styles from "./VacancyManagement.module.scss";

function statusTone(status?: string): "neutral" | "success" | "warning" | "danger" {
  if (status === "published") return "success";
  if (status === "draft") return "warning";
  if (status === "closed") return "neutral";
  if (status === "archived") return "danger";
  return "neutral";
}

export function RecruiterVacancyList() {
  const { data, isLoading, error, refetch } = useListRecruiterVacanciesQuery({ limit: 100, sort: "updated_desc" });
  const [publishVacancy, publishState] = usePublishVacancyMutation();
  const [closeVacancy, closeState] = useCloseVacancyMutation();
  const [archiveVacancy, archiveState] = useArchiveVacancyMutation();
  const [selected, setSelected] = useState<Vacancy | null>(null);
  const [action, setAction] = useState<"close" | "archive" | null>(null);
  const [actionError, setActionError] = useState("");
  const isMutating = publishState.isLoading || closeState.isLoading || archiveState.isLoading;

  async function handlePublish(vacancy: Vacancy) {
    setActionError("");
    try {
      await publishVacancy(vacancy.id).unwrap();
    } catch (requestError) {
      setActionError(getApiErrorMessage(requestError));
    }
  }

  async function confirmAction() {
    if (!selected || !action) {
      return;
    }

    setActionError("");
    try {
      if (action === "close") {
        await closeVacancy(selected.id).unwrap();
      } else {
        await archiveVacancy(selected.id).unwrap();
      }
      setSelected(null);
      setAction(null);
    } catch (requestError) {
      setActionError(getApiErrorMessage(requestError));
    }
  }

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
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  if (!data || data.items.length === 0) {
    return (
      <EmptyState
        title={text.recruiter.noVacancies.title}
        description={text.recruiter.noVacancies.desc}
        action={<Button href="/recruiter/vacancies/create">{text.recruiter.noVacancies.createVacancy}</Button>}
      />
    );
  }

  return (
    <div className={styles.stack}>
      {actionError ? <div className={`${styles.notice} ${styles.error}`}>{actionError}</div> : null}
      <div className={styles.cards}>
        {data.items.map((vacancy) => (
          <article className={styles.vacancyCard} key={vacancy.id}>
            <div className={styles.vacancyTitleCell}>
              <CompanyLogo name={vacancy.company.name} logoUrl={vacancy.company.logoUrl} size="sm" />
              <div>
                <h2>{vacancy.title}</h2>
                <p>{vacancy.company.name} · {vacancy.department || formatVacancyLocation(vacancy)}</p>
              </div>
            </div>
            <Badge tone={statusTone(vacancy.status)}>{formatVacancyEnum(vacancy.status ?? "draft")}</Badge>
            <div className={styles.meta}>{formatVacancyEnum(vacancy.employmentType)}</div>
            <div className={styles.meta}>
              <span>{formatVacancyEnum(vacancy.workplaceType)}</span>
              <p>{formatVacancySalary(vacancy) ?? text.recruiter.vacancies.salaryNotListed}</p>
              <p>{text.recruiter.vacancies.updatedOn} {formatPublishedDate(vacancy.updatedAt)}</p>
            </div>
            <div className={styles.rowActions}>
              <Button href={`/recruiter/vacancies/${vacancy.id}/edit`} variant="secondary" size="sm">{text.recruiter.vacancies.edit}</Button>
              <Button href={`/recruiter/vacancies/${vacancy.id}`} size="sm">{text.recruiter.vacancies.view}</Button>
              <Button href={`/recruiter/vacancies/${vacancy.id}/applicants`} variant="secondary" size="sm">
                {text.recruiter.vacancies.applicants}{(vacancy.applicantCount ?? 0) > 0 ? ` (${vacancy.applicantCount})` : ""}
              </Button>
              {vacancy.status === "draft" ? (
                <Button type="button" variant="secondary" size="sm" loading={isMutating} onClick={() => handlePublish(vacancy)}>
                  {text.recruiter.vacancies.publish}
                </Button>
              ) : null}
              {vacancy.status === "published" ? (
                <Button type="button" variant="secondary" size="sm" onClick={() => { setSelected(vacancy); setAction("close"); }}>
                  {text.recruiter.vacancies.close}
                </Button>
              ) : null}
              {vacancy.status !== "archived" ? (
                <Button type="button" variant="danger" size="sm" onClick={() => { setSelected(vacancy); setAction("archive"); }}>
                  {text.recruiter.vacancies.archive}
                </Button>
              ) : null}
            </div>
          </article>
        ))}
      </div>

      <Modal
        open={Boolean(selected && action)}
        title={action === "close" ? text.recruiter.vacancies.closeVacancyTitle : text.recruiter.vacancies.archiveVacancyTitle}
        onClose={() => { setSelected(null); setAction(null); }}
      >
        <p>
          {action === "close"
            ? `"${selected?.title}" ${text.recruiter.vacancies.closeVacancyDesc}`
            : `"${selected?.title}". ${text.recruiter.vacancies.archiveVacancyDesc}`}
        </p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={() => { setSelected(null); setAction(null); }}>
            {text.recruiter.vacancies.cancel}
          </Button>
          <Button type="button" variant="danger" loading={isMutating} onClick={confirmAction}>
            {action === "close" ? text.recruiter.vacancies.closeVacancyBtn : text.recruiter.vacancies.archiveVacancyBtn}
          </Button>
        </div>
      </Modal>
    </div>
  );
}
