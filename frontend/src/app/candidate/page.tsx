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
import { text } from "@/shared/text";
import { Button, Card, CompanyLogo, EmptyState, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./CandidateDashboard.module.scss";

function formatStage(stage: string): string {
  const labels: Record<string, string> = {
    submitted: text.stages.submitted,
    reviewing: text.stages.reviewing,
    interview: text.stages.interview,
    offer: text.stages.offer,
    hired: text.stages.hired,
    rejected: text.stages.rejected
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
  const { data: applications, isLoading: loadingApps } = useGetMyApplicationsQuery();
  const { data: savedJobs, isLoading: loadingSaved } = useGetSavedJobsQuery();
  const { data: notifications } = useGetNotificationsQuery(undefined, { pollingInterval: 30000 });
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
          <span>{text.candidate.dashboard.workspaceLabel}</span>
          <h2>{text.candidate.dashboard.welcomeBack}{profile?.firstName ? `, ${profile.firstName}` : ""}</h2>
          <p>{text.candidate.dashboard.desc}</p>
          <div className={styles.greetingActions}>
            <Button href="/jobs">{text.candidate.dashboard.browseJobs}</Button>
            <Button href="/candidate/profile" variant="secondary">{text.candidate.dashboard.improveProfile}</Button>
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
            <span>{text.candidate.dashboard.profileReady}</span>
            <strong>{profileCompletion}%</strong>
          </div>
        </div>
      </div>

      {loadingApps || loadingSaved ? (
        <Skeleton rows={2} />
      ) : (
        <div className={styles.stats}>
          <Card className={styles.statCard}>
            <span>{text.candidate.stats.applications}</span>
            <strong>{appCount}</strong>
            <Link href="/candidate/applications">{text.candidate.stats.viewAll}</Link>
          </Card>
          <Card className={styles.statCard}>
            <span>{text.candidate.stats.active}</span>
            <strong>{activeApps.length}</strong>
          </Card>
          <Card className={styles.statCard}>
            <span>{text.candidate.stats.interviews}</span>
            <strong>{interviewApps.length}</strong>
          </Card>
          <Card className={styles.statCard}>
            <span>{text.candidate.stats.savedJobs}</span>
            <strong>{savedCount}</strong>
            <Link href="/candidate/saved-jobs">{text.candidate.stats.viewAll}</Link>
          </Card>
          <Card className={styles.statCard}>
            <span>{text.candidate.stats.notifications}</span>
            <strong>{unreadCount} {text.common.unread}</strong>
            <Link href="/candidate/notifications">{text.candidate.stats.view}</Link>
          </Card>
          <Card className={`${styles.statCard} ${styles.profileCard}`}>
            <span>{text.candidate.stats.profile}</span>
            <strong>{profileCompletion}%</strong>
            <div className={styles.progressTrack} aria-hidden="true">
              <span style={{ width: `${profileCompletion}%` }} />
            </div>
            <Link href="/candidate/profile">{text.candidate.stats.edit}</Link>
          </Card>
        </div>
      )}

      <div className={styles.previewGrid}>
        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>{text.candidate.dashboard.recentApps}</h3>
            <Link href="/candidate/applications">{text.candidate.stats.viewAll}</Link>
          </div>
          {loadingApps ? <Skeleton rows={3} /> : activeApps.length > 0 ? (
            <div className={styles.recentList}>
              {activeApps.slice(0, 4).map((app) => (
                <Link key={app.id} href={`/candidate/applications/${app.id}`} className={styles.recentItem}>
                  <CompanyLogo name={app.vacancy.company.name} logoUrl={app.vacancy.company.logo_url} size="sm" className={styles.recentLogo} />
                  <div className={styles.recentCopy}>
                    <strong>{app.vacancy.title}</strong>
                    <span>{app.vacancy.company.name}</span>
                  </div>
                  <div className={styles.recentMeta}>
                    <span className={styles.stage}>{formatStage(app.stage)}</span>
                    <span className={styles.date}>{formatDate(app.applied_at)}</span>
                  </div>
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>{text.candidate.dashboard.noActiveApps}</p>
          )}
        </section>

        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>{text.candidate.dashboard.savedJobs}</h3>
            <Link href="/candidate/saved-jobs">{text.candidate.dashboard.viewSaved}</Link>
          </div>
          {loadingSaved ? <Skeleton rows={3} /> : savedJobs?.items.length ? (
            <div className={styles.recentList}>
              {savedJobs.items.slice(0, 4).map((saved) => (
                <Link key={saved.vacancy_id} href={`/jobs/${saved.vacancy.id}`} className={styles.recentItem}>
                  <CompanyLogo name={saved.vacancy.company.name} logoUrl={saved.vacancy.company.logo_url} size="sm" className={styles.recentLogo} />
                  <div className={styles.recentCopy}>
                    <strong>{saved.vacancy.title}</strong>
                    <span>{saved.vacancy.company.name}</span>
                  </div>
                  <span className={styles.date}>{formatDate(saved.saved_at)}</span>
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>{text.candidate.dashboard.savedRolesHere}</p>
          )}
        </section>

        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>{text.candidate.dashboard.notifications}</h3>
            <Link href="/candidate/notifications">{text.candidate.dashboard.openInbox}</Link>
          </div>
          {notifications?.items.length ? (
            <div className={styles.recentList}>
              {notifications.items.slice(0, 4).map((notification) => (
                <Link key={notification.id} href="/candidate/notifications" className={styles.recentItem}>
                  <div>
                    <strong>{notification.title}</strong>
                    <span>{notification.body}</span>
                  </div>
                  {!notification.is_read ? <span className={styles.stage}>{text.candidate.dashboard.unread}</span> : null}
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>{text.candidate.dashboard.noNotifications}</p>
          )}
        </section>
      </div>

      <section className={styles.recommendedPanel}>
        <h3 className={styles.sectionTitle}>{text.candidate.dashboard.recommendedJobs}</h3>
        {loadingVacancies ? (
          <Skeleton rows={3} />
        ) : recentVacancies && recentVacancies.items.length > 0 ? (
          <div className={styles.jobsList}>
            {recentVacancies.items.map((v) => (
              <JobCard key={v.id} vacancy={v} variant="compact" />
            ))}
          </div>
        ) : (
          <EmptyState title={text.candidate.dashboard.noJobsAvailable} description={text.candidate.dashboard.checkBackLater} />
        )}
        <div className={styles.browseAction}>
          <Button href="/jobs" variant="secondary">{text.candidate.dashboard.browseAllJobs}</Button>
        </div>
      </section>
    </div>
  );
}

export default function CandidateDashboardPage() {
  return (
    <>
      <DashboardPageHeading title={text.candidate.dashboard.title} subtitle={text.candidate.dashboard.subtitle} />
      <DashboardContent />
    </>
  );
}
