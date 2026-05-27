import type { HTMLAttributes, ReactNode } from "react";

import { classNames } from "@/shared/lib/classNames";

import styles from "./Badge.module.scss";

type BadgeTone = "neutral" | "primary" | "success" | "warning" | "danger";

export type BadgeProps = HTMLAttributes<HTMLSpanElement> & {
  children: ReactNode;
  tone?: BadgeTone;
};

export function Badge({ children, tone = "neutral", className, ...props }: BadgeProps) {
  return (
    <span className={classNames(styles.badge, styles[tone], className)} {...props}>
      {children}
    </span>
  );
}
