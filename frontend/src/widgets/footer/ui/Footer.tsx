"use client";

import Link from "next/link";

import { useT } from "@/shared/i18n";

import styles from "./Footer.module.scss";

export function Footer() {
  const t = useT();

  return (
    <footer className={styles.footer}>
      <div className={`container ${styles.inner}`}>
        <div>
          <strong>{t.common.brand}</strong>
          <p>{t.footer.tagline}</p>
        </div>
        <nav aria-label="Footer navigation">
          <section>
            <h2>{t.footer.candidates}</h2>
            <Link href="/jobs">{t.footer.findJobs}</Link>
            <Link href="/companies">{t.footer.topCompanies}</Link>
            <Link href="/salaries">{t.footer.salaryGuide}</Link>
            <Link href="/career-advice">{t.footer.careerAdvice}</Link>
          </section>
          <section>
            <h2>{t.footer.employers}</h2>
            <Link href="/auth/sign-up?role=recruiter">{t.footer.postJob}</Link>
            <Link href="/search-resumes">{t.footer.searchResumes}</Link>
            <Link href="/pricing">{t.footer.pricing}</Link>
            <Link href="/hr-resources">{t.footer.hrResources}</Link>
          </section>
          <section>
            <h2>{t.footer.legal}</h2>
            <Link href="/privacy">{t.footer.privacyPolicy}</Link>
            <Link href="/terms">{t.footer.termsOfService}</Link>
            <Link href="/cookies">{t.footer.cookiePolicy}</Link>
            <Link href="/accessibility">{t.footer.accessibility}</Link>
          </section>
          <section>
            <h2>{t.footer.support}</h2>
            <Link href="/help">{t.footer.helpCenter}</Link>
            <Link href="/contact">{t.footer.contactUs}</Link>
            <Link href="/status">{t.footer.systemStatus}</Link>
            <Link href="/api">{t.footer.api}</Link>
          </section>
        </nav>
      </div>
    </footer>
  );
}
