"use client";

import { useCallback, useState } from "react";

import { useAdminCandidatesQuery } from "@/entities/admin/api/adminApi";
import { Skeleton } from "@/shared/ui";

import styles from "../AdminTable.module.scss";

const PAGE_SIZE = 20;

const statusLabels: Record<string, string> = {
  active: "Активний",
  suspended: "Заблокований",
  pending_email_verification: "Очікує підтвердження",
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("uk-UA", { year: "numeric", month: "short", day: "numeric" });
}

export default function AdminCandidatesPage() {
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [searchTimer, setSearchTimer] = useState<ReturnType<typeof setTimeout> | null>(null);
  const [status, setStatus] = useState("");
  const [offset, setOffset] = useState(0);

  const { data, isLoading, isFetching } = useAdminCandidatesQuery({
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
          <h1>Кандидати</h1>
          <p>Перегляд усіх акаунтів кандидатів та їхніх профілів.</p>
        </div>
      </div>

      <div className={styles.toolbar}>
        <input
          className={styles.searchInput}
          placeholder="Пошук за ім’ям або email…"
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
          <option value="pending_email_verification">Очікує підтвердження</option>
        </select>
      </div>

      <div className={styles.tableWrapper}>
        {isLoading || isFetching ? (
          <div style={{ padding: "1.5rem" }}><Skeleton rows={5} /></div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>Кандидатів не знайдено.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Ім&apos;я</th>
                <th>Email</th>
                <th>Статус</th>
                <th>Посада</th>
                <th>Місто/Країна</th>
                <th>Навички</th>
                <th>Заявки</th>
                <th>Резюме</th>
                <th>Зареєстрований</th>
              </tr>
            </thead>
            <tbody>
              {items.map((c) => (
                <tr key={c.user_id}>
                  <td>{c.first_name || c.last_name ? `${c.first_name} ${c.last_name}`.trim() : "—"}</td>
                  <td>{c.email}</td>
                  <td>
                    <span className={`${styles.badge} ${c.status === "active" ? styles.active : styles.suspended}`}>
                      {statusLabels[c.status] ?? c.status}
                    </span>
                  </td>
                  <td>{c.current_title || "—"}</td>
                  <td>{[c.city, c.country].filter(Boolean).join(", ") || "—"}</td>
                  <td>{c.skills_count}</td>
                  <td>{c.applications_count}</td>
                  <td>
                    <span className={`${styles.badge} ${c.has_resume ? styles.active : styles.draft}`}>
                      {c.has_resume ? "Так" : "Ні"}
                    </span>
                  </td>
                  <td>{formatDate(c.created_at)}</td>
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
