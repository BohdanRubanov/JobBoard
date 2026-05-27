import Link from "next/link";

import { Card } from "@/shared/ui";

import styles from "./ForbiddenPage.module.scss";

export default function ForbiddenPage() {
  return (
    <main className={`container ${styles.page}`}>
      <Card elevated className={styles.card}>
        <h1>403</h1>
        <p>You do not have permission to view this page.</p>
        <Link href="/">Go home</Link>
      </Card>
    </main>
  );
}
