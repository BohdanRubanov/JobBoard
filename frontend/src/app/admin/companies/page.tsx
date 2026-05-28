"use client";

import { useCallback, useState } from "react";

import {
  useAdminCompaniesQuery,
  useAdminDeleteCompanyMutation,
} from "@/entities/admin/api/adminApi";
import type { AdminCompanySummary } from "@/entities/admin/model/types";
import { Button, CompanyLogo, Modal, Skeleton } from "@/shared/ui";

import styles from "../AdminTable.module.scss";

const PAGE_SIZE = 20;

const statusLabels: Record<string, string> = {
  active: "Активна",
  deleted: "Деактивована",
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("uk-UA", { year: "numeric", month: "short", day: "numeric" });
}

export default function AdminCompaniesPage() {
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [searchTimer, setSearchTimer] = useState<ReturnType<typeof setTimeout> | null>(null);
  const [offset, setOffset] = useState(0);
  const [confirmDelete, setConfirmDelete] = useState<AdminCompanySummary | null>(null);

  const { data, isLoading, isFetching } = useAdminCompaniesQuery({
    q: debouncedSearch || undefined,
    limit: PAGE_SIZE,
    offset,
  });

  const [deleteCompany, deleteState] = useAdminDeleteCompanyMutation();

  const handleSearch = useCallback(
    (value: string) => {
      setSearch(value);
      if (searchTimer) clearTimeout(searchTimer);
      const t = setTimeout(() => { setDebouncedSearch(value); setOffset(0); }, 350);
      setSearchTimer(t);
    },
    [searchTimer]
  );

  async function handleDelete() {
    if (!confirmDelete) return;
    await deleteCompany(confirmDelete.id);
    setConfirmDelete(null);
  }

  const items = data?.items ?? [];
  const meta = data?.meta;
  const total = meta?.total ?? 0;
  const hasPrev = offset > 0;
  const hasНаступна = meta?.next_offset != null;

  return (
    <div className={styles.page}>
      <div className={styles.pageHeader}>
        <div>
          <h1>Компанії</h1>
          <p>Перегляд та управління всіма компаніями на платформі.</p>
        </div>
      </div>

      <div className={styles.toolbar}>
        <input
          className={styles.searchInput}
          placeholder="Пошук за назвою, галуззю або містом…"
          value={search}
          onChange={(e) => handleSearch(e.target.value)}
        />
      </div>

      <div className={styles.tableWrapper}>
        {isLoading || isFetching ? (
          <div style={{ padding: "1.5rem" }}><Skeleton rows={5} /></div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>Компаній не знайдено.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Назва</th>
                <th>Галузь</th>
                <th>Місцезнаходження</th>
                <th>Розмір</th>
                <th>Статус</th>
                <th>Вакансії</th>
                <th>Рекрутери</th>
                <th>Створено</th>
                <th>Дії</th>
              </tr>
            </thead>
            <tbody>
              {items.map((co) => (
                <tr key={co.id}>
                  <td>
                    <div className={styles.entityCell}>
                      <CompanyLogo name={co.name} logoUrl={co.logo_url} size="sm" />
                      <strong>{co.name}</strong>
                    </div>
                  </td>
                  <td>{co.industry || "—"}</td>
                  <td>{[co.city, co.country].filter(Boolean).join(", ") || "—"}</td>
                  <td>{co.size_range || "—"}</td>
                  <td>
                    <span className={`${styles.badge} ${co.status === "active" ? styles.active : styles.deleted}`}>
                      {statusLabels[co.status] ?? co.status}
                    </span>
                  </td>
                  <td>{co.vacancies_count}</td>
                  <td>{co.recruiters_count}</td>
                  <td>{formatDate(co.created_at)}</td>
                  <td>
                    <div className={styles.actions}>
                      <button
                        type="button"
                        className={`${styles.actionBtn} ${styles.danger}`}
                        onClick={() => setConfirmDelete(co)}
                      >
                        Деактивувати
                      </button>
                    </div>
                  </td>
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

      <Modal open={!!confirmDelete} title="Деактивувати компанію?" onClose={() => setConfirmDelete(null)}>
        <p className={styles.confirmText}>
          Деактивувати <strong>{confirmDelete?.name}</strong>? Компанію буде позначено як видалену та приховано з платформи.
        </p>
        <div className={styles.modalActions}>
          <Button variant="secondary" onClick={() => setConfirmDelete(null)}>Скасувати</Button>
          <Button variant="danger" onClick={handleDelete} loading={deleteState.isLoading}>Деактивувати</Button>
        </div>
      </Modal>
    </div>
  );
}
