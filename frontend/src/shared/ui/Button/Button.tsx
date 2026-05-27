import Link from "next/link";
import type { ButtonHTMLAttributes, ReactNode } from "react";

import { classNames } from "@/shared/lib/classNames";

import styles from "./Button.module.scss";

type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";
type ButtonSize = "sm" | "md" | "lg";

type ButtonCommonProps = {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
  fullWidth?: boolean;
  children: ReactNode;
  className?: string;
};

type ButtonAsButton = ButtonCommonProps &
  Omit<ButtonHTMLAttributes<HTMLButtonElement>, "href"> & {
    href?: undefined;
  };

type ButtonAsLink = ButtonCommonProps & {
  href: string;
  target?: string;
  rel?: string;
};

export type ButtonProps = ButtonAsButton | ButtonAsLink;

export function Button(props: ButtonProps) {
  const {
    variant = "primary",
    size = "md",
    loading = false,
    fullWidth = false,
    className,
    children,
    ...rest
  } = props;

  const cls = classNames(
    styles.button,
    styles[variant],
    styles[size],
    fullWidth && styles.fullWidth,
    className
  );

  if ("href" in rest && rest.href !== undefined) {
    const { href, target, rel } = rest as { href: string; target?: string; rel?: string };
    return (
      <Link href={href} className={cls} target={target} rel={rel}>
        <span>{children}</span>
      </Link>
    );
  }

  const { disabled, ...buttonRest } = rest as Omit<ButtonAsButton, keyof ButtonCommonProps>;
  return (
    <button className={cls} disabled={disabled || loading} {...buttonRest}>
      {loading ? <span className={styles.spinner} aria-hidden="true" /> : null}
      <span>{children}</span>
    </button>
  );
}
