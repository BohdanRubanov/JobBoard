"use client";

import Link from "next/link";

import { text } from "@/shared/text";

import styles from "./Footer.module.scss";

export function Footer() {

  return (
    <footer className={styles.footer}>
      <div className={`container ${styles.inner}`}>
        <div>
          <strong>{text.common.brand}</strong>
          <p>{text.footer.tagline}</p>
        </div>
        <nav aria-label="Footer navigation">
          <section>
            <h2>{text.footer.candidates}</h2>
            <Link href="/jobs">{text.footer.findJobs}</Link>
            <Link href="/companies">{text.footer.topCompanies}</Link>
            <Link href="/salaries">{text.footer.salaryGuide}</Link>
            <Link href="/career-advice">{text.footer.careerAdvice}</Link>
          </section>
          <section>
            <h2>{text.footer.employers}</h2>
            <Link href="/auth/sign-up?role=recruiter">{text.footer.postJob}</Link>
            <Link href="/search-resumes">{text.footer.searchResumes}</Link>
            <Link href="/pricing">{text.footer.pricing}</Link>
            <Link href="/hr-resources">{text.footer.hrResources}</Link>
          </section>
          <section>
            <h2>{text.footer.legal}</h2>
            <Link href="/privacy">{text.footer.privacyPolicy}</Link>
            <Link href="/terms">{text.footer.termsOfService}</Link>
            <Link href="/cookies">{text.footer.cookiePolicy}</Link>
            <Link href="/accessibility">{text.footer.accessibility}</Link>
          </section>
          <section>
            <h2>{text.footer.support}</h2>
            <Link href="/help">{text.footer.helpCenter}</Link>
            <Link href="/contact">{text.footer.contactUs}</Link>
            <Link href="/status">{text.footer.systemStatus}</Link>
            <Link href="/api">{text.footer.api}</Link>
          </section>
        </nav>
      </div>
    </footer>
  );
}
