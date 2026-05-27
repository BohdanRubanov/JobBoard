"use client";

import Image from "next/image";

import { useListRecruiterVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import { formatVacancyEnum } from "@/entities/vacancy/model/format";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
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
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>Retry</Button>} />;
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
          <span>Hiring command center</span>
          <h2>Manage vacancies, applicants, and hiring momentum.</h2>
          <p>Use one dashboard to understand live roles, pipeline pressure, and where your recruiting workflow needs attention.</p>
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
          <span>Vacancies</span>
          <strong>{vacancies.length}</strong>
        </div>
        <div className={styles.fact}>
          <span>Published</span>
          <strong>{published}</strong>
        </div>
        <div className={styles.fact}>
          <span>Drafts</span>
          <strong>{draft}</strong>
        </div>
        <div className={styles.fact}>
          <span>Applicants</span>
          <strong>{totalApplicants}</strong>
        </div>
        <div className={styles.fact}>
          <span>Closed roles</span>
          <strong>{closed}</strong>
          <small>Roles no longer visible to candidates.</small>
        </div>
      </div>
      <Card className={styles.quickPanel}>
        {vacancies.length === 0 ? (
          <EmptyState
            title="No vacancies yet"
            description="Create your first draft vacancy to start recruiting."
            action={<Button href="/recruiter/vacancies/create">Create vacancy</Button>}
          />
        ) : (
          <>
            <div>
              <h2>Quick actions</h2>
              <p>Review job posts, open applicant lists, or create a new vacancy.</p>
            </div>
            <div className={styles.quickActions}>
              <Button href="/recruiter/vacancies">Manage vacancies</Button>
              <Button href="/recruiter/vacancies/create" variant="secondary">Create vacancy</Button>
            </div>
          </>
        )}
      </Card>
      {topVacancies.length > 0 ? (
        <section className={styles.panel}>
          <h2>Vacancy performance</h2>
          <div className={styles.cards}>
            {topVacancies.map((vacancy) => (
              <article key={vacancy.id} className={styles.performanceCard}>
                <div>
                  <h2>{vacancy.title}</h2>
                  <Badge tone={vacancy.status === "published" ? "success" : vacancy.status === "draft" ? "warning" : "neutral"}>
                    {formatVacancyEnum(vacancy.status ?? "draft")}
                  </Badge>
                </div>
                <strong>{vacancy.applicantCount ?? 0} applicants</strong>
                <div className={styles.rowActions}>
                  <Button href={`/recruiter/vacancies/${vacancy.id}/applicants`} size="sm" variant="secondary">Applicants</Button>
                  <Button href={`/recruiter/vacancies/${vacancy.id}`} size="sm">Preview</Button>
                </div>
              </article>
            ))}
          </div>
        </section>
      ) : null}
    </div>
  );
}
