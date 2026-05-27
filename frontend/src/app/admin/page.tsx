"use client";

import Link from "next/link";

import { useAdminOverviewQuery } from "@/entities/admin/api/adminApi";
import { Skeleton } from "@/shared/ui";

import styles from "./AdminDashboard.module.scss";

export default function AdminDashboardPage() {
  const { data, isLoading } = useAdminOverviewQuery();

  if (isLoading) return <Skeleton rows={6} />;

  return (
    <div className={styles.stack}>
      <div className={styles.pageHeader}>
        <h1>Admin Overview</h1>
        <p>Platform summary and quick navigation.</p>
      </div>

      <div className={styles.statsGrid}>
        <div className={styles.statCard}>
          <span>Total users</span>
          <strong>{data?.total_users ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Candidates</span>
          <strong>{data?.total_candidates ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Recruiters</span>
          <strong>{data?.total_recruiters ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Companies</span>
          <strong>{data?.total_companies ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.highlight}`}>
          <span>Published vacancies</span>
          <strong>{data?.published_vacancies ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Draft vacancies</span>
          <strong>{data?.draft_vacancies ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Archived vacancies</span>
          <strong>{data?.archived_vacancies ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.success}`}>
          <span>Total applications</span>
          <strong>{data?.total_applications ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.warning}`}>
          <span>New users this week</span>
          <strong>{data?.new_users_this_week ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.warning}`}>
          <span>New apps this week</span>
          <strong>{data?.new_apps_this_week ?? 0}</strong>
        </div>
      </div>

      <div className={styles.section}>
        <div className={styles.sectionHeader}>
          <h3>Quick navigation</h3>
        </div>
        <div className={styles.quickNav}>
          <Link href="/admin/users" className={styles.quickNavItem}>Users</Link>
          <Link href="/admin/candidates" className={styles.quickNavItem}>Candidates</Link>
          <Link href="/admin/recruiters" className={styles.quickNavItem}>Recruiters</Link>
          <Link href="/admin/companies" className={styles.quickNavItem}>Companies</Link>
          <Link href="/admin/vacancies" className={styles.quickNavItem}>Vacancies</Link>
          <Link href="/admin/applications" className={styles.quickNavItem}>Applications</Link>
          <Link href="/admin/analytics" className={styles.quickNavItem}>Analytics</Link>
        </div>
      </div>
    </div>
  );
}
