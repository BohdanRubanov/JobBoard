"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";

import { useAppSelector } from "@/app/store/hooks";
import {
  useApplyToVacancyMutation,
  useGetMyApplicationsQuery
} from "@/entities/application/api/applicationsApi";
import { useGetSavedJobsQuery, useSaveJobMutation, useUnsaveJobMutation } from "@/entities/saved-job/api/savedJobsApi";
import { useGetVacancyQuery, useListVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import {
  formatPublishedDate,
  formatVacancyEnum,
  formatVacancyLocation,
  formatVacancySalary
} from "@/entities/vacancy/model/format";
import { getApiErrorMessage, getApiErrorStatus } from "@/shared/api/error";
import { Badge, Button, Card, EmptyState, ErrorState, Skeleton } from "@/shared/ui";

import styles from "./VacancyDetailPage.module.scss";

function splitText(value: string | undefined, fallback: string): string[] {
  if (!value) {
    return [fallback];
  }

  return value
    .split(/\n+/)
    .map((item) => item.trim())
    .filter(Boolean);
}

export function VacancyDetailPage() {
  const params = useParams<{ id: string }>();
  const vacancyID = params?.id ?? "";
  const { data: vacancy, isLoading, error, refetch } = useGetVacancyQuery(vacancyID, {
    skip: !vacancyID
  });

  const user = useAppSelector((state) => state.auth.currentUser);
  const isCandidate = user?.role === "candidate";
  const isAuthenticated = !!user;

  const { data: myApplications } = useGetMyApplicationsQuery(undefined, { skip: !isCandidate });
  const { data: savedData } = useGetSavedJobsQuery(undefined, { skip: !isCandidate });
  const [applyToVacancy, applyState] = useApplyToVacancyMutation();
  const [saveJob, saveJobState] = useSaveJobMutation();
  const [unsaveJob, unsaveJobState] = useUnsaveJobMutation();

  const [applySuccess, setApplySuccess] = useState(false);
  const [applyError, setApplyError] = useState("");
  const [coverLetter, setCoverLetter] = useState("");
  const [showApplyForm, setShowApplyForm] = useState(false);

  const hasApplied = myApplications?.items.some((app) => app.vacancy_id === vacancyID) ?? false;
  const isSaved = savedData?.items.some((sj) => sj.vacancy_id === vacancyID) ?? false;
  const isSavePending = saveJobState.isLoading || unsaveJobState.isLoading;

  const { data: similarVacancies } = useListVacanciesQuery(
    vacancy?.company?.id
      ? { company_id: vacancy.company.id, limit: 3 }
      : undefined,
    { skip: !vacancy?.company?.id }
  );

  const similarJobs = similarVacancies?.items.filter((v) => v.id !== vacancyID).slice(0, 2) ?? [];

  async function handleApply() {
    if (!vacancyID) return;
    setApplyError("");
    try {
      await applyToVacancy({ vacancyId: vacancyID, body: { cover_letter: coverLetter } }).unwrap();
      setApplySuccess(true);
      setShowApplyForm(false);
    } catch (err) {
      setApplyError(getApiErrorMessage(err));
    }
  }

  async function handleSaveToggle() {
    if (isSaved) {
      await unsaveJob(vacancyID);
    } else {
      await saveJob(vacancyID);
    }
  }

  if (isLoading) {
    return (
      <div className={`container ${styles.page}`}>
        <div className={styles.loadingGrid}>
          <Skeleton rows={8} />
          <Skeleton rows={6} />
        </div>
      </div>
    );
  }

  if (getApiErrorStatus(error) === 404) {
    return (
      <div className={`container ${styles.page}`}>
        <EmptyState
          title="Vacancy not found"
          description="This job may have been unpublished or the link may be incorrect."
          action={
            <Link className={styles.linkButton} href="/jobs">
              Back to jobs
            </Link>
          }
        />
      </div>
    );
  }

  if (error || !vacancy) {
    return (
      <div className={`container ${styles.page}`}>
        <ErrorState
          title="Vacancy unavailable"
          message={error ? getApiErrorMessage(error) : "The vacancy could not be found."}
          action={
            <Button type="button" variant="secondary" onClick={() => refetch()}>
              Retry
            </Button>
          }
        />
      </div>
    );
  }

  const location = formatVacancyLocation(vacancy);
  const salary = formatVacancySalary(vacancy) ?? "Salary not listed";
  const responsibilities = splitText(vacancy.description, "Role responsibilities are not listed yet.");
  const requirements = splitText(vacancy.requirements, "Requirements are not listed yet.");
  const benefits = splitText(vacancy.benefits, "Benefits are not listed yet.");

  return (
    <div className={`container ${styles.page}`}>
      <section className={styles.grid}>
        <div className={styles.leftColumn}>
          <Card className={styles.summaryCard}>
            <h1>{vacancy.title}</h1>
            <p>
              {vacancy.company.name} · {location} · Posted {formatPublishedDate(vacancy.publishedAt)}
            </p>
            <div className={styles.factGrid}>
              <div>
                <span>Salary</span>
                <strong>{salary}</strong>
              </div>
              <div>
                <span>Type</span>
                <strong>{formatVacancyEnum(vacancy.employmentType)}</strong>
              </div>
              <div>
                <span>Level</span>
                <strong>{formatVacancyEnum(vacancy.seniorityLevel)}</strong>
              </div>
              <div>
                <span>Workplace</span>
                <strong>{formatVacancyEnum(vacancy.workplaceType)}</strong>
              </div>
            </div>

            {applySuccess ? (
              <div className={styles.successNotice}>
                Application submitted successfully. The employer has received your resume.
              </div>
            ) : null}

            {applyError ? (
              <div className={styles.errorNotice}>{applyError}</div>
            ) : null}

            {isCandidate && !applySuccess && !hasApplied ? (
              showApplyForm ? (
                <div className={styles.applyForm}>
                  <label htmlFor="cover_letter">Cover letter (optional)</label>
                  <textarea
                    id="cover_letter"
                    className={styles.coverLetterInput}
                    placeholder="Tell the employer why you are a good fit..."
                    value={coverLetter}
                    onChange={(e) => setCoverLetter(e.target.value)}
                    rows={4}
                    maxLength={5000}
                  />
                  <div className={styles.applyActions}>
                    <Button
                      type="button"
                      loading={applyState.isLoading}
                      onClick={handleApply}
                    >
                      Submit application
                    </Button>
                    <Button
                      type="button"
                      variant="secondary"
                      onClick={() => { setShowApplyForm(false); setApplyError(""); }}
                    >
                      Cancel
                    </Button>
                  </div>
                </div>
              ) : (
                <div className={styles.applyActions}>
                  <Button type="button" onClick={() => setShowApplyForm(true)}>
                    Apply now
                  </Button>
                  {isCandidate ? (
                    <Button
                      type="button"
                      variant="secondary"
                      loading={isSavePending}
                      onClick={handleSaveToggle}
                    >
                      {isSaved ? "Saved" : "Save job"}
                    </Button>
                  ) : null}
                </div>
              )
            ) : null}

            {isCandidate && (applySuccess || hasApplied) ? (
              <div className={styles.applyActions}>
                <span className={styles.appliedBadge}>Applied</span>
                {isCandidate ? (
                  <Button
                    type="button"
                    variant="secondary"
                    loading={isSavePending}
                    onClick={handleSaveToggle}
                  >
                    {isSaved ? "Saved" : "Save job"}
                  </Button>
                ) : null}
              </div>
            ) : null}

            {!isAuthenticated ? (
              <div className={styles.applyActions}>
                <Link className={styles.linkButton} href="/auth/sign-in">
                  Sign in to apply
                </Link>
              </div>
            ) : null}
          </Card>

          <Card className={styles.contentCard}>
            <h2>Overview</h2>
            <p>{vacancy.description || `${vacancy.company.name} is hiring for this role.`}</p>

            <h2>Responsibilities</h2>
            {responsibilities.map((item) => (
              <div className={styles.infoPill} key={`responsibility-${item}`}>
                {item}
              </div>
            ))}

            <h2>Requirements</h2>
            {requirements.map((item) => (
              <div className={styles.infoPill} key={`requirement-${item}`}>
                {item}
              </div>
            ))}

            <h2>Benefits</h2>
            <div className={styles.inlineBadges}>
              {benefits.map((item) => (
                <Badge key={`benefit-${item}`}>{item}</Badge>
              ))}
            </div>

            <h2>Skills</h2>
            <div className={styles.inlineBadges}>
              <Badge tone="primary">{formatVacancyEnum(vacancy.seniorityLevel)}</Badge>
              <Badge>{formatVacancyEnum(vacancy.employmentType)}</Badge>
              <Badge>{vacancy.department || "Role-specific"}</Badge>
            </div>
          </Card>
        </div>

        <aside className={styles.sidebar}>
          <Card className={styles.sideCard}>
            <h2>Company info</h2>
            <div className={styles.companyBox}>
              <strong>{vacancy.company.name}</strong>
              <span>{[vacancy.company.city, vacancy.company.country].filter(Boolean).join(", ") || "Location not listed"}</span>
            </div>
          </Card>

          {similarJobs.length > 0 ? (
            <Card className={styles.sideCard}>
              <h2>Similar jobs</h2>
              {similarJobs.map((sj) => (
                <div className={styles.similarCard} key={sj.id}>
                  <strong>{sj.title}</strong>
                  <span>{sj.company.name}</span>
                  <Link className={styles.linkButton} href={`/jobs/${sj.id}`}>
                    View
                  </Link>
                </div>
              ))}
            </Card>
          ) : null}
        </aside>
      </section>
    </div>
  );
}
