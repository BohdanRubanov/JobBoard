"use client";

import { useCallback, useState } from "react";

import { useAdminRecruitersQuery } from "@/entities/admin/api/adminApi";
import { Skeleton } from "@/shared/ui";

import styles from "../AdminTable.module.scss";

const PAGE_SIZE = 20;

const statusLabels: Record<string, string> = {
  active: "Активний",
  suspended: "Заблокований",
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("uk-UA", { year: "numeric", month: "short", day: "numeric" });
}

export default function AdminRecruitersPage() {
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [searchTimer, setSearchTimer] = useState<ReturnType<typeof setTimeout> | null>(null);
  const [status, setStatus] = useState("");
  const [offset, setOffset] = useState(0);

  const { data, isLoading, isFetching } = useAdminRecruitersQuery({
    q: debouncedSearch || undefined,
    status: status || undefined,
    limit: PAGE_SIZE,
    offset,
  });

  const handleSearch = useCallback(
    (value: string) => {
      setSearch(value);
      if (searchTimer) clearTimeout(searchTimer);
      const t = setTimeout(() => { setDebouncedSearch(value); setOffset(0); }, 350);
      setSearchTimer(t);
    },
    [searchTimer]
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
          <h1>Рекрутери</h1>
          <p>Перегляд усіх акаунтів рекрутерів та їхніх компаній.</p>
        </div>
      </div>

      <div className={styles.toolbar}>
        <input
          className={styles.searchInput}
          placeholder="Пошук за ім’ям, email або компанією…"
          value={search}
          onChange={(e) => handleSearch(e.target.value)}
        />
        <select
          className={styles.filterSelect}
          value={status}
          onChange={(e) => { setStatus(e.target.value); setOffset(0); }}
        >
          <option value="">Усі статуси</option>
          <option value="active">Активний</option>
          <option value="suspended">Заблокований</option>
        </select>
      </div>

      <div className={styles.tableWrapper}>
        {isLoading || isFetching ? (
          <div style={{ padding: "1.5rem" }}><Skeleton rows={5} /></div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>Рекрутерів не знайдено.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Ім&apos;я</th>
                <th>Email</th>
                <th>Статус</th>
                <th>Компанія</th>
                <th>Вакансії</th>
                <th>Заявок отримано</th>
                <th>Зареєстрований</th>
              </tr>
            </thead>
            <tbody>
              {items.map((r) => (
                <tr key={r.user_id}>
                  <td>{r.first_name || r.last_name ? `${r.first_name} ${r.last_name}`.trim() : "—"}</td>
                  <td>{r.email}</td>
                  <td>
                    <span className={`${styles.badge} ${r.status === "active" ? styles.active : styles.suspended}`}>
                      {statusLabels[r.status] ?? r.status}
                    </span>
                  </td>
                  <td>{r.company_name || "—"}</td>
                  <td>{r.vacancies_count}</td>
                  <td>{r.applications_count}</td>
                  <td>{formatDate(r.created_at)}</td>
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
