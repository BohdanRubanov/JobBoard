"use client";

import Link from "next/link";

import {
  useAdminOverviewQuery,
  useAdminUsersQuery,
  useAdminApplicationsQuery,
} from "@/entities/admin/api/adminApi";
import { CompanyLogo, Skeleton } from "@/shared/ui";

import styles from "./AdminDashboard.module.scss";

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("uk-UA", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
  });
}

const roleLabels: Record<string, string> = {
  candidate: "Кандидат",
  recruiter: "Рекрутер",
  admin: "Адмін",
};

const statusLabels: Record<string, string> = {
  active: "Активний",
  pending_email_verification: "Email не підтверджено",
  suspended: "Заблокований",
};

const stageLabels: Record<string, string> = {
  submitted: "Надіслано",
  reviewing: "Розгляд",
  interview: "Інтерв'ю",
  offer: "Оффер",
  hired: "Прийнято",
  rejected: "Відхилено",
};

export default function AdminDashboardPage() {
  const { data, isLoading } = useAdminOverviewQuery();
  const { data: usersData, isLoading: usersLoading } = useAdminUsersQuery({ limit: 5 });
  const { data: appsData, isLoading: appsLoading } = useAdminApplicationsQuery({ limit: 5 });

  if (isLoading) return <Skeleton rows={6} />;

  const vacancyTotal =
    (data?.published_vacancies ?? 0) +
    (data?.draft_vacancies ?? 0) +
    (data?.archived_vacancies ?? 0);

  const vacancyBars = [
    { label: "Опублік.", value: data?.published_vacancies ?? 0, key: "published" },
    { label: "Чернетки", value: data?.draft_vacancies ?? 0, key: "draft" },
    { label: "Архів", value: data?.archived_vacancies ?? 0, key: "archived" },
  ];

  const userRoleBars = [
    { label: "Кандидати", value: data?.total_candidates ?? 0 },
    { label: "Рекрутери", value: data?.total_recruiters ?? 0 },
  ];
  const userRoleTotal = (data?.total_candidates ?? 0) + (data?.total_recruiters ?? 0);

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

      <div className={styles.twoCol}>
        <div className={styles.section}>
          <div className={styles.sectionHeader}>
            <h3>Вакансії за статусом</h3>
          </div>
          <div className={styles.barChart}>
            {vacancyBars.map((bar) => (
              <div key={bar.key} className={styles.barItem}>
                <span className={styles.barLabel}>{bar.label}</span>
                <div className={styles.barTrack}>
                  <div
                    className={styles.barFill}
                    style={{ width: vacancyTotal > 0 ? `${(bar.value / vacancyTotal) * 100}%` : "0%" }}
                  />
                </div>
                <span className={styles.barValue}>{bar.value}</span>
              </div>
            ))}
          </div>
        </div>

        <div className={styles.section}>
          <div className={styles.sectionHeader}>
            <h3>Розподіл за роллю</h3>
          </div>
          <div className={styles.barChart}>
            {userRoleBars.map((bar) => (
              <div key={bar.label} className={styles.barItem}>
                <span className={styles.barLabel}>{bar.label}</span>
                <div className={styles.barTrack}>
                  <div
                    className={styles.barFill}
                    style={{ width: userRoleTotal > 0 ? `${(bar.value / userRoleTotal) * 100}%` : "0%" }}
                  />
                </div>
                <span className={styles.barValue}>{bar.value}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className={styles.section}>
        <div className={styles.sectionHeader}>
          <h3>Останні користувачі</h3>
          <Link href="/admin/users">Усі користувачі →</Link>
        </div>
        {usersLoading ? (
          <Skeleton rows={3} />
        ) : !usersData?.items.length ? (
          <p className={styles.emptyText}>Користувачів ще немає.</p>
        ) : (
          <div className={styles.miniTableWrapper}>
            <table className={styles.miniTable}>
              <thead>
                <tr>
                  <th>Email</th>
                  <th>Роль</th>
                  <th>Статус</th>
                  <th>Дата реєстрації</th>
                </tr>
              </thead>
              <tbody>
                {usersData.items.map((u) => (
                  <tr key={u.id}>
                    <td>{u.email}</td>
                    <td>
                      <span className={`${styles.badge} ${styles[u.role]}`}>
                        {roleLabels[u.role] ?? u.role}
                      </span>
                    </td>
                    <td>
                      <span className={`${styles.badge} ${styles[u.status]}`}>
                        {statusLabels[u.status] ?? u.status}
                      </span>
                    </td>
                    <td>{formatDate(u.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <div className={styles.section}>
        <div className={styles.sectionHeader}>
          <h3>Останні заявки</h3>
          <Link href="/admin/applications">Усі заявки →</Link>
        </div>
        {appsLoading ? (
          <Skeleton rows={3} />
        ) : !appsData?.items.length ? (
          <p className={styles.emptyText}>Заявок ще немає.</p>
        ) : (
          <div className={styles.miniTableWrapper}>
            <table className={styles.miniTable}>
              <thead>
                <tr>
                  <th>Кандидат</th>
                  <th>Вакансія</th>
                  <th>Компанія</th>
                  <th>Стадія</th>
                  <th>Дата подачі</th>
                </tr>
              </thead>
              <tbody>
                {appsData.items.map((app) => (
                  <tr key={app.id}>
                    <td>{app.candidate_name || app.candidate_email}</td>
                    <td>{app.vacancy_title}</td>
                    <td>
                      <div className={styles.miniCompany}>
                        <CompanyLogo name={app.company_name} logoUrl={app.company_logo_url} size="sm" className={styles.miniLogo} />
                        <span>{app.company_name}</span>
                      </div>
                    </td>
                    <td>
                      <span className={`${styles.badge} ${styles[app.stage]}`}>
                        {stageLabels[app.stage] ?? app.stage}
                      </span>
                    </td>
                    <td>{formatDate(app.applied_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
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
