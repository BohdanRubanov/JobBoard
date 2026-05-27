import type { HTMLAttributes, ReactNode } from "react";

import { classNames } from "@/shared/lib/classNames";

import styles from "./Card.module.scss";

export type CardProps = HTMLAttributes<HTMLDivElement> & {
  children: ReactNode;
  elevated?: boolean;
};

export function Card({ children, elevated = false, className, ...props }: CardProps) {
  return (
    <div className={classNames(styles.card, elevated && styles.elevated, className)} {...props}>
      {children}
    </div>
  );
}
