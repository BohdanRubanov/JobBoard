"use client";

import { useCallback, useState } from "react";

import {
  useAdminUsersQuery,
  useAdminBlockUserMutation,
  useAdminUnblockUserMutation,
  useAdminDeleteUserMutation,
} from "@/entities/admin/api/adminApi";
import type { AdminUserSummary } from "@/entities/admin/model/types";
import { Button, Modal, Skeleton } from "@/shared/ui";

import styles from "../AdminTable.module.scss";

const PAGE_SIZE = 20;

const statusLabels: Record<string, string> = {
  active: "Активний",
  suspended: "Заблокований",
  pending_email_verification: "Очікує підтвердження",
};

const roleLabels: Record<string, string> = {
  candidate: "Кандидат",
  recruiter: "Рекрутер",
  admin: "Адміністратор",
};

function StatusBadge({ status }: { status: string }) {
  const cls =
    status === "active"
      ? styles.active
      : status === "suspended"
      ? styles.suspended
      : styles.pending;
  return <span className={`${styles.badge} ${cls}`}>{statusLabels[status] ?? status}</span>;
}

function RoleBadge({ role }: { role: string }) {
  const cls = role === "candidate" ? styles.candidate : styles.recruiter;
  return <span className={`${styles.badge} ${cls}`}>{roleLabels[role] ?? role}</span>;
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("uk-UA", { year: "numeric", month: "short", day: "numeric" });
}

export default function AdminUsersPage() {
  const [search, setSearch] = useState("");
  const [role, setRole] = useState("");
  const [status, setStatus] = useState("");
  const [offset, setOffset] = useState(0);
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [searchTimer, setSearchTimer] = useState<ReturnType<typeof setTimeout> | null>(null);

  const [confirmDelete, setConfirmDelete] = useState<AdminUserSummary | null>(null);
  const [confirmBlock, setConfirmBlock] = useState<AdminUserSummary | null>(null);

  const { data, isLoading, isFetching } = useAdminUsersQuery({
    q: debouncedSearch || undefined,
    role: role || undefined,
    status: status || undefined,
    limit: PAGE_SIZE,
    offset,
  });

  const [blockUser, blockState] = useAdminBlockUserMutation();
  const [unblockUser, unblockState] = useAdminUnblockUserMutation();
  const [deleteUser, deleteState] = useAdminDeleteUserMutation();

  const handleSearch = useCallback(
    (value: string) => {
      setSearch(value);
      if (searchTimer) clearTimeout(searchTimer);
      const t = setTimeout(() => {
        setDebouncedSearch(value);
        setOffset(0);
      }, 350);
      setSearchTimer(t);
    },
    [searchTimer]
  );

  async function handleBlock(user: AdminUserSummary) {
    if (user.status === "suspended") {
      await unblockUser(user.id);
    } else {
      setConfirmBlock(user);
    }
  }

  async function confirmBlockAction() {
    if (!confirmBlock) return;
    await blockUser(confirmBlock.id);
    setConfirmBlock(null);
  }

  async function handleDelete() {
    if (!confirmDelete) return;
    await deleteUser(confirmDelete.id);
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
          <h1>Користувачі</h1>
          <p>Управління всіма користувачами платформи.</p>
        </div>
      </div>

      <div className={styles.toolbar}>
        <input
          className={styles.searchInput}
          placeholder="Пошук за email…"
          value={search}
          onChange={(e) => handleSearch(e.target.value)}
        />
        <select
          className={styles.filterSelect}
          value={role}
          onChange={(e) => { setRole(e.target.value); setOffset(0); }}
        >
          <option value="">Усі ролі</option>
          <option value="candidate">Кандидат</option>
          <option value="recruiter">Рекрутер</option>
        </select>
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
          <div style={{ padding: "1.5rem" }}>
            <Skeleton rows={5} />
          </div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>Користувачів не знайдено.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Email</th>
                <th>Роль</th>
                <th>Статус</th>
                <th>Останній вхід</th>
                <th>Зареєстрований</th>
                <th>Дії</th>
              </tr>
            </thead>
            <tbody>
              {items.map((u) => (
                <tr key={u.id}>
                  <td>{u.email}</td>
                  <td><RoleBadge role={u.role} /></td>
                  <td><StatusBadge status={u.status} /></td>
                  <td>{u.last_login_at ? formatDate(u.last_login_at) : "—"}</td>
                  <td>{formatDate(u.created_at)}</td>
                  <td>
                    <div className={styles.actions}>
                      <button
                        type="button"
                        className={`${styles.actionBtn} ${u.status === "suspended" ? styles.unblock : styles.block}`}
                        onClick={() => handleBlock(u)}
                        disabled={blockState.isLoading || unblockState.isLoading}
                      >
                        {u.status === "suspended" ? "Розблокувати" : "Заблокувати"}
                      </button>
                      <button
                        type="button"
                        className={`${styles.actionBtn} ${styles.danger}`}
                        onClick={() => setConfirmDelete(u)}
                      >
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
            {total > 0
              ? `Показано ${offset + 1}–${Math.min(offset + PAGE_SIZE, total)} з ${total}`
              : "Нічого не знайдено"}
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

      <Modal open={!!confirmBlock} title="Заблокувати користувача?" onClose={() => setConfirmBlock(null)}>
        <p className={styles.confirmText}>
          Заблокувати <strong>{confirmBlock?.email}</strong>? Користувача буде призупинено, вхід буде неможливий.
        </p>
        <div className={styles.modalActions}>
          <Button variant="secondary" onClick={() => setConfirmBlock(null)}>Скасувати</Button>
          <Button variant="danger" onClick={confirmBlockAction} loading={blockState.isLoading}>Заблокувати</Button>
        </div>
      </Modal>

      <Modal open={!!confirmDelete} title="Видалити користувача?" onClose={() => setConfirmDelete(null)}>
        <p className={styles.confirmText}>
          Назавжди видалити <strong>{confirmDelete?.email}</strong>? Цю дію не можна скасувати. Усі дані користувача буде видалено.
        </p>
        <div className={styles.modalActions}>
          <Button variant="secondary" onClick={() => setConfirmDelete(null)}>Скасувати</Button>
          <Button variant="danger" onClick={handleDelete} loading={deleteState.isLoading}>Видалити</Button>
        </div>
      </Modal>
    </div>
  );
}
