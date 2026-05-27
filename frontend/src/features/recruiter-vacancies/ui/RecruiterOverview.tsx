"use client";

import Image from "next/image";

import { useListRecruiterVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import { formatVacancyEnum } from "@/entities/vacancy/model/format";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { text } from "@/shared/text";
import { Badge, Button, Card, EmptyState, ErrorState, Skeleton } from "@/shared/ui";
import { getApiErrorMessage } from "@/shared/api/error";

import styles from "./VacancyManagement.module.scss";

export function RecruiterOverview() {
  const { data, isLoading, error, refetch } = useListRecruiterVacanciesQuery({ limit: 100, sort: "updated_desc" });

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1.5rem" }}>
        <Skeleton rows={1} />
        <Skeleton rows={3} />
        <Skeleton rows={5} />
      </div>
    );
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  const vacancies = data?.items ?? [];
  const published = vacancies.filter((vacancy) => vacancy.status === "published").length;
  const draft = vacancies.filter((vacancy) => vacancy.status === "draft").length;
  const closed = vacancies.filter((vacancy) => vacancy.status === "closed").length;
  const totalApplicants = vacancies.reduce((sum, vacancy) => sum + (vacancy.applicantCount ?? 0), 0);
  const topVacancies = [...vacancies].sort((a, b) => (b.applicantCount ?? 0) - (a.applicantCount ?? 0)).slice(0, 5);

  return (
    <div className={styles.stack}>
      <section className={styles.recruiterHero}>
        <div>
          <span>{text.recruiter.dashboard.heroLabel}</span>
          <h2>{text.recruiter.dashboard.heroTitle}</h2>
          <p>{text.recruiter.dashboard.heroDesc}</p>
        </div>
        <Image
          src={designAssets.recruiterDashboard}
          alt="Recruiter analytics and candidate pipeline illustration"
          width={wideIllustrationSize.width}
          height={wideIllustrationSize.height}
        />
      </section>
      <div className={styles.facts}>
        <div className={styles.fact}>
          <span>{text.recruiter.stats.vacancies}</span>
          <strong>{vacancies.length}</strong>
        </div>
        <div className={styles.fact}>
          <span>{text.recruiter.stats.published}</span>
          <strong>{published}</strong>
        </div>
        <div className={styles.fact}>
          <span>{text.recruiter.stats.drafts}</span>
          <strong>{draft}</strong>
        </div>
        <div className={styles.fact}>
          <span>{text.recruiter.stats.applicants}</span>
          <strong>{totalApplicants}</strong>
        </div>
        <div className={styles.fact}>
          <span>{text.recruiter.stats.closedRoles}</span>
          <strong>{closed}</strong>
          <small>{text.recruiter.stats.closedRolesNote}</small>
        </div>
      </div>
      <Card className={styles.quickPanel}>
        {vacancies.length === 0 ? (
          <EmptyState
            title={text.recruiter.noVacancies.title}
            description={text.recruiter.noVacancies.desc}
            action={<Button href="/recruiter/vacancies/create">{text.recruiter.noVacancies.createVacancy}</Button>}
          />
        ) : (
          <>
            <div>
              <h2>{text.recruiter.quickActions.title}</h2>
              <p>{text.recruiter.quickActions.desc}</p>
            </div>
            <div className={styles.quickActions}>
              <Button href="/recruiter/vacancies">{text.recruiter.quickActions.manageVacancies}</Button>
              <Button href="/recruiter/vacancies/create" variant="secondary">{text.recruiter.quickActions.createVacancy}</Button>
            </div>
          </>
        )}
      </Card>
      {topVacancies.length > 0 ? (
        <section className={styles.panel}>
          <h2>{text.recruiter.vacancyPerformance.title}</h2>
          <div className={styles.cards}>
            {topVacancies.map((vacancy) => (
              <article key={vacancy.id} className={styles.performanceCard}>
                <div>
                  <h2>{vacancy.title}</h2>
                  <Badge tone={vacancy.status === "published" ? "success" : vacancy.status === "draft" ? "warning" : "neutral"}>
                    {formatVacancyEnum(vacancy.status ?? "draft")}
                  </Badge>
                </div>
                <strong>{vacancy.applicantCount ?? 0} {text.recruiter.vacancyPerformance.applicantsLabel}</strong>
                <div className={styles.rowActions}>
                  <Button href={`/recruiter/vacancies/${vacancy.id}/applicants`} size="sm" variant="secondary">{text.recruiter.vacancyPerformance.viewApplicants}</Button>
                  <Button href={`/recruiter/vacancies/${vacancy.id}`} size="sm">{text.recruiter.vacancyPerformance.preview}</Button>
                </div>
              </article>
            ))}
          </div>
        </section>
      ) : null}
    </div>
  );
}
