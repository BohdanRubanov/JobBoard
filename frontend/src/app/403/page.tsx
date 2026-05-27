import Link from "next/link";

import { text } from "@/shared/text";
import { Card } from "@/shared/ui";

import styles from "./ForbiddenPage.module.scss";

export default function ForbiddenPage() {
  return (
    <main className={`container ${styles.page}`}>
      <Card elevated className={styles.card}>
        <h1>403</h1>
        <p>{text.forbidden.desc}</p>
        <Link href="/">{text.forbidden.goHome}</Link>
      </Card>
    </main>
  );
}
