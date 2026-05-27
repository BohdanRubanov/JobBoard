"use client";

import Image from "next/image";
import Link from "next/link";

import { useGetMyApplicationsQuery } from "@/entities/application/api/applicationsApi";
import { useGetSavedJobsQuery } from "@/entities/saved-job/api/savedJobsApi";
import { useGetNotificationsQuery } from "@/entities/notification/api/notificationsApi";
import { useGetCandidateProfileQuery } from "@/entities/candidate-profile/api/candidateProfileApi";
import { useListVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import { JobCard } from "@/entities/vacancy/ui";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { useT } from "@/shared/i18n";
import { Button, Card, EmptyState, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./CandidateDashboard.module.scss";

function formatStage(stage: string, t: ReturnType<typeof useT>): string {
  const labels: Record<string, string> = {
    submitted: t.stages.submitted,
    reviewing: t.stages.reviewing,
    interview: t.stages.interview,
    offer: t.stages.offer,
    hired: t.stages.hired,
    rejected: t.stages.rejected
  };
  return labels[stage] ?? stage;
}

function formatDate(isoDate: string): string {
  try {
    return new Date(isoDate).toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric" });
  } catch {
    return isoDate;
  }
}

function computeProfileCompletion(profile: { firstName?: string; lastName?: string; currentTitle?: string; bio?: string; phone?: string } | null | undefined): number {
  if (!profile) return 0;
  const fields = [profile.firstName, profile.lastName, profile.currentTitle, profile.bio, profile.phone];
  const filled = fields.filter(Boolean).length;
  return Math.round((filled / fields.length) * 100);
}

function DashboardContent() {
  const t = useT();
  const { data: applications, isLoading: loadingApps } = useGetMyApplicationsQuery();
  const { data: savedJobs, isLoading: loadingSaved } = useGetSavedJobsQuery();
  const { data: notifications } = useGetNotificationsQuery();
  const { data: profile } = useGetCandidateProfileQuery();
  const { data: recentVacancies, isLoading: loadingVacancies } = useListVacanciesQuery({ limit: 3, sort: "newest" });

  const appCount = applications?.items.length ?? 0;
  const savedCount = savedJobs?.items.length ?? 0;
  const unreadCount = notifications?.unreadCount ?? 0;
  const profileCompletion = computeProfileCompletion(profile);

  const activeApps = applications?.items.filter((a) => a.status === "active") ?? [];
  const interviewApps = applications?.items.filter((a) => a.stage === "interview") ?? [];

  return (
    <div className={styles.stack}>
      <div className={styles.greeting}>
        <div className={styles.greetingCopy}>
          <span>{t.candidate.dashboard.workspaceLabel}</span>
          <h2>{t.candidate.dashboard.welcomeBack}{profile?.firstName ? `, ${profile.firstName}` : ""}</h2>
          <p>{t.candidate.dashboard.desc}</p>
          <div className={styles.greetingActions}>
            <Button href="/jobs">{t.candidate.dashboard.browseJobs}</Button>
            <Button href="/candidate/profile" variant="secondary">{t.candidate.dashboard.improveProfile}</Button>
          </div>
        </div>
        <div className={styles.greetingArt} aria-hidden="true">
          <Image
            src={designAssets.candidateWorkspace}
            alt=""
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            className={styles.greetingImage}
            priority
          />
          <div className={styles.artMetric}>
            <span>{t.candidate.dashboard.profileReady}</span>
            <strong>{profileCompletion}%</strong>
          </div>
        </div>
      </div>

      {loadingApps || loadingSaved ? (
        <Skeleton rows={2} />
      ) : (
        <div className={styles.stats}>
          <Card className={styles.statCard}>
            <span>{t.candidate.stats.applications}</span>
            <strong>{appCount}</strong>
            <Link href="/candidate/applications">{t.candidate.stats.viewAll}</Link>
          </Card>
          <Card className={styles.statCard}>
            <span>{t.candidate.stats.active}</span>
            <strong>{activeApps.length}</strong>
          </Card>
          <Card className={styles.statCard}>
            <span>{t.candidate.stats.interviews}</span>
            <strong>{interviewApps.length}</strong>
          </Card>
          <Card className={styles.statCard}>
            <span>{t.candidate.stats.savedJobs}</span>
            <strong>{savedCount}</strong>
            <Link href="/candidate/saved-jobs">{t.candidate.stats.viewAll}</Link>
          </Card>
          <Card className={styles.statCard}>
            <span>{t.candidate.stats.notifications}</span>
            <strong>{unreadCount} {t.common.unread}</strong>
            <Link href="/candidate/notifications">{t.candidate.stats.view}</Link>
          </Card>
          <Card className={`${styles.statCard} ${styles.profileCard}`}>
            <span>{t.candidate.stats.profile}</span>
            <strong>{profileCompletion}%</strong>
            <div className={styles.progressTrack} aria-hidden="true">
              <span style={{ width: `${profileCompletion}%` }} />
            </div>
            <Link href="/candidate/profile">{t.candidate.stats.edit}</Link>
          </Card>
        </div>
      )}

      <div className={styles.previewGrid}>
        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>{t.candidate.dashboard.recentApps}</h3>
            <Link href="/candidate/applications">{t.candidate.stats.viewAll}</Link>
          </div>
          {loadingApps ? <Skeleton rows={3} /> : activeApps.length > 0 ? (
            <div className={styles.recentList}>
              {activeApps.slice(0, 4).map((app) => (
                <Link key={app.id} href={`/candidate/applications/${app.id}`} className={styles.recentItem}>
                  <div>
                    <strong>{app.vacancy.title}</strong>
                    <span>{app.vacancy.company.name}</span>
                  </div>
                  <div className={styles.recentMeta}>
                    <span className={styles.stage}>{formatStage(app.stage, t)}</span>
                    <span className={styles.date}>{formatDate(app.applied_at)}</span>
                  </div>
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>{t.candidate.dashboard.noActiveApps}</p>
          )}
        </section>

        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>{t.candidate.dashboard.savedJobs}</h3>
            <Link href="/candidate/saved-jobs">{t.candidate.dashboard.viewSaved}</Link>
          </div>
          {loadingSaved ? <Skeleton rows={3} /> : savedJobs?.items.length ? (
            <div className={styles.recentList}>
              {savedJobs.items.slice(0, 4).map((saved) => (
                <Link key={saved.vacancy_id} href={`/jobs/${saved.vacancy.id}`} className={styles.recentItem}>
                  <div>
                    <strong>{saved.vacancy.title}</strong>
                    <span>{saved.vacancy.company.name}</span>
                  </div>
                  <span className={styles.date}>{formatDate(saved.saved_at)}</span>
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>{t.candidate.dashboard.savedRolesHere}</p>
          )}
        </section>

        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>{t.candidate.dashboard.notifications}</h3>
            <Link href="/candidate/notifications">{t.candidate.dashboard.openInbox}</Link>
          </div>
          {notifications?.items.length ? (
            <div className={styles.recentList}>
              {notifications.items.slice(0, 4).map((notification) => (
                <Link key={notification.id} href="/candidate/notifications" className={styles.recentItem}>
                  <div>
                    <strong>{notification.title}</strong>
                    <span>{notification.body}</span>
                  </div>
                  {!notification.is_read ? <span className={styles.stage}>{t.candidate.dashboard.unread}</span> : null}
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>{t.candidate.dashboard.noNotifications}</p>
          )}
        </section>
      </div>

      <section className={styles.recommendedPanel}>
        <h3 className={styles.sectionTitle}>{t.candidate.dashboard.recommendedJobs}</h3>
        {loadingVacancies ? (
          <Skeleton rows={3} />
        ) : recentVacancies && recentVacancies.items.length > 0 ? (
          <div className={styles.jobsList}>
            {recentVacancies.items.map((v) => (
              <JobCard key={v.id} vacancy={v} variant="compact" />
            ))}
          </div>
        ) : (
          <EmptyState title={t.candidate.dashboard.noJobsAvailable} description={t.candidate.dashboard.checkBackLater} />
        )}
        <div className={styles.browseAction}>
          <Button href="/jobs" variant="secondary">{t.candidate.dashboard.browseAllJobs}</Button>
        </div>
      </section>
    </div>
  );
}

export default function CandidateDashboardPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading title={t.candidate.dashboard.title} subtitle={t.candidate.dashboard.subtitle} />
      <DashboardContent />
    </>
  );
}
