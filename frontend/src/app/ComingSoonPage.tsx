import Link from "next/link";

import { text } from "@/shared/text";
import styles from "./ComingSoonPage.module.scss";

type ComingSoonPageProps = {
  title: string;
  description: string;
};

export function ComingSoonPage({ title, description }: ComingSoonPageProps) {

  return (
    <div className={`container ${styles.page}`}>
      <section className={styles.panel}>
        <span className={styles.eyebrow}>{text.comingSoon.eyebrow}</span>
        <h1>{title}</h1>
        <p>{description}</p>
        <div className={styles.actions}>
          <Link className={styles.primary} href="/jobs">
            {text.comingSoon.browseJobs}
          </Link>
          <Link className={styles.secondary} href="/">
            {text.comingSoon.backHome}
          </Link>
        </div>
      </section>
    </div>
  );
}
