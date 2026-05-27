import type { SelectHTMLAttributes } from "react";

import { classNames } from "@/shared/lib/classNames";

import styles from "./Select.module.scss";

export type SelectOption = {
  value: string;
  label: string;
};

export type SelectProps = SelectHTMLAttributes<HTMLSelectElement> & {
  label?: string;
  error?: string;
  options: SelectOption[];
  placeholder?: string;
};

export function Select({ label, error, options, placeholder, className, id, ...props }: SelectProps) {
  const selectId = id ?? props.name;

  return (
    <label className={classNames(styles.field, className)} htmlFor={selectId}>
      {label ? <span className={styles.label}>{label}</span> : null}
      <select id={selectId} className={classNames(styles.select, error && styles.invalid)} {...props}>
        {placeholder ? <option value="">{placeholder}</option> : null}
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      {error ? <span className={styles.error}>{error}</span> : null}
    </label>
  );
}
