import Link from "next/link";

import { text } from "@/shared/text";
import { EmptyState } from "@/shared/ui";

import styles from "./NotFound.module.scss";

export default function NotFound() {
  return (
    <div className={`container ${styles.page}`}>
      <EmptyState
        title={text.notFound.title}
        description={text.notFound.desc}
        action={
          <Link href="/jobs" className={styles.link}>
            {text.notFound.browseJobs}
          </Link>
        }
      />
    </div>
  );
}
