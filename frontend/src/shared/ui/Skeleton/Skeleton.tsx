import { classNames } from "@/shared/lib/classNames";

import styles from "./Skeleton.module.scss";

export type SkeletonProps = {
  rows?: number;
  className?: string;
};

export function Skeleton({ rows = 3, className }: SkeletonProps) {
  return (
    <div className={classNames(styles.skeleton, className)} aria-hidden="true">
      {Array.from({ length: rows }).map((_, index) => (
        <span key={index} className={styles.line} />
      ))}
    </div>
  );
}
