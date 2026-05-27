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

function StatusBadge({ status }: { status: string }) {
  const cls =
    status === "active"
      ? styles.active
      : status === "suspended"
      ? styles.suspended
      : styles.pending;
  return <span className={`${styles.badge} ${cls}`}>{status}</span>;
}

function RoleBadge({ role }: { role: string }) {
  const cls = role === "candidate" ? styles.candidate : styles.recruiter;
  return <span className={`${styles.badge} ${cls}`}>{role}</span>;
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric" });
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
  const hasNext = meta?.next_offset != null;

  return (
    <div className={styles.page}>
      <div className={styles.pageHeader}>
        <div>
          <h1>Users</h1>
          <p>Manage all platform users.</p>
        </div>
      </div>

      <div className={styles.toolbar}>
        <input
          className={styles.searchInput}
          placeholder="Search by email…"
          value={search}
          onChange={(e) => handleSearch(e.target.value)}
        />
        <select
          className={styles.filterSelect}
          value={role}
          onChange={(e) => { setRole(e.target.value); setOffset(0); }}
        >
          <option value="">All roles</option>
          <option value="candidate">Candidate</option>
          <option value="recruiter">Recruiter</option>
        </select>
        <select
          className={styles.filterSelect}
          value={status}
          onChange={(e) => { setStatus(e.target.value); setOffset(0); }}
        >
          <option value="">All statuses</option>
          <option value="active">Active</option>
          <option value="suspended">Suspended</option>
          <option value="pending_email_verification">Pending verification</option>
        </select>
      </div>

      <div className={styles.tableWrapper}>
        {isLoading || isFetching ? (
          <div style={{ padding: "1.5rem" }}>
            <Skeleton rows={5} />
          </div>
        ) : items.length === 0 ? (
          <div className={styles.emptyState}>No users found.</div>
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Email</th>
                <th>Role</th>
                <th>Status</th>
                <th>Last login</th>
                <th>Joined</th>
                <th>Actions</th>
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
                        {u.status === "suspended" ? "Unblock" : "Block"}
                      </button>
                      <button
                        type="button"
                        className={`${styles.actionBtn} ${styles.danger}`}
                        onClick={() => setConfirmDelete(u)}
                      >
                        Delete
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
              ? `Showing ${offset + 1}–${Math.min(offset + PAGE_SIZE, total)} of ${total}`
              : "No results"}
          </span>
          <div className={styles.paginationButtons}>
            <button className={styles.paginationBtn} disabled={!hasPrev} onClick={() => setOffset((o) => Math.max(0, o - PAGE_SIZE))}>
              Previous
            </button>
            <button className={styles.paginationBtn} disabled={!hasNext} onClick={() => setOffset((o) => o + PAGE_SIZE)}>
              Next
            </button>
          </div>
        </div>
      </div>

      <Modal open={!!confirmBlock} title="Block user?" onClose={() => setConfirmBlock(null)}>
        <p className={styles.confirmText}>
          Block <strong>{confirmBlock?.email}</strong>? They will be suspended and cannot log in.
        </p>
        <div className={styles.modalActions}>
          <Button variant="secondary" onClick={() => setConfirmBlock(null)}>Cancel</Button>
          <Button variant="danger" onClick={confirmBlockAction} loading={blockState.isLoading}>Block</Button>
        </div>
      </Modal>

      <Modal open={!!confirmDelete} title="Delete user?" onClose={() => setConfirmDelete(null)}>
        <p className={styles.confirmText}>
          Permanently delete <strong>{confirmDelete?.email}</strong>? This cannot be undone. All their data will be removed.
        </p>
        <div className={styles.modalActions}>
          <Button variant="secondary" onClick={() => setConfirmDelete(null)}>Cancel</Button>
          <Button variant="danger" onClick={handleDelete} loading={deleteState.isLoading}>Delete</Button>
        </div>
      </Modal>
    </div>
  );
}
