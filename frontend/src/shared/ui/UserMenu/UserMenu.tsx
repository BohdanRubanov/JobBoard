"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";

import { useAppDispatch } from "@/app/store/hooks";
import type { User } from "@/entities/user/model/types";
import { useLogoutMutation } from "@/features/auth/api/authApi";
import { clearCredentials } from "@/features/auth/model/authSlice";
import { baseApi } from "@/shared/api/baseApi";
import { resolveBackendAssetUrl } from "@/shared/config/env";
import { useProtectedFileUrl } from "@/shared/lib/useProtectedFileUrl";
import { text } from "@/shared/text";
import { Button } from "@/shared/ui/Button";
import { Modal } from "@/shared/ui/Modal";

import styles from "./UserMenu.module.scss";

type UserMenuProps = {
  user: User;
};

function ChevronDownIcon() {
  return (
    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M6 9l6 6 6-6" />
    </svg>
  );
}

export function UserMenu({ user }: UserMenuProps) {
  const [open, setOpen] = useState(false);
  const [logoutOpen, setLogoutOpen] = useState(false);
  const wrapperRef = useRef<HTMLDivElement>(null);
  const router = useRouter();
  const dispatch = useAppDispatch();
  const [logout, logoutState] = useLogoutMutation();

  const protectedAvatarUrl = useProtectedFileUrl(user.avatarFileId);
  const avatarUrl = resolveBackendAssetUrl(user.avatarUrl) ?? protectedAvatarUrl;

  const fullName = [user.firstName, user.lastName].filter(Boolean).join(" ");
  const displayName = fullName || user.email.split("@")[0];
  const initial = (user.firstName || user.email).slice(0, 1).toUpperCase();
  const roleLabel = user.role === "recruiter" ? text.auth.roles.recruiter : text.auth.roles.candidate;
  const dashboardHref = user.role === "recruiter" ? "/recruiter" : "/candidate";
  const profileHref = user.role === "recruiter" ? "/recruiter/profile" : "/candidate/profile";

  useEffect(() => {
    if (!open) return undefined;
    function handlePointerDown(e: PointerEvent) {
      if (!wrapperRef.current?.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    document.addEventListener("pointerdown", handlePointerDown);
    return () => document.removeEventListener("pointerdown", handlePointerDown);
  }, [open]);

  async function confirmLogout() {
    try {
      await logout().unwrap();
    } catch (error) {
      void error;
    } finally {
      dispatch(clearCredentials());
      dispatch(baseApi.util.resetApiState());
      setLogoutOpen(false);
      setOpen(false);
      router.replace("/auth/sign-in?notice=logged-out");
    }
  }

  function cancelLogout() {
    if (!logoutState.isLoading) setLogoutOpen(false);
  }

  return (
    <div ref={wrapperRef} className={styles.wrapper}>
      <button
        type="button"
        className={styles.trigger}
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        aria-haspopup="true"
      >
        <span
          className={`${styles.avatar} ${avatarUrl ? styles.avatarHasImage : ""}`}
          style={avatarUrl ? { backgroundImage: `url(${avatarUrl})` } : undefined}
          aria-hidden="true"
        >
          {avatarUrl ? null : initial}
        </span>
        <span className={styles.nameBlock}>
          <span className={styles.name}>{displayName}</span>
          <span className={styles.subtitle}>{text.shell.links.profile}</span>
        </span>
        <span className={styles.chevron}>
          <ChevronDownIcon />
        </span>
      </button>

      {open && (
        <div className={styles.dropdown} role="menu">
          <div className={styles.dropdownProfile}>
            <span
              className={`${styles.dropdownAvatar} ${avatarUrl ? styles.avatarHasImage : ""}`}
              style={avatarUrl ? { backgroundImage: `url(${avatarUrl})` } : undefined}
              aria-hidden="true"
            >
              {avatarUrl ? null : initial}
            </span>
            <div className={styles.dropdownProfileText}>
              <span className={styles.dropdownName}>{displayName}</span>
              <span className={styles.dropdownRole}>{roleLabel}</span>
            </div>
          </div>

          <div className={styles.divider} />

          <Link href={profileHref} className={styles.item} role="menuitem" onClick={() => setOpen(false)}>
            {text.shell.links.profile}
          </Link>
          <Link href={dashboardHref} className={styles.item} role="menuitem" onClick={() => setOpen(false)}>
            {text.shell.links.dashboard}
          </Link>
          {user.role === "candidate" ? (
            <Link href="/candidate/saved-jobs" className={styles.item} role="menuitem" onClick={() => setOpen(false)}>
              {text.shell.links.savedJobs}
            </Link>
          ) : null}
          {user.role === "recruiter" ? (
            <Link href="/recruiter/company" className={styles.item} role="menuitem" onClick={() => setOpen(false)}>
              {text.recruiter.company.profileHeader}
            </Link>
          ) : null}

          <div className={styles.divider} />

          <button
            type="button"
            className={`${styles.item} ${styles.itemLogout}`}
            role="menuitem"
            onClick={() => {
              setOpen(false);
              setLogoutOpen(true);
            }}
          >
            {text.shell.logout}
          </button>
        </div>
      )}

      <Modal open={logoutOpen} title={text.shell.logoutModal.title} onClose={cancelLogout}>
        <p>{text.shell.logoutModal.body}</p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={cancelLogout} disabled={logoutState.isLoading}>
            {text.shell.logoutModal.cancel}
          </Button>
          <Button type="button" variant="danger" onClick={confirmLogout} loading={logoutState.isLoading}>
            {text.shell.logoutModal.confirm}
          </Button>
        </div>
      </Modal>
    </div>
  );
}
