"use client";

import { useCallback, useState } from "react";

import {
  useAdminVacanciesQuery,
  useAdminPublishVacancyMutation,
  useAdminArchiveVacancyMutation,
  useAdminUnpublishVacancyMutation,
  useAdminDeleteVacancyMutation,
} from "@/entities/admin/api/adminApi";
import type { AdminVacancySummary } from "@/entities/admin/model/types";
import { Button, CompanyLogo, Modal, Skeleton } from "@/shared/ui";

import styles from "../AdminTable.module.scss";

const PAGE_SIZE = 20;

const statusLabels: Record<string, string> = {
  published: "Опубліковано",
  draft: "Чернетка",
  archived: "Архів",
  closed: "Закрито",
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("uk-UA", { year: "numeric", month: "short", day: "numeric" });
}

function StatusBadge({ status }: { status: string }) {
  const classMap: Record<string, string> = {
    published: styles.published,
    draft: styles.draft,
    archived: styles.archived,
    closed: styles.closed,
  };
  return <span className={`${styles.badge} ${classMap[status] ?? styles.draft}`}>{statusLabels[status] ?? status}</span>;
}

export default function AdminVacanciesPage() {
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [searchTimer, setSearchTimer] = useState<ReturnType<typeof setTimeout> | null>(null);
  const [status, setStatus] = useState("");
  const [offset, setOffset] = useState(0);
  const [confirmDelete, setConfirmDelete] = useState<AdminVacancySummary | null>(null);

  const { data, isLoading, isFetching } = useAdminVacanciesQuery({
    q: debouncedSearch || undefined,
    status: status || undefined,
    limit: PAGE_SIZE,
    offset,
  });

  const [publish] = useAdminPublishVacancyMutation();
  const [archive] = useAdminArchiveVacancyMutation();
  const [unpublish] = useAdminUnpublishVacancyMutation();
  const [deleteVacancy, deleteState] = useAdminDeleteVacancyMutation();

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
    await deleteVacancy(confirmDelete.id);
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
          <h1>Вакансії</h1>
          <p>Модерація та управління всіма вакансіями платформи.</p>
        </div>
      </div>

      <div className={styles.toolbar}>
        <input
          className={styles.searchInput}
          placeholder="Пошук за назвою або компанією…"
          value={search}
          onChange={(e) => handleSearch(e.target.value)}
        />
        <select
          className={styles.filterSelect}
          value={status}
          onChange={(e) => { setStatus(e.target.value); setOffset(0); }}
        >
          <option value="">Усі статуси</option>
          <option value="published">Опубліковано</option>
          <option value="draft">Чернетка</option>
          <option value="archived">Архів</option>
          <option value="closed">Закрито</option>
        </select>
      </div>

      <div className={styles.tableWrapper}>
        {isLoading || isFetching ? (
          <div style={{ padding: "1.5rem" }}><Skeleton rows={5} /></div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>Вакансій не знайдено.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Назва</th>
                <th>Компанія</th>
                <th>Статус</th>
                <th>Тип</th>
                <th>Рівень</th>
                <th>Заявки</th>
                <th>Створено</th>
                <th>Дії</th>
              </tr>
            </thead>
            <tbody>
              {items.map((v) => (
                <tr key={v.id}>
                  <td><strong>{v.title}</strong></td>
                  <td>
                    <div className={styles.entityCell}>
                      <CompanyLogo name={v.company_name} logoUrl={v.company_logo_url} size="sm" />
                      <span>{v.company_name}</span>
                    </div>
                  </td>
                  <td><StatusBadge status={v.status} /></td>
                  <td>{v.employment_type?.replace("_", " ") || "—"}</td>
                  <td>{v.seniority_level || "—"}</td>
                  <td>{v.applications_count}</td>
                  <td>{formatDate(v.created_at)}</td>
                  <td>
                    <div className={styles.actions}>
                      {v.status !== "published" && (
                        <button type="button" className={`${styles.actionBtn} ${styles.publish}`} onClick={() => publish(v.id)}>
                          Опублікувати
                        </button>
                      )}
                      {v.status === "published" && (
                        <button type="button" className={`${styles.actionBtn} ${styles.block}`} onClick={() => unpublish(v.id)}>
                          Зняти з публікації
                        </button>
                      )}
                      {v.status !== "archived" && (
                        <button type="button" className={`${styles.actionBtn} ${styles.archive}`} onClick={() => archive(v.id)}>
                          Архівувати
                        </button>
                      )}
                      <button type="button" className={`${styles.actionBtn} ${styles.danger}`} onClick={() => setConfirmDelete(v)}>
                        Видалити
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

      <Modal open={!!confirmDelete} title="Видалити вакансію?" onClose={() => setConfirmDelete(null)}>
        <p className={styles.confirmText}>
          Назавжди видалити <strong>{confirmDelete?.title}</strong>? Усі пов’язані заявки також буде видалено.
        </p>
        <div className={styles.modalActions}>
          <Button variant="secondary" onClick={() => setConfirmDelete(null)}>Скасувати</Button>
          <Button variant="danger" onClick={handleDelete} loading={deleteState.isLoading}>Видалити</Button>
        </div>
      </Modal>
    </div>
  );
}
