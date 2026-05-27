import Link from "next/link";

import styles from "./ComingSoonPage.module.scss";

type ComingSoonPageProps = {
  title: string;
  description: string;
};

export function ComingSoonPage({ title, description }: ComingSoonPageProps) {
  return (
    <div className={`container ${styles.page}`}>
      <section className={styles.panel}>
        <span className={styles.eyebrow}>Coming soon</span>
        <h1>{title}</h1>
        <p>{description}</p>
        <div className={styles.actions}>
          <Link className={styles.primary} href="/jobs">
            Browse jobs
          </Link>
          <Link className={styles.secondary} href="/">
            Back home
          </Link>
        </div>
      </section>
    </div>
  );
}
