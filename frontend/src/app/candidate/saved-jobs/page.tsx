"use client";

import Link from "next/link";
import { useState } from "react";

import { useApplyToVacancyMutation } from "@/entities/application/api/applicationsApi";
import { useGetCandidateProfileQuery } from "@/entities/candidate-profile/api/candidateProfileApi";
import { useGetSavedJobsQuery, useUnsaveJobMutation } from "@/entities/saved-job/api/savedJobsApi";
import { formatVacancyEnum, formatVacancyLocation, formatVacancySalary } from "@/entities/vacancy/model/format";
import { getApiErrorMessage } from "@/shared/api/error";
import { designAssets } from "@/shared/config/designAssets";
import { text } from "@/shared/text";
import { Badge, Button, EmptyState, ErrorState, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./SavedJobsPage.module.scss";

const PAGE_LIMIT = 20;

function SavedJobsList() {
  const [offset, setOffset] = useState(0);
  const { data, isLoading, error, refetch } = useGetSavedJobsQuery({ limit: PAGE_LIMIT, offset });
  const { data: profile } = useGetCandidateProfileQuery();
  const [unsaveJob, unsaveState] = useUnsaveJobMutation();
  const [applyToVacancy, applyState] = useApplyToVacancyMutation();
  const [applyError, setApplyError] = useState("");
  const [appliedIds, setAppliedIds] = useState<Set<string>>(new Set());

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
        title={text.candidate.savedJobs.noSavedJobs}
        description={text.candidate.savedJobs.noSavedJobsDesc}
        imageSrc={designAssets.savedJobs}
        imageAlt="Saved jobs workspace illustration"
        action={<Button href="/jobs">{text.candidate.savedJobs.browseJobs}</Button>}
      />
    );
  }

  return (
    <div className={styles.list}>
      {applyError ? <div className={styles.errorNotice}>{applyError}</div> : null}
      {data.items.map((sj) => {
        const v = sj.vacancy;
        const location = formatVacancyLocation({ city: v.city, country: v.country, workplaceType: v.workplace_type as never });
        const salary = formatVacancySalary({ salaryMin: v.salary_min, salaryMax: v.salary_max, salaryCurrency: v.salary_currency });
        const hasApplied = appliedIds.has(v.id);

        async function handleApply() {
          setApplyError("");
          try {
            await applyToVacancy({
              vacancyId: v.id,
              body: profile?.resumeFileId ? { resume_file_id: profile.resumeFileId } : {}
            }).unwrap();
            setAppliedIds((prev) => new Set([...prev, v.id]));
          } catch (requestError) {
            setApplyError(getApiErrorMessage(requestError));
          }
        }

        return (
          <article className={styles.card} key={sj.vacancy_id}>
            <div className={styles.logoBox} aria-hidden="true">
              {v.company.name.slice(0, 1).toUpperCase()}
            </div>
            <div className={styles.main}>
              <h2>
                <Link href={`/jobs/${v.id}`}>{v.title}</Link>
              </h2>
              <p className={styles.meta}>{v.company.name} · {location}</p>
              <div className={styles.badges}>
                <Badge tone="primary">{formatVacancyEnum(v.employment_type as never)}</Badge>
                <Badge>{formatVacancyEnum(v.workplace_type as never)}</Badge>
                <Badge>{formatVacancyEnum(v.seniority_level as never)}</Badge>
              </div>
              <p className={styles.salary}>{salary ?? text.common.salaryNotListed}</p>
            </div>
            <div className={styles.actions}>
              {hasApplied ? (
                <Button href="/candidate/applications" size="sm" variant="secondary">{text.candidate.savedJobs.applied}</Button>
              ) : (
                <Button type="button" size="sm" loading={applyState.isLoading} onClick={handleApply}>
                  {text.candidate.savedJobs.applyNow}
                </Button>
              )}
              <Button href={`/jobs/${v.id}`} size="sm">{text.candidate.savedJobs.viewJob}</Button>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                loading={unsaveState.isLoading}
                onClick={() => unsaveJob(sj.vacancy_id)}
              >
                {text.candidate.savedJobs.unsave}
              </Button>
            </div>
          </article>
        );
      })}

      {(data.meta.nextOffset !== undefined || offset > 0) ? (
        <div className={styles.pagination}>
          <Button type="button" variant="secondary" disabled={offset <= 0} onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}>
            {text.candidate.savedJobs.previous}
          </Button>
          <span>{text.candidate.savedJobs.page} {Math.floor(offset / PAGE_LIMIT) + 1}</span>
          <Button type="button" variant="secondary" disabled={data.meta.nextOffset === undefined} onClick={() => setOffset(data.meta.nextOffset ?? offset)}>
            {text.candidate.savedJobs.next}
          </Button>
        </div>
      ) : null}
    </div>
  );
}

export default function CandidateSavedJobsPage() {
  return (
    <>
      <DashboardPageHeading title={text.candidate.savedJobs.title} subtitle={text.candidate.savedJobs.subtitle} />
      <SavedJobsList />
    </>
  );
}
