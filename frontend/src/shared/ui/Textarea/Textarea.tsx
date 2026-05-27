import type { TextareaHTMLAttributes } from "react";

import { classNames } from "@/shared/lib/classNames";

import styles from "./Textarea.module.scss";

export type TextareaProps = TextareaHTMLAttributes<HTMLTextAreaElement> & {
  label?: string;
  error?: string;
};

export function Textarea({ label, error, className, id, ...props }: TextareaProps) {
  const textareaId = id ?? props.name;

  return (
    <label className={classNames(styles.field, className)} htmlFor={textareaId}>
      {label ? <span className={styles.label}>{label}</span> : null}
      <textarea
        id={textareaId}
        className={classNames(styles.textarea, error && styles.invalid)}
        {...props}
      />
      {error ? <span className={styles.error}>{error}</span> : null}
    </label>
  );
}
