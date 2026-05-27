import Link from "next/link";

import { useT } from "@/shared/i18n";
import { Card } from "@/shared/ui";

import styles from "./ForbiddenPage.module.scss";

export default function ForbiddenPage() {
  const t = useT();
  return (
    <main className={`container ${styles.page}`}>
      <Card elevated className={styles.card}>
        <h1>403</h1>
        <p>{t.forbidden.desc}</p>
        <Link href="/">{t.forbidden.goHome}</Link>
      </Card>
    </main>
  );
}
