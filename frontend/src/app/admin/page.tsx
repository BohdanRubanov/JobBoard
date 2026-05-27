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
        <h1>Огляд адмін-панелі</h1>
        <p>Зведення по платформі та швидка навігація.</p>
      </div>

      <div className={styles.statsGrid}>
        <div className={styles.statCard}>
          <span>Усього користувачів</span>
          <strong>{data?.total_users ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Кандидати</span>
          <strong>{data?.total_candidates ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Рекрутери</span>
          <strong>{data?.total_recruiters ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Компанії</span>
          <strong>{data?.total_companies ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.highlight}`}>
          <span>Опубліковані вакансії</span>
          <strong>{data?.published_vacancies ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Чернетки вакансій</span>
          <strong>{data?.draft_vacancies ?? 0}</strong>
        </div>
        <div className={styles.statCard}>
          <span>Архівні вакансії</span>
          <strong>{data?.archived_vacancies ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.success}`}>
          <span>Усього заявок</span>
          <strong>{data?.total_applications ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.warning}`}>
          <span>Нові користувачі за тиждень</span>
          <strong>{data?.new_users_this_week ?? 0}</strong>
        </div>
        <div className={`${styles.statCard} ${styles.warning}`}>
          <span>Нові заявки за тиждень</span>
          <strong>{data?.new_apps_this_week ?? 0}</strong>
        </div>
      </div>

      <div className={styles.section}>
        <div className={styles.sectionHeader}>
          <h3>Швидка навігація</h3>
        </div>
        <div className={styles.quickNav}>
          <Link href="/admin/users" className={styles.quickNavItem}>Користувачі</Link>
          <Link href="/admin/candidates" className={styles.quickNavItem}>Кандидати</Link>
          <Link href="/admin/recruiters" className={styles.quickNavItem}>Рекрутери</Link>
          <Link href="/admin/companies" className={styles.quickNavItem}>Компанії</Link>
          <Link href="/admin/vacancies" className={styles.quickNavItem}>Вакансії</Link>
          <Link href="/admin/applications" className={styles.quickNavItem}>Заявки</Link>
          <Link href="/admin/analytics" className={styles.quickNavItem}>Аналітика</Link>
        </div>
      </div>
    </div>
  );
}
