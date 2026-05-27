"use client";

import Image from "next/image";
import Link from "next/link";
import { useState } from "react";

import {
  useGetCandidateEducationQuery,
  useGetCandidateExperienceQuery,
  useGetCandidateProfileQuery,
  useGetCandidateSkillsQuery
} from "@/entities/candidate-profile/api/candidateProfileApi";
import { useGetMyApplicationsQuery } from "@/entities/application/api/applicationsApi";
import { useGetSavedJobsQuery } from "@/entities/saved-job/api/savedJobsApi";
import { getApiErrorMessage } from "@/shared/api/error";
import { getApiBaseUrl } from "@/shared/config/env";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { useProtectedFileUrl } from "@/shared/lib/useProtectedFileUrl";
import { useT } from "@/shared/i18n";
import { Button, ErrorState, Skeleton } from "@/shared/ui";

import styles from "./CandidateProfileView.module.scss";

function initials(firstName: string, lastName: string): string {
  return `${firstName[0] ?? "C"}${lastName[0] ?? ""}`.toUpperCase();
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

export function CandidateProfileView() {
  const t = useT();
  const { data: profile, isLoading, error, refetch } = useGetCandidateProfileQuery();
  const { data: skills = [] } = useGetCandidateSkillsQuery();
  const { data: experience = [] } = useGetCandidateExperienceQuery();
  const { data: education = [] } = useGetCandidateEducationQuery();
  const { data: applications } = useGetMyApplicationsQuery({ limit: 100 });
  const { data: savedJobs } = useGetSavedJobsQuery({ limit: 100 });
  const [downloadError, setDownloadError] = useState("");
  const protectedAvatarUrl = useProtectedFileUrl(profile?.avatarFileId);

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1.5rem" }}>
        <Skeleton rows={2} />
        <Skeleton rows={4} />
        <Skeleton rows={6} />
      </div>
    );
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{t.candidate.profile.retry}</Button>} />;
  }

  if (!profile) {
    return <ErrorState message={t.candidate.profile.profileNotFound} action={<Button onClick={() => refetch()}>{t.candidate.profile.retry}</Button>} />;
  }

  const location = [profile.city, profile.country].filter(Boolean).join(", ");
  const avatarUrl = profile.avatarUrl || protectedAvatarUrl;

  return (
    <div className={styles.stack}>
      <section className={styles.hero}>
        <div
          className={`${styles.avatar} ${avatarUrl ? styles.avatarImage : ""}`}
          style={avatarUrl ? { backgroundImage: `url(${avatarUrl})` } : undefined}
        >
          {avatarUrl ? null : initials(profile.firstName, profile.lastName)}
        </div>
        <div>
          <h2>{profile.firstName} {profile.lastName}</h2>
          <p>{profile.currentTitle || profile.headline || t.candidate.profile.professionalTitleNotAdded}</p>
          {location ? <p>{location}</p> : <p className={styles.muted}>{t.candidate.profile.locationNotAdded}</p>}
          {profile.phone ? <p>{profile.phone}</p> : null}
          {profile.portfolioUrl ? <p>{profile.portfolioUrl}</p> : null}
        </div>
        <Link className={styles.link} href="/candidate/profile/edit">
          {t.candidate.profile.editProfile}
        </Link>
        <div className={styles.heroArt} aria-hidden="true">
          <Image src={designAssets.profileOnboarding} alt="" width={wideIllustrationSize.width} height={wideIllustrationSize.height} />
        </div>
      </section>

      <div className={styles.stats}>
        <div className={styles.stat}><strong>{applications?.items.length ?? 0}</strong><span>{t.candidate.profile.apps}</span></div>
        <div className={styles.stat}><strong>{savedJobs?.items.length ?? 0}</strong><span>{t.candidate.profile.savedJobs}</span></div>
        <div className={styles.stat}><strong>{profile.resumeFile ? t.common.yes : t.common.no}</strong><span>{t.candidate.profile.resumeUploaded}</span></div>
      </div>

      <div className={styles.grid}>
        <section className={styles.card}>
          <h2>{t.candidate.profile.about}</h2>
          {profile.bio ? <p>{profile.bio}</p> : <p className={styles.empty}>{t.candidate.profile.noBio}</p>}
        </section>
        <section className={styles.card}>
          <h2>{t.candidate.profile.resume}</h2>
          {profile.resumeFile ? (
            <div className={styles.resume}>
              <strong>{profile.resumeFile.originalName}</strong>
              <button
                className={styles.button}
                type="button"
                onClick={() => {
                  setDownloadError("");
                  downloadResume(profile.resumeFile!.id, profile.resumeFile!.originalName).catch((requestError: unknown) => {
                    setDownloadError(requestError instanceof Error ? requestError.message : t.candidate.profile.resumeDownloadFailed);
                  });
                }}
              >
                {t.candidate.profile.download}
              </button>
            </div>
          ) : (
            <p className={styles.empty}>{t.candidate.profile.noResume}</p>
          )}
          {downloadError ? <p className={styles.empty}>{downloadError}</p> : null}
        </section>
      </div>

      <section className={styles.card}>
        <h2>{t.candidate.profile.skills}</h2>
        {skills.length > 0 ? (
          <div className={styles.pills}>
            {skills.map((skill) => <span key={skill.id} className={styles.pill}>{skill.name}</span>)}
          </div>
        ) : (
          <p className={styles.empty}>{t.candidate.profile.noSkills}</p>
        )}
      </section>

      <div className={styles.grid}>
        <section className={styles.card}>
          <h2>{t.candidate.profile.experience}</h2>
          {experience.length > 0 ? (
            <div className={styles.list}>
              {experience.map((item) => (
                <article key={item.id}>
                  <h3>{item.title}</h3>
                  <p>{item.company}</p>
                  <p>{[item.startDate, item.endDate].filter(Boolean).join(" - ") || t.candidate.profile.datesNotSpecified}</p>
                  {item.description ? <p>{item.description}</p> : null}
                </article>
              ))}
            </div>
          ) : (
            <p className={styles.empty}>{t.candidate.profile.noExperience}</p>
          )}
        </section>
        <section className={styles.card}>
          <h2>{t.candidate.profile.education}</h2>
          {education.length > 0 ? (
            <div className={styles.list}>
              {education.map((item) => (
                <article key={item.id}>
                  <h3>{item.degree}</h3>
                  <p>{item.institution}</p>
                  <p>{[item.startYear, item.endYear].filter(Boolean).join(" - ") || t.candidate.profile.yearsNotSpecified}</p>
                  {item.fieldOfStudy ? <p>{item.fieldOfStudy}</p> : null}
                </article>
              ))}
            </div>
          ) : (
            <p className={styles.empty}>{t.candidate.profile.noEducation}</p>
          )}
        </section>
      </div>
    </div>
  );
}
