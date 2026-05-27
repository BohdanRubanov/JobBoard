"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useId, useMemo, useState, type ReactNode } from "react";

import { useAppDispatch, useAppSelector } from "@/app/store/hooks";
import type { User, UserRole } from "@/entities/user/model/types";
import { useGetNotificationsQuery } from "@/entities/notification/api/notificationsApi";
import { useLogoutMutation, useResendEmailVerificationMutation } from "@/features/auth/api/authApi";
import { clearCredentials } from "@/features/auth/model/authSlice";
import { baseApi } from "@/shared/api/baseApi";
import { getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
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

type ShellLinkKey = keyof typeof text.shell.links;

type DashboardLink = {
  href: string;
  labelKey: ShellLinkKey;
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

const candidateLinkDefs: DashboardLink[] = [
  { href: "/candidate", labelKey: "dashboard", icon: <IconHome />, match: (p) => p === "/candidate" },
  { href: "/candidate/profile", labelKey: "profile", icon: <IconUser />, match: (p) => p.startsWith("/candidate/profile") },
  { href: "/candidate/saved-jobs", labelKey: "savedJobs", icon: <IconBookmark />, match: (p) => p.startsWith("/candidate/saved-jobs") },
  { href: "/candidate/applications", labelKey: "applications", icon: <IconFileText />, match: (p) => p.startsWith("/candidate/applications") },
  { href: "/candidate/notifications", labelKey: "notifications", icon: <IconBell />, isNotification: true, match: (p) => p === "/candidate/notifications" || p === "/notifications" },
  { href: "/candidate/security", labelKey: "security", icon: <IconShield />, match: (p) => p === "/candidate/security" || p === "/settings/security" }
];

const recruiterLinkDefs: DashboardLink[] = [
  { href: "/recruiter", labelKey: "overview", icon: <IconHome />, match: (p) => p === "/recruiter" },
  {
    href: "/recruiter/vacancies",
    labelKey: "myVacancies",
    icon: <IconBriefcase />,
    match: (p) => p.startsWith("/recruiter/vacancies") && p !== "/recruiter/vacancies/new" && p !== "/recruiter/vacancies/create"
  },
  { href: "/recruiter/vacancies/create", labelKey: "postJob", icon: <IconPlus />, match: (p) => p === "/recruiter/vacancies/create" || p === "/recruiter/vacancies/new" },
  { href: "/recruiter/company", labelKey: "company", icon: <IconBuilding />, match: (p) => p === "/recruiter/company" || p.startsWith("/recruiter/profile") },
  { href: "/recruiter/notifications", labelKey: "notifications", icon: <IconBell />, isNotification: true, match: (p) => p === "/recruiter/notifications" || p === "/notifications" },
  { href: "/recruiter/security", labelKey: "security", icon: <IconShield />, match: (p) => p === "/recruiter/security" }
];

// ── Component ──────────────────────────────────────────────────────────────────

function EmailVerificationBanner({ user }: { user: User }) {
  const [resendVerification, resendState] = useResendEmailVerificationMutation();
  const [message, setMessage] = useState("");
  const [failed, setFailed] = useState(false);

  if (user.emailVerifiedAt) {
    return null;
  }

  async function handleResend() {
    setMessage("");
    setFailed(false);

    try {
      const result = await resendVerification().unwrap();
      setMessage(
        result.message === "email is already verified"
          ? text.auth.verifyBanner.alreadyVerified
          : text.auth.verifyBanner.linkSent
      );
    } catch (error) {
      setFailed(true);
      setMessage(getApiErrorMessage(error));
    }
  }

  return (
    <section className={styles.verifyBanner} aria-live="polite">
      <div className={styles.verifyIcon} aria-hidden="true">
        <IconShield />
      </div>
      <div className={styles.verifyCopy}>
        <strong>{text.auth.verifyBanner.confirm}</strong>
        <span>{text.auth.verifyBanner.sendLink} {user.email}.</span>
        {message ? (
          <p className={failed ? styles.verifyError : styles.verifySuccess}>{message}</p>
        ) : null}
      </div>
      <Button type="button" onClick={handleResend} loading={resendState.isLoading} className={styles.verifyAction}>
        {text.auth.verifyBanner.verifyBtn}
      </Button>
    </section>
  );
}

export function DashboardShell({ role, title, subtitle, action, children }: DashboardShellProps) {
  const pathname = usePathname();
  const router = useRouter();
  const dispatch = useAppDispatch();
  const storedUser = useAppSelector((state) => state.auth.currentUser);
  const [navOpen, setNavOpen] = useState(false);
  const [logoutModalOpen, setLogoutModalOpen] = useState(false);
  const [logout, logoutState] = useLogoutMutation();
  const sidebarId = useId();

  const linkDefs = role === "candidate" ? candidateLinkDefs : recruiterLinkDefs;
  const links = linkDefs.map((def) => ({
    ...def,
    label: text.shell.links[def.labelKey]
  }));

  const { data: notificationsData } = useGetNotificationsQuery({ limit: 1 }, { skip: !storedUser });
  const unreadCount = notificationsData?.unreadCount ?? 0;

  const activeLink = useMemo(() => {
    const currentPathname = pathname ?? "";
    return links.find((link) => link.match?.(currentPathname));
  }, [links, pathname]);

  const mobileTitle = activeLink?.label ?? (role === "candidate" ? text.shell.candidate : text.shell.recruiter);

  function isActive(link: { href: string }) {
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
          {text.shell.menu}
        </Button>
        <span className={styles.mobileTitle}>{mobileTitle}</span>
        <span className={styles.mobileRole}>{storedUser?.email?.split("@")[0] ?? ""}</span>
      </div>

      <div className={styles.body}>
        <aside id={sidebarId} className={classNames(styles.sidebar, navOpen && styles.sidebarOpen)}>
          <div className={styles.workspaceLabel}>
            {role === "candidate" ? text.shell.candidate : text.shell.recruiter}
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
                    <span className={styles.srOnly}>{unreadCount} {text.shell.unreadSr}</span>
                  </span>
                ) : null}
              </Link>
            ))}
            <button type="button" className={styles.logoutButton} onClick={() => setLogoutModalOpen(true)}>
              <span className={styles.navIcon}><IconLogOut /></span>
              <span className={styles.navLabel}>{text.shell.logout}</span>
            </button>
          </nav>

          <div className={styles.sidebarPromo}>
            <div className={styles.promoCard}>
              <span className={styles.promoBadge}>{text.shell.resumeBoost.badge}</span>
              <p className={styles.promoTitle}>{text.shell.resumeBoost.title}</p>
              <p className={styles.promoDesc}>{text.shell.resumeBoost.desc}</p>
              <Link href="/career-advice" className={styles.promoBtn} onClick={() => setNavOpen(false)}>
                {text.shell.resumeBoost.btn}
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
          {storedUser ? <EmailVerificationBanner user={storedUser} /> : null}
          {children}
        </main>
      </div>

      <Modal open={logoutModalOpen} title={text.shell.logoutModal.title} onClose={cancelLogout}>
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
