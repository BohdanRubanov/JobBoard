"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useId, useState, type ReactNode } from "react";

import { useAdminMeQuery } from "@/entities/admin/api/adminApi";
import { useAppDispatch } from "@/app/store/hooks";
import { useLogoutMutation } from "@/features/auth/api/authApi";
import { RequireAdmin } from "@/features/auth/ui/RequireAdmin";
import { clearCredentials } from "@/features/auth/model/authSlice";
import { baseApi } from "@/shared/api/baseApi";
import { classNames } from "@/shared/lib/classNames";
import { Button, Modal } from "@/shared/ui";

import styles from "./AdminLayout.module.scss";

// ── Icons ──────────────────────────────────────────────────────────────────────

function IconHome() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
      <polyline points="9 22 9 12 15 12 15 22" />
    </svg>
  );
}

function IconUsers() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
      <circle cx="9" cy="7" r="4" />
      <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
      <path d="M16 3.13a4 4 0 0 1 0 7.75" />
    </svg>
  );
}

function IconUser() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
      <circle cx="12" cy="7" r="4" />
    </svg>
  );
}

function IconBuilding() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <rect x="4" y="2" width="16" height="20" rx="1" />
      <line x1="9" y1="2" x2="9" y2="22" />
      <line x1="15" y1="2" x2="15" y2="22" />
      <line x1="4" y1="8" x2="9" y2="8" />
      <line x1="4" y1="14" x2="9" y2="14" />
      <line x1="15" y1="14" x2="20" y2="14" />
      <line x1="15" y1="8" x2="20" y2="8" />
    </svg>
  );
}

function IconBriefcase() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <rect x="2" y="7" width="20" height="14" rx="2" ry="2" />
      <path d="M16 21V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16" />
    </svg>
  );
}

function IconFileText() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
      <polyline points="14 2 14 8 20 8" />
      <line x1="16" y1="13" x2="8" y2="13" />
      <line x1="16" y1="17" x2="8" y2="17" />
    </svg>
  );
}

function IconBarChart() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <line x1="18" y1="20" x2="18" y2="10" />
      <line x1="12" y1="20" x2="12" y2="4" />
      <line x1="6" y1="20" x2="6" y2="14" />
    </svg>
  );
}

function IconArrowLeft() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <line x1="19" y1="12" x2="5" y2="12" />
      <polyline points="12 19 5 12 12 5" />
    </svg>
  );
}

function IconLogOut() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
      <polyline points="16 17 21 12 16 7" />
      <line x1="21" y1="12" x2="9" y2="12" />
    </svg>
  );
}

// ── Types ──────────────────────────────────────────────────────────────────────

type NavLink = { href: string; label: string; icon: ReactNode; match: (p: string) => boolean };

const navLinks: NavLink[] = [
  { href: "/admin", label: "Overview", icon: <IconHome />, match: (p) => p === "/admin" },
  { href: "/admin/users", label: "Users", icon: <IconUsers />, match: (p) => p.startsWith("/admin/users") },
  { href: "/admin/candidates", label: "Candidates", icon: <IconUser />, match: (p) => p.startsWith("/admin/candidates") },
  { href: "/admin/recruiters", label: "Recruiters", icon: <IconUsers />, match: (p) => p.startsWith("/admin/recruiters") },
  { href: "/admin/companies", label: "Companies", icon: <IconBuilding />, match: (p) => p.startsWith("/admin/companies") },
  { href: "/admin/vacancies", label: "Vacancies", icon: <IconBriefcase />, match: (p) => p.startsWith("/admin/vacancies") },
  { href: "/admin/applications", label: "Applications", icon: <IconFileText />, match: (p) => p.startsWith("/admin/applications") },
  { href: "/admin/analytics", label: "Analytics", icon: <IconBarChart />, match: (p) => p.startsWith("/admin/analytics") },
];

// ── Component ──────────────────────────────────────────────────────────────────

function AdminShell({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const dispatch = useAppDispatch();
  const { data: adminMe } = useAdminMeQuery();
  const [navOpen, setNavOpen] = useState(false);
  const [logoutModal, setLogoutModal] = useState(false);
  const [logout, logoutState] = useLogoutMutation();
  const sidebarId = useId();

  const activeLink = navLinks.find((l) => l.match(pathname ?? ""));

  async function confirmLogout() {
    try {
      await logout().unwrap();
    } catch {
      // ignore
    } finally {
      dispatch(clearCredentials());
      dispatch(baseApi.util.resetApiState());
      setLogoutModal(false);
      router.replace("/auth/sign-in?notice=logged-out");
    }
  }

  return (
    <div className={styles.shell}>
      <header className={styles.topBar}>
        <button
          type="button"
          className={styles.menuButton}
          onClick={() => setNavOpen((v) => !v)}
          aria-expanded={navOpen}
          aria-controls={sidebarId}
        >
          Menu
        </button>
        <Link href="/admin" className={styles.logo}>
          <span className={styles.logoMark} aria-hidden="true">
            <span className={styles.logoBlock1} />
            <span className={styles.logoBlock2} />
            <span className={styles.logoBlock3} />
          </span>
          <span className={styles.logoText}>JobBoard</span>
        </Link>
        <span className={styles.adminBadge}>Admin</span>
        <strong>{activeLink?.label ?? "Admin"}</strong>
        <div className={styles.topIdentity}>
          <span className={styles.adminEmail}>{adminMe?.email}</span>
        </div>
      </header>

      <div className={styles.body}>
        <aside id={sidebarId} className={classNames(styles.sidebar, navOpen && styles.sidebarOpen)}>
          <div className={styles.sidebarSection}>Navigation</div>
          <nav className={styles.nav} aria-label="Admin navigation">
            {navLinks.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className={classNames(activeLink?.href === link.href && styles.active)}
                onClick={() => setNavOpen(false)}
              >
                <span className={styles.navIcon}>{link.icon}</span>
                <span>{link.label}</span>
              </Link>
            ))}
            <div className={styles.navDivider} />
            <Link href="/" onClick={() => setNavOpen(false)}>
              <span className={styles.navIcon}><IconArrowLeft /></span>
              <span>Back to site</span>
            </Link>
            <button
              type="button"
              className={styles.logoutButton}
              onClick={() => setLogoutModal(true)}
            >
              <span className={styles.navIcon}><IconLogOut /></span>
              <span>Logout</span>
            </button>
          </nav>
        </aside>

        <main
          className={styles.content}
          onClick={navOpen ? () => setNavOpen(false) : undefined}
          onKeyDown={navOpen ? (e) => { if (e.key === "Escape") setNavOpen(false); } : undefined}
        >
          {children}
        </main>
      </div>

      <Modal open={logoutModal} title="Log out?" onClose={() => !logoutState.isLoading && setLogoutModal(false)}>
        <p>Are you sure you want to log out?</p>
        <div className={styles.modalActions}>
          <Button variant="secondary" onClick={() => setLogoutModal(false)} disabled={logoutState.isLoading}>
            Cancel
          </Button>
          <Button variant="danger" onClick={confirmLogout} loading={logoutState.isLoading}>
            Log out
          </Button>
        </div>
      </Modal>
    </div>
  );
}

export default function AdminLayout({ children }: { children: ReactNode }) {
  return (
    <RequireAdmin>
      <AdminShell>{children}</AdminShell>
    </RequireAdmin>
  );
}
