import type { ReactNode } from "react";

import { Card } from "@/shared/ui/Card";

import styles from "./AuthCard.module.scss";

type AuthCardProps = {
  title: string;
  description: string;
  children: ReactNode;
};

export function AuthCard({ title, description, children }: AuthCardProps) {
  return (
    <section className={styles.shell}>
      <Card elevated className={styles.card}>
        <div className={styles.heading}>
          <h1>{title}</h1>
          <span>{description}</span>
        </div>
        {children}
      </Card>
    </section>
  );
}
