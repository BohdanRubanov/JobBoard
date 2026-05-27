"use client";

import Link from "next/link";

import { useGetMyApplicationsQuery } from "@/entities/application/api/applicationsApi";
import { useGetSavedJobsQuery } from "@/entities/saved-job/api/savedJobsApi";
import { useGetNotificationsQuery } from "@/entities/notification/api/notificationsApi";
import { useGetCandidateProfileQuery } from "@/entities/candidate-profile/api/candidateProfileApi";
import { useListVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import { JobCard } from "@/entities/vacancy/ui";
import { Button, Card, EmptyState, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import styles from "./CandidateDashboard.module.scss";

function formatStage(stage: string): string {
  const labels: Record<string, string> = {
    submitted: "Submitted",
    reviewing: "In review",
    interview: "Interview",
    offer: "Offer",
    hired: "Hired",
    rejected: "Rejected"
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
        <div>
          <span>Candidate workspace</span>
          <h2>Welcome back{profile?.firstName ? `, ${profile.firstName}` : ""}</h2>
          <p>Review active applications, saved roles, profile readiness, and new jobs worth checking next.</p>
        </div>
        <div className={styles.greetingArt} aria-hidden="true">
          {/* <Image
            src={designAssets.candidateWorkspace}
            alt=""
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
          /> */}
        </div>
        <div className={styles.greetingActions}>
          <Button href="/jobs">Browse jobs</Button>
          <Button href="/candidate/profile" variant="secondary">Improve profile</Button>
        </div>
      </div>

      {loadingApps || loadingSaved ? (
        <Skeleton rows={2} />
      ) : (
        <div className={styles.stats}>
          <Card className={styles.statCard}>
            <span>Applications</span>
            <strong>{appCount}</strong>
            <Link href="/candidate/applications">View all</Link>
          </Card>
          <Card className={styles.statCard}>
            <span>Active</span>
            <strong>{activeApps.length}</strong>
          </Card>
          <Card className={styles.statCard}>
            <span>Interviews</span>
            <strong>{interviewApps.length}</strong>
          </Card>
          <Card className={styles.statCard}>
            <span>Saved jobs</span>
            <strong>{savedCount}</strong>
            <Link href="/candidate/saved-jobs">View all</Link>
          </Card>
          <Card className={styles.statCard}>
            <span>Notifications</span>
            <strong>{unreadCount} unread</strong>
            <Link href="/candidate/notifications">View</Link>
          </Card>
          <Card className={`${styles.statCard} ${styles.profileCard}`}>
            <span>Profile</span>
            <strong>{profileCompletion}%</strong>
            <div className={styles.progressTrack} aria-hidden="true">
              <span style={{ width: `${profileCompletion}%` }} />
            </div>
            <Link href="/candidate/profile">Edit</Link>
          </Card>
        </div>
      )}

      <div className={styles.previewGrid}>
        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>Recent applications</h3>
            <Link href="/candidate/applications">View all</Link>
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
                    <span className={styles.stage}>{formatStage(app.stage)}</span>
                    <span className={styles.date}>{formatDate(app.applied_at)}</span>
                  </div>
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>No active applications yet.</p>
          )}
        </section>

        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>Saved jobs</h3>
            <Link href="/candidate/saved-jobs">View saved</Link>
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
            <p className={styles.emptyText}>Saved roles will appear here.</p>
          )}
        </section>

        <section className={styles.previewPanel}>
          <div className={styles.panelHeader}>
            <h3>Notifications</h3>
            <Link href="/candidate/notifications">Open inbox</Link>
          </div>
          {notifications?.items.length ? (
            <div className={styles.recentList}>
              {notifications.items.slice(0, 4).map((notification) => (
                <Link key={notification.id} href="/candidate/notifications" className={styles.recentItem}>
                  <div>
                    <strong>{notification.title}</strong>
                    <span>{notification.body}</span>
                  </div>
                  {!notification.is_read ? <span className={styles.stage}>Unread</span> : null}
                </Link>
              ))}
            </div>
          ) : (
            <p className={styles.emptyText}>No notifications right now.</p>
          )}
        </section>
      </div>

        <section className={styles.recommendedPanel}>
          <h3 className={styles.sectionTitle}>Recommended jobs</h3>
        {loadingVacancies ? (
          <Skeleton rows={3} />
        ) : recentVacancies && recentVacancies.items.length > 0 ? (
          <div className={styles.jobsList}>
            {recentVacancies.items.map((v) => (
              <JobCard key={v.id} vacancy={v} variant="compact" />
            ))}
          </div>
        ) : (
          <EmptyState title="No jobs available" description="Check back later for new opportunities." />
        )}
        <div className={styles.browseAction}>
          <Button href="/jobs" variant="secondary">Browse all jobs</Button>
        </div>
      </section>
    </div>
  );
}

export default function CandidateDashboardPage() {
  return (
    <>
      <DashboardPageHeading title="Dashboard" subtitle="Your job search overview." />
      <DashboardContent />
    </>
  );
}
