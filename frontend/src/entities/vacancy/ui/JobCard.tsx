"use client";

import Link from "next/link";
import { useState } from "react";

import { useApplyToVacancyMutation, useGetMyApplicationsQuery } from "@/entities/application/api/applicationsApi";
import { useGetCandidateProfileQuery } from "@/entities/candidate-profile/api/candidateProfileApi";
import {
  useGetSavedJobsQuery,
  useSaveJobMutation,
  useUnsaveJobMutation
} from "@/entities/saved-job/api/savedJobsApi";
import {
  formatPublishedDate,
  formatVacancyEnum,
  formatVacancyLocation,
  formatVacancySalary,
  trimText
} from "@/entities/vacancy/model/format";
import type { Vacancy } from "@/entities/vacancy/model/types";
import { useAppSelector } from "@/app/store/hooks";
import { getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
import { classNames } from "@/shared/lib/classNames";
import { Badge } from "@/shared/ui/Badge";
import { Button } from "@/shared/ui/Button";
import { Card } from "@/shared/ui/Card";
import { CompanyLogo } from "@/shared/ui/CompanyLogo";

import styles from "./JobCard.module.scss";

type JobCardProps = {
  vacancy: Vacancy;
  variant?: "compact" | "list";
};

export function JobCard({ vacancy, variant = "list" }: JobCardProps) {
  const location = formatVacancyLocation(vacancy);
  const salary = formatVacancySalary(vacancy);
  const description = trimText(vacancy.description, 130);

  const user = useAppSelector((state) => state.auth.currentUser);
  const isCandidate = user?.role === "candidate";

  const { data: savedData } = useGetSavedJobsQuery(undefined, { skip: !isCandidate });
  const { data: applicationsData } = useGetMyApplicationsQuery({ limit: 100 }, { skip: !isCandidate });
  const { data: profile } = useGetCandidateProfileQuery(undefined, { skip: !isCandidate });
  const [saveJob, saveState] = useSaveJobMutation();
  const [unsaveJob, unsaveState] = useUnsaveJobMutation();
  const [applyToVacancy, applyState] = useApplyToVacancyMutation();
  const [applyError, setApplyError] = useState("");

  const isSaved = savedData?.items.some((sj) => sj.vacancy_id === vacancy.id) ?? false;
  const application = applicationsData?.items.find((item) => item.vacancy_id === vacancy.id);
  const hasApplied = Boolean(application);
  const isSavePending = saveState.isLoading || unsaveState.isLoading;

  async function handleSaveToggle(e: React.MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    if (isSaved) {
      await unsaveJob(vacancy.id);
    } else {
      await saveJob(vacancy.id);
    }
  }

  async function handleApply(e: React.MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    setApplyError("");
    try {
      await applyToVacancy({
        vacancyId: vacancy.id,
        body: profile?.resumeFileId ? { resume_file_id: profile.resumeFileId } : {}
      }).unwrap();
    } catch (requestError) {
      setApplyError(getApiErrorMessage(requestError));
    }
  }

  return (
    <Card className={classNames(styles.card, styles[variant])}>
      <CompanyLogo
        name={vacancy.company.name}
        logoUrl={vacancy.company.logoUrl}
        size="md"
        className={styles.logoBox}
      />

      <div className={styles.main}>
        <div className={styles.heading}>
          <h3>
            <Link href={`/jobs/${vacancy.id}`}>{vacancy.title}</Link>
          </h3>
        </div>

        <p className={styles.meta}>
          {vacancy.company.name} · {location}
        </p>

        {variant === "compact" && description ? <p className={styles.description}>{description}</p> : null}

        <div className={styles.badges}>
          <Badge tone="primary">{formatVacancyEnum(vacancy.employmentType)}</Badge>
          <Badge>{formatVacancyEnum(vacancy.workplaceType)}</Badge>
          <Badge>{formatVacancyEnum(vacancy.seniorityLevel)}</Badge>
        </div>

        <p className={styles.salary}>
          {salary ?? text.common.salaryNotListed}
          {variant === "list" ? ` · Опубліковано ${formatPublishedDate(vacancy.publishedAt)}` : null}
        </p>
      </div>

      <div className={styles.actions}>
        {variant === "list" && isCandidate ? (
          <Button
            type="button"
            variant="secondary"
            loading={isSavePending}
            onClick={handleSaveToggle}
          >
            {isSaved ? text.jobs.vacancy.saved : text.common.save}
          </Button>
        ) : null}
        {isCandidate ? (
          hasApplied && application ? (
            <Link className={styles.applyLink} href={`/candidate/applications/${application.id}`}>
              {text.jobs.vacancy.applied}
            </Link>
          ) : (
            <Button type="button" loading={applyState.isLoading} onClick={handleApply}>
              {text.jobs.vacancy.applyNow}
            </Button>
          )
        ) : user?.role === "recruiter" ? null : (
          <Link className={classNames(styles.actionLink, styles.primaryActionLink)} href={`/auth/sign-in?next=${encodeURIComponent(`/jobs/${vacancy.id}`)}`}>
            {text.jobs.vacancy.applyNow}
          </Link>
        )}
        <Link className={classNames(styles.actionLink, styles.secondaryActionLink)} href={`/jobs/${vacancy.id}`}>
          {variant === "compact" ? text.common.view : text.candidate.savedJobs.viewJob}
        </Link>
      </div>
      {applyError ? <p className={styles.errorText}>{applyError}</p> : null}
    </Card>
  );
}
