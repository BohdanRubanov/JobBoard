"use client";

import { useCallback, useState } from "react";

import { useAdminApplicationsQuery } from "@/entities/admin/api/adminApi";
import { Skeleton } from "@/shared/ui";

import styles from "../AdminTable.module.scss";

const PAGE_SIZE = 20;

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric" });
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
  return <span className={`${styles.badge} ${classMap[stage] ?? styles.draft}`}>{stage}</span>;
}

function StatusBadge({ status }: { status: string }) {
  const classMap: Record<string, string> = {
    active: styles.active,
    withdrawn: styles.withdrawn,
    rejected: styles.rejected,
    hired: styles.hired,
  };
  return <span className={`${styles.badge} ${classMap[status] ?? styles.draft}`}>{status}</span>;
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
          <h1>Applications</h1>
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
          <option value="">All stages</option>
          <option value="submitted">Submitted</option>
          <option value="reviewing">Reviewing</option>
          <option value="interview">Interview</option>
          <option value="offer">Offer</option>
          <option value="hired">Hired</option>
          <option value="rejected">Rejected</option>
        </select>
        <select
          className={styles.filterSelect}
          value={status}
          onChange={(e) => { setStatus(e.target.value); setOffset(0); }}
        >
          <option value="">All statuses</option>
          <option value="active">Active</option>
          <option value="withdrawn">Withdrawn</option>
          <option value="rejected">Rejected</option>
          <option value="hired">Hired</option>
        </select>
      </div>

      <div className={styles.tableWrapper}>
        {isLoading || isFetching ? (
          <div style={{ padding: "1.5rem" }}><Skeleton rows={5} /></div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>Ні applications found.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Candidate</th>
                <th>Vacancy</th>
                <th>Company</th>
                <th>Stage</th>
                <th>Status</th>
                <th>Applied</th>
                <th>Updated</th>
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
                  <td>{app.company_name}</td>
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
