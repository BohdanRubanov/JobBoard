import Link from "next/link";

import { useT } from "@/shared/i18n";
import styles from "./ComingSoonPage.module.scss";

type ComingSoonPageProps = {
  title: string;
  description: string;
};

export function ComingSoonPage({ title, description }: ComingSoonPageProps) {
  const t = useT();

  return (
    <div className={`container ${styles.page}`}>
      <section className={styles.panel}>
        <span className={styles.eyebrow}>{t.comingSoon.eyebrow}</span>
        <h1>{title}</h1>
        <p>{description}</p>
        <div className={styles.actions}>
          <Link className={styles.primary} href="/jobs">
            {t.comingSoon.browseJobs}
          </Link>
          <Link className={styles.secondary} href="/">
            {t.comingSoon.backHome}
          </Link>
        </div>
      </section>
    </div>
  );
}
