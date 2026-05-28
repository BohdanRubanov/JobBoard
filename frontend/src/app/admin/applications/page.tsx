"use client";

import { useCallback, useState } from "react";

import { useAdminApplicationsQuery } from "@/entities/admin/api/adminApi";
import { CompanyLogo, Skeleton } from "@/shared/ui";

import styles from "../AdminTable.module.scss";

const PAGE_SIZE = 20;

const stageLabels: Record<string, string> = {
  submitted: "Надіслано",
  reviewing: "На розгляді",
  interview: "Співбесіда",
  offer: "Офер",
  hired: "Прийнято",
  rejected: "Відхилено",
};

const statusLabels: Record<string, string> = {
  active: "Активна",
  withdrawn: "Відкликано",
  rejected: "Відхилено",
  hired: "Прийнято",
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("uk-UA", { year: "numeric", month: "short", day: "numeric" });
}

function StageBadge({ stage }: { stage: string }) {
  const classMap: Record<string, string> = {
    submitted: styles.submitted,
    reviewing: styles.reviewing,
    interview: styles.interview,
    offer: styles.offer,
    hired: styles.hired,
    rejected: styles.rejected,
  };
  return <span className={`${styles.badge} ${classMap[stage] ?? styles.draft}`}>{stageLabels[stage] ?? stage}</span>;
}

function StatusBadge({ status }: { status: string }) {
  const classMap: Record<string, string> = {
    active: styles.active,
    withdrawn: styles.withdrawn,
    rejected: styles.rejected,
    hired: styles.hired,
  };
  return <span className={`${styles.badge} ${classMap[status] ?? styles.draft}`}>{statusLabels[status] ?? status}</span>;
}

export default function AdminApplicationsPage() {
  const [stage, setStage] = useState("");
  const [status, setStatus] = useState("");
  const [offset, setOffset] = useState(0);
  const [vacancyId, setVacancyId] = useState("");
  const [debouncedVacancy, setDebouncedVacancy] = useState("");
  const [vacancyTimer, setVacancyTimer] = useState<ReturnType<typeof setTimeout> | null>(null);

  const { data, isLoading, isFetching } = useAdminApplicationsQuery({
    vacancy_id: debouncedVacancy || undefined,
    stage: stage || undefined,
    status: status || undefined,
    limit: PAGE_SIZE,
    offset,
  });

  const handleVacancyFilter = useCallback(
    (value: string) => {
      setVacancyId(value);
      if (vacancyTimer) clearTimeout(vacancyTimer);
      const t = setTimeout(() => { setDebouncedVacancy(value); setOffset(0); }, 350);
      setVacancyTimer(t);
    },
    [vacancyTimer]
  );

  const items = data?.items ?? [];
  const meta = data?.meta;
  const total = meta?.total ?? 0;
  const hasPrev = offset > 0;
  const hasНаступна = meta?.next_offset != null;

  return (
    <div className={styles.page}>
      <div className={styles.pageHeader}>
        <div>
          <h1>Заявки</h1>
          <p>Перегляд усіх заявок на вакансії на платформі.</p>
        </div>
      </div>

      <div className={styles.toolbar}>
        <input
          className={styles.searchInput}
          placeholder="Фільтр за ID вакансії…"
          value={vacancyId}
          onChange={(e) => handleVacancyFilter(e.target.value)}
          style={{ maxWidth: 280 }}
        />
        <select
          className={styles.filterSelect}
          value={stage}
          onChange={(e) => { setStage(e.target.value); setOffset(0); }}
        >
          <option value="">Усі стадії</option>
          <option value="submitted">Надіслано</option>
          <option value="reviewing">На розгляді</option>
          <option value="interview">Співбесіда</option>
          <option value="offer">Офер</option>
          <option value="hired">Прийнято</option>
          <option value="rejected">Відхилено</option>
        </select>
        <select
          className={styles.filterSelect}
          value={status}
          onChange={(e) => { setStatus(e.target.value); setOffset(0); }}
        >
          <option value="">Усі статуси</option>
          <option value="active">Активна</option>
          <option value="withdrawn">Відкликано</option>
          <option value="rejected">Відхилено</option>
          <option value="hired">Прийнято</option>
        </select>
      </div>

      <div className={styles.tableWrapper}>
        {isLoading || isFetching ? (
          <div style={{ padding: "1.5rem" }}><Skeleton rows={5} /></div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>Заявок не знайдено.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Кандидат</th>
                <th>Вакансія</th>
                <th>Компанія</th>
                <th>Стадія</th>
                <th>Статус</th>
                <th>Подано</th>
                <th>Оновлено</th>
              </tr>
            </thead>
            <tbody>
              {items.map((app) => (
                <tr key={app.id}>
                  <td>
                    <div>
                      <strong>{app.candidate_name}</strong>
                      <div style={{ fontSize: "0.78rem", color: "#64748b" }}>{app.candidate_email}</div>
                    </div>
                  </td>
                  <td>{app.vacancy_title}</td>
                  <td>
                    <div className={styles.entityCell}>
                      <CompanyLogo name={app.company_name} logoUrl={app.company_logo_url} size="sm" />
                      <span>{app.company_name}</span>
                    </div>
                  </td>
                  <td><StageBadge stage={app.stage} /></td>
                  <td><StatusBadge status={app.status} /></td>
                  <td>{formatDate(app.applied_at)}</td>
                  <td>{formatDate(app.updated_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <div className={styles.pagination}>
          <span>
            {total > 0 ? `Показано ${offset + 1}–${Math.min(offset + PAGE_SIZE, total)} з ${total}` : "Нічого не знайдено"}
          </span>
          <div className={styles.paginationButtons}>
            <button className={styles.paginationBtn} disabled={!hasPrev} onClick={() => setOffset((o) => Math.max(0, o - PAGE_SIZE))}>
              Попередня
            </button>
            <button className={styles.paginationBtn} disabled={!hasНаступна} onClick={() => setOffset((o) => o + PAGE_SIZE)}>
              Наступна
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
