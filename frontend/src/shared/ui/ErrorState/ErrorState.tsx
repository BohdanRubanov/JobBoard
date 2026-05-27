import type { ReactNode } from "react";

import { Card } from "@/shared/ui/Card";

import styles from "./ErrorState.module.scss";

export type ErrorStateProps = {
  title?: string;
  message: string;
  action?: ReactNode;
};

export function ErrorState({ title = "Something went wrong", message, action }: ErrorStateProps) {
  return (
    <Card className={styles.state}>
      <div className={styles.icon} aria-hidden="true">
        !
      </div>
      <h2>{title}</h2>
      <p>{message}</p>
      {action ? <div>{action}</div> : null}
    </Card>
  );
}
