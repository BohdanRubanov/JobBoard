"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useRef, useState } from "react";

import { useAppSelector } from "@/app/store/hooks";
import { useT } from "@/shared/i18n";
import { Button } from "@/shared/ui";
import { LanguageSelector } from "@/shared/ui/LanguageSelector";
import { UserMenu } from "@/shared/ui/UserMenu";

import styles from "./PublicHeader.module.scss";

function BookmarkIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
    </svg>
  );
}

export function PublicHeader() {
  const t = useT();
  const headerRef = useRef<HTMLElement>(null);
  const [open, setOpen] = useState(false);
  const pathname = usePathname();
  const accessToken = useAppSelector((state) => state.auth.accessToken);
  const currentUser = useAppSelector((state) => state.auth.currentUser);
  const hydrated = useAppSelector((state) => state.auth.hydrated);
  const isResolvingAuth = !hydrated || (Boolean(accessToken) && !currentUser);
  const savedJobsHref = currentUser?.role === "candidate" ? "/candidate/saved-jobs" : "/auth/sign-in";

  const publicLinks = [
    { href: "/jobs", label: t.nav.findJobs },
    { href: "/companies", label: t.nav.companies },
    { href: "/salaries", label: t.nav.salaries },
    { href: "/career-advice", label: t.nav.careerAdvice }
  ] as const;

  useEffect(() => {
    if (!open) return undefined;
    function handlePointerDown(event: PointerEvent) {
      if (!headerRef.current?.contains(event.target as Node)) {
        setOpen(false);
      }
    }
    document.addEventListener("pointerdown", handlePointerDown);
    return () => document.removeEventListener("pointerdown", handlePointerDown);
  }, [open]);

  function isActive(href: string): boolean {
    return href === "/" ? pathname === href : (pathname?.startsWith(href) ?? false);
  }

  return (
    <header ref={headerRef} className={styles.header}>
      <div className={`container ${styles.inner}`}>
        <Link href="/" className={styles.logo} aria-label={t.common.homeAriaLabel}>
          <span className={styles.logoMark} aria-hidden="true">
            <span className={styles.logoBlock1} />
            <span className={styles.logoBlock2} />
            <span className={styles.logoBlock3} />
          </span>
          <span className={styles.logoText}>{t.common.brand}</span>
        </Link>

        <nav className={styles.nav} aria-label={t.common.mainNavigation}>
          {publicLinks.map((link) => (
            <Link
              key={link.href}
              href={link.href}
              className={isActive(link.href) ? styles.active : undefined}
              aria-current={isActive(link.href) ? "page" : undefined}
            >
              {link.label}
            </Link>
          ))}
        </nav>

        <div className={styles.actions}>
          {isResolvingAuth ? (
            <span className={styles.actionsPlaceholder} aria-hidden="true" />
          ) : currentUser ? (
            <>
              <Link className={styles.savedLink} href={savedJobsHref}>
                <BookmarkIcon />
                <span className={styles.savedLabel}>{t.nav.savedJobs}</span>
              </Link>
              <span className={styles.langWrap}>
                <LanguageSelector />
              </span>
              <UserMenu user={currentUser} />
            </>
          ) : (
            <>
              <Link className={styles.savedLink} href="/auth/sign-in">
                <BookmarkIcon />
                <span className={styles.savedLabel}>{t.nav.savedJobs}</span>
              </Link>
              <span className={styles.langWrap}>
                <LanguageSelector />
              </span>
              <Link className={styles.textAction} href="/auth/sign-in">
                {t.nav.signIn}
              </Link>
              <Link className={styles.createAccountBtn} href="/auth/sign-up">
                {t.nav.createAccount}
              </Link>
            </>
          )}
        </div>

        <Button
          type="button"
          variant="secondary"
          size="sm"
          className={styles.menuButton}
          onClick={() => setOpen((v) => !v)}
          aria-expanded={open}
        >
          {t.nav.menu}
        </Button>
      </div>

      {open ? (
        <nav className={styles.mobileNav} aria-label={t.common.mobileNavigation}>
          {publicLinks.map((link) => (
            <Link
              key={link.href}
              href={link.href}
              className={isActive(link.href) ? styles.active : undefined}
              aria-current={isActive(link.href) ? "page" : undefined}
              onClick={() => setOpen(false)}
            >
              {link.label}
            </Link>
          ))}
          {isResolvingAuth ? null : currentUser ? (
            <>
              <Link href={savedJobsHref} onClick={() => setOpen(false)}>
                {t.nav.savedJobs}
              </Link>
              <Link
                href={currentUser.role === "recruiter" ? "/recruiter" : "/candidate"}
                onClick={() => setOpen(false)}
              >
                {t.nav.dashboard}
              </Link>
            </>
          ) : (
            <>
              <Link href="/auth/sign-in" onClick={() => setOpen(false)}>
                {t.nav.signIn}
              </Link>
              <Link href="/auth/sign-up" onClick={() => setOpen(false)}>
                {t.nav.createAccount}
              </Link>
            </>
          )}
        </nav>
      ) : null}
    </header>
  );
}
