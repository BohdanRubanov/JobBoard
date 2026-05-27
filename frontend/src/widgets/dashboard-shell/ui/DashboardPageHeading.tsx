import type { ReactNode } from "react";

import styles from "./DashboardShell.module.scss";

type DashboardPageHeadingProps = {
  title: string;
  subtitle?: string;
  action?: ReactNode;
};

export function DashboardPageHeading({ title, subtitle, action }: DashboardPageHeadingProps) {
  return (
    <div className={styles.heading}>
      <div>
        <h1>{title}</h1>
        {subtitle ? <p>{subtitle}</p> : null}
      </div>
      {action ? <div className={styles.headingAction}>{action}</div> : null}
    </div>
  );
}
