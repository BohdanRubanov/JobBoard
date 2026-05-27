"use client";

import { useAdminAnalyticsQuery } from "@/entities/admin/api/adminApi";
import { Skeleton } from "@/shared/ui";

import styles from "../AdminDashboard.module.scss";

export default function AdminAnalyticsPage() {
  const { data, isLoading } = useAdminAnalyticsQuery();

  if (isLoading) return <Skeleton rows={8} />;

  const maxVacCount = Math.max(...(data?.top_companies_by_vacancies.map((c) => c.vacancy_count) ?? [1]), 1);
  const stages = Object.entries(data?.apps_by_stage ?? {});
  const maxStage = Math.max(...stages.map(([, v]) => v), 1);

  return (
    <div className={styles.stack}>
      <div className={styles.pageHeader}>
        <h1>Analytics</h1>
        <p>Platform-wide statistics and trends.</p>
      </div>

      <div className={styles.statsGrid}>
        <div className={styles.statCard}><span>Total users</span><strong>{data?.total_users ?? 0}</strong></div>
        <div className={styles.statCard}><span>Candidates</span><strong>{data?.total_candidates ?? 0}</strong></div>
        <div className={styles.statCard}><span>Recruiters</span><strong>{data?.total_recruiters ?? 0}</strong></div>
        <div className={styles.statCard}><span>Companies</span><strong>{data?.total_companies ?? 0}</strong></div>
        <div className={`${styles.statCard} ${styles.highlight}`}><span>Total vacancies</span><strong>{data?.total_vacancies ?? 0}</strong></div>
        <div className={styles.statCard}><span>Published</span><strong>{data?.published_vacancies ?? 0}</strong></div>
        <div className={styles.statCard}><span>Draft</span><strong>{data?.draft_vacancies ?? 0}</strong></div>
        <div className={styles.statCard}><span>Archived</span><strong>{data?.archived_vacancies ?? 0}</strong></div>
        <div className={styles.statCard}><span>Closed</span><strong>{data?.closed_vacancies ?? 0}</strong></div>
        <div className={`${styles.statCard} ${styles.success}`}><span>Total applications</span><strong>{data?.total_applications ?? 0}</strong></div>
      </div>

      <div className={styles.twoCol}>
        <div className={styles.section}>
          <div className={styles.sectionHeader}><h3>Applications by stage</h3></div>
          <div className={styles.barChart}>
            {stages.length === 0 ? (
              <p style={{ color: "#94a3b8", fontSize: "0.875rem" }}>No data</p>
            ) : stages.map(([stage, count]) => (
              <div key={stage} className={styles.barItem}>
                <span className={styles.barLabel}>{stage}</span>
                <div className={styles.barTrack}>
                  <div
                    className={styles.barFill}
                    style={{ width: `${(count / maxStage) * 100}%` }}
                  />
                </div>
                <span className={styles.barValue}>{count}</span>
              </div>
            ))}
          </div>
        </div>

        <div className={styles.section}>
          <div className={styles.sectionHeader}><h3>Top companies by open vacancies</h3></div>
          <div className={styles.barChart}>
            {(data?.top_companies_by_vacancies.length ?? 0) === 0 ? (
              <p style={{ color: "#94a3b8", fontSize: "0.875rem" }}>No data</p>
            ) : data?.top_companies_by_vacancies.map((co) => (
              <div key={co.id} className={styles.barItem}>
                <span className={styles.barLabel} title={co.name}>{co.name.slice(0, 12)}{co.name.length > 12 ? "…" : ""}</span>
                <div className={styles.barTrack}>
                  <div
                    className={styles.barFill}
                    style={{ width: `${(co.vacancy_count / maxVacCount) * 100}%`, background: "#8b5cf6" }}
                  />
                </div>
                <span className={styles.barValue}>{co.vacancy_count}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className={styles.twoCol}>
        <div className={styles.section}>
          <div className={styles.sectionHeader}><h3>New users (last 7 days)</h3></div>
          <div className={styles.barChart}>
            {(data?.new_users_last_7_days.length ?? 0) === 0 ? (
              <p style={{ color: "#94a3b8", fontSize: "0.875rem" }}>No data</p>
            ) : data?.new_users_last_7_days.map((d) => (
              <div key={d.date} className={styles.barItem}>
                <span className={styles.barLabel}>{d.date.slice(5)}</span>
                <div className={styles.barTrack}>
                  <div
                    className={styles.barFill}
                    style={{
                      width: `${(d.count / Math.max(...(data?.new_users_last_7_days.map((x) => x.count) ?? [1]), 1)) * 100}%`,
                      background: "#10b981"
                    }}
                  />
                </div>
                <span className={styles.barValue}>{d.count}</span>
              </div>
            ))}
          </div>
        </div>

        <div className={styles.section}>
          <div className={styles.sectionHeader}><h3>New vacancies (last 7 days)</h3></div>
          <div className={styles.barChart}>
            {(data?.new_vacancies_last_7_days.length ?? 0) === 0 ? (
              <p style={{ color: "#94a3b8", fontSize: "0.875rem" }}>No data</p>
            ) : data?.new_vacancies_last_7_days.map((d) => (
              <div key={d.date} className={styles.barItem}>
                <span className={styles.barLabel}>{d.date.slice(5)}</span>
                <div className={styles.barTrack}>
                  <div
                    className={styles.barFill}
                    style={{
                      width: `${(d.count / Math.max(...(data?.new_vacancies_last_7_days.map((x) => x.count) ?? [1]), 1)) * 100}%`,
                      background: "#f59e0b"
                    }}
                  />
                </div>
                <span className={styles.barValue}>{d.count}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
