import { classNames } from "@/shared/lib/classNames";

import styles from "./Loader.module.scss";

export type LoaderProps = {
  label?: string;
  className?: string;
};

export function Loader({ label = "Loading", className }: LoaderProps) {
  return (
    <div className={classNames(styles.loader, className)} role="status" aria-live="polite">
      <span className={styles.mark} aria-hidden="true" />
      <span>{label}</span>
    </div>
  );
}
