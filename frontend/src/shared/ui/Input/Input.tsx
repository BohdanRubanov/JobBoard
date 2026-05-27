import { forwardRef, type InputHTMLAttributes } from "react";

import { classNames } from "@/shared/lib/classNames";

import styles from "./Input.module.scss";

export type InputProps = InputHTMLAttributes<HTMLInputElement> & {
  label?: string;
  error?: string;
};

export const Input = forwardRef<HTMLInputElement, InputProps>(function Input({ label, error, className, id, ...props }, ref) {
  const inputId = id ?? props.name;

  return (
    <label className={classNames(styles.field, className)} htmlFor={inputId}>
      {label ? <span className={styles.label}>{label}</span> : null}
      <input ref={ref} id={inputId} className={classNames(styles.input, error && styles.invalid)} {...props} />
      {error ? <span className={styles.error}>{error}</span> : null}
    </label>
  );
});
