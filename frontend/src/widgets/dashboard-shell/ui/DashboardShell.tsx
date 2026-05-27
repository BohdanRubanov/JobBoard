"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useId, useMemo, useState, type ReactNode } from "react";

import { useAppDispatch, useAppSelector } from "@/app/store/hooks";
import type { UserRole } from "@/entities/user/model/types";
import { useGetNotificationsQuery } from "@/entities/notification/api/notificationsApi";
import { useLogoutMutation } from "@/features/auth/api/authApi";
import { clearCredentials } from "@/features/auth/model/authSlice";
import { baseApi } from "@/shared/api/baseApi";
import { classNames } from "@/shared/lib/classNames";
import { Button, Modal } from "@/shared/ui";

import styles from "./DashboardShell.module.scss";

// ── Icons ──────────────────────────────────────────────────────────────────────

function IconHome() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
      <polyline points="9 22 9 12 15 12 15 22" />
    </svg>
  );
}

function IconUser() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
      <circle cx="12" cy="7" r="4" />
    </svg>
  );
}

function IconBookmark() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
    </svg>
  );
}

function IconFileText() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
      <polyline points="14 2 14 8 20 8" />
      <line x1="16" y1="13" x2="8" y2="13" />
      <line x1="16" y1="17" x2="8" y2="17" />
    </svg>
  );
}

function IconBell() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
      <path d="M13.73 21a2 2 0 0 1-3.46 0" />
    </svg>
  );
}

function IconShield() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
    </svg>
  );
}

function IconLogOut() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
      <polyline points="16 17 21 12 16 7" />
      <line x1="21" y1="12" x2="9" y2="12" />
    </svg>
  );
}

function IconBriefcase() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <rect x="2" y="7" width="20" height="14" rx="2" ry="2" />
      <path d="M16 21V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16" />
    </svg>
  );
}

function IconPlus() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <line x1="12" y1="5" x2="12" y2="19" />
      <line x1="5" y1="12" x2="19" y2="12" />
    </svg>
  );
}

function IconBuilding() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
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

// ── Types ──────────────────────────────────────────────────────────────────────

type DashboardLink = {
  href: string;
  label: string;
  icon: ReactNode;
  isNotification?: boolean;
  match?: (pathname: string) => boolean;
};

type DashboardShellProps = {
  role: UserRole;
  title?: string;
  subtitle?: string;
  action?: ReactNode;
  children: ReactNode;
};

// ── Nav definitions ────────────────────────────────────────────────────────────

const candidateLinks: DashboardLink[] = [
  { href: "/candidate", label: "Dashboard", icon: <IconHome />, match: (pathname) => pathname === "/candidate" },
  { href: "/candidate/profile", label: "Profile", icon: <IconUser />, match: (pathname) => pathname.startsWith("/candidate/profile") },
  { href: "/candidate/saved-jobs", label: "Saved Jobs", icon: <IconBookmark />, match: (pathname) => pathname.startsWith("/candidate/saved-jobs") },
  { href: "/candidate/applications", label: "Applications", icon: <IconFileText />, match: (pathname) => pathname.startsWith("/candidate/applications") },
  {
    href: "/candidate/notifications",
    label: "Notifications",
    icon: <IconBell />,
    isNotification: true,
    match: (pathname) => pathname === "/candidate/notifications" || pathname === "/notifications"
  },
  { href: "/candidate/security", label: "Security", icon: <IconShield />, match: (pathname) => pathname === "/candidate/security" || pathname === "/settings/security" }
];

const recruiterLinks: DashboardLink[] = [
  { href: "/recruiter", label: "Overview", icon: <IconHome />, match: (pathname) => pathname === "/recruiter" },
  {
    href: "/recruiter/vacancies",
    label: "My Vacancies",
    icon: <IconBriefcase />,
    match: (pathname) =>
      pathname.startsWith("/recruiter/vacancies") &&
      pathname !== "/recruiter/vacancies/new" &&
      pathname !== "/recruiter/vacancies/create"
  },
  {
    href: "/recruiter/vacancies/create",
    label: "Post a Job",
    icon: <IconPlus />,
    match: (pathname) => pathname === "/recruiter/vacancies/create" || pathname === "/recruiter/vacancies/new"
  },
  { href: "/recruiter/company", label: "Company/Profile", icon: <IconBuilding />, match: (pathname) => pathname === "/recruiter/company" || pathname.startsWith("/recruiter/profile") },
  {
    href: "/recruiter/notifications",
    label: "Notifications",
    icon: <IconBell />,
    isNotification: true,
    match: (pathname) => pathname === "/recruiter/notifications" || pathname === "/notifications"
  },
  { href: "/recruiter/security", label: "Security", icon: <IconShield />, match: (pathname) => pathname === "/recruiter/security" }
];

// ── Component ──────────────────────────────────────────────────────────────────

export function DashboardShell({ role, title, subtitle, action, children }: DashboardShellProps) {
  const pathname = usePathname();
  const router = useRouter();
  const dispatch = useAppDispatch();
  const storedUser = useAppSelector((state) => state.auth.currentUser);
  const [navOpen, setNavOpen] = useState(false);
  const [logoutModalOpen, setLogoutModalOpen] = useState(false);
  const [logout, logoutState] = useLogoutMutation();
  const sidebarId = useId();
  const links = role === "candidate" ? candidateLinks : recruiterLinks;

  const { data: notificationsData } = useGetNotificationsQuery({ limit: 1 }, { skip: !storedUser });
  const unreadCount = notificationsData?.unreadCount ?? 0;

  const activeLink = useMemo(() => {
    const currentPathname = pathname ?? "";
    return links.find((link) => link.match?.(currentPathname));
  }, [links, pathname]);

  const mobileTitle = activeLink?.label ?? (role === "candidate" ? "Candidate" : "Recruiter");

  function isActive(link: DashboardLink) {
    return activeLink?.href === link.href;
  }

  async function confirmLogout() {
    try {
      await logout().unwrap();
    } catch {
      // If the server-side session is already gone, local cleanup must still happen.
    } finally {
      dispatch(clearCredentials());
      dispatch(baseApi.util.resetApiState());
      setLogoutModalOpen(false);
      router.replace("/auth/sign-in?notice=logged-out");
    }
  }

  function cancelLogout() {
    if (!logoutState.isLoading) {
      setLogoutModalOpen(false);
    }
  }

  return (
    <div className={styles.shell}>
      {/* Mobile-only bar: hamburger + page title */}
      <div className={styles.mobileBar}>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          className={styles.mobileMenuButton}
          onClick={() => setNavOpen((v) => !v)}
          aria-expanded={navOpen}
          aria-controls={sidebarId}
        >
          Menu
        </Button>
        <span className={styles.mobileTitle}>{mobileTitle}</span>
        <span className={styles.mobileRole}>{storedUser?.email?.split("@")[0] ?? ""}</span>
      </div>

      <div className={styles.body}>
        <aside id={sidebarId} className={classNames(styles.sidebar, navOpen && styles.sidebarOpen)}>
          <div className={styles.workspaceLabel}>
            {role === "candidate" ? "Candidate" : "Recruiter"}
          </div>

          <nav className={styles.nav} aria-label={`${role} navigation`}>
            {links.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className={classNames(isActive(link) && styles.active)}
                aria-current={isActive(link) ? "page" : undefined}
                onClick={() => setNavOpen(false)}
              >
                <span className={styles.navIcon}>{link.icon}</span>
                <span className={styles.navLabel}>{link.label}</span>
                {link.isNotification && unreadCount > 0 ? (
                  <span className={styles.notificationBadge}>
                    <span aria-hidden="true">{unreadCount > 99 ? "99+" : unreadCount}</span>
                    <span className={styles.srOnly}>{unreadCount} unread</span>
                  </span>
                ) : null}
              </Link>
            ))}
            <button type="button" className={styles.logoutButton} onClick={() => setLogoutModalOpen(true)}>
              <span className={styles.navIcon}><IconLogOut /></span>
              <span className={styles.navLabel}>Logout</span>
            </button>
          </nav>

          <div className={styles.sidebarPromo}>
            <div className={styles.promoCard}>
              <span className={styles.promoBadge}>New</span>
              <p className={styles.promoTitle}>Resume Boost</p>
              <p className={styles.promoDesc}>Get expert feedback and improve your interview calls.</p>
              <Link href="/career-advice" className={styles.promoBtn} onClick={() => setNavOpen(false)}>
                Improve Now
              </Link>
              <span className={styles.promoDecor} aria-hidden="true" />
              <span className={styles.promoDecor2} aria-hidden="true" />
            </div>
          </div>
        </aside>

        <main
          className={styles.content}
          onClick={navOpen ? () => setNavOpen(false) : undefined}
          onKeyDown={navOpen ? (e) => { if (e.key === "Escape") setNavOpen(false); } : undefined}
        >
          {title ? (
            <div className={styles.heading}>
              <div>
                <h1>{title}</h1>
                {subtitle ? <p>{subtitle}</p> : null}
              </div>
              {action ? <div className={styles.headingAction}>{action}</div> : null}
            </div>
          ) : null}
          {children}
        </main>
      </div>

      <Modal open={logoutModalOpen} title="Log out from this device?" onClose={cancelLogout}>
        <p>Are you sure you want to log out from this device?</p>
        <div className={styles.modalActions}>
          <Button type="button" variant="secondary" onClick={cancelLogout} disabled={logoutState.isLoading}>
            Cancel
          </Button>
          <Button type="button" variant="danger" onClick={confirmLogout} loading={logoutState.isLoading}>
            Log out
          </Button>
        </div>
      </Modal>
    </div>
  );
}
