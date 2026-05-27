import Link from "next/link";

import { EmptyState } from "@/shared/ui";

import styles from "./NotFound.module.scss";

export default function NotFound() {
  return (
    <div className={`container ${styles.page}`}>
      <EmptyState
        title="Page not found"
        description="The page you requested does not exist or has moved."
        action={
          <Link href="/jobs" className={styles.link}>
            Browse jobs
          </Link>
        }
      />
    </div>
  );
}
