import Link from "next/link";

import styles from "./Footer.module.scss";

export function Footer() {
  return (
    <footer className={styles.footer}>
      <div className={`container ${styles.inner}`}>
        <div>
          <strong>JobBoard</strong>
          <p>The most trusted job board connecting top talent with industry-leading companies worldwide.</p>
        </div>
        <nav aria-label="Footer navigation">
          <section>
            <h2>Candidates</h2>
            <Link href="/jobs">Find Jobs</Link>
            <Link href="/companies">Top Companies</Link>
            <Link href="/salaries">Salary Guide</Link>
            <Link href="/career-advice">Career Advice</Link>
          </section>
          <section>
            <h2>Employers</h2>
            <Link href="/auth/sign-up?role=recruiter">Post a Job</Link>
            <Link href="/search-resumes">Search Resumes</Link>
            <Link href="/pricing">Pricing</Link>
            <Link href="/hr-resources">HR Resources</Link>
          </section>
          <section>
            <h2>Legal</h2>
            <Link href="/privacy">Privacy Policy</Link>
            <Link href="/terms">Terms of Service</Link>
            <Link href="/cookies">Cookie Policy</Link>
            <Link href="/accessibility">Accessibility</Link>
          </section>
          <section>
            <h2>Support</h2>
            <Link href="/help">Help Center</Link>
            <Link href="/contact">Contact Us</Link>
            <Link href="/status">System Status</Link>
            <Link href="/api">API</Link>
          </section>
        </nav>
      </div>
    </footer>
  );
}
