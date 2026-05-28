"use client";

import { useEffect, useState } from "react";

import { resolveBackendAssetUrl } from "@/shared/config/env";
import { classNames } from "@/shared/lib/classNames";

import styles from "./CompanyLogo.module.scss";

type CompanyLogoSize = "sm" | "md" | "lg" | "xl";

type CompanyLogoProps = {
  name: string;
  logoUrl?: string | null;
  size?: CompanyLogoSize;
  className?: string;
};

function initials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? "")
    .join("") || "CO";
}

export function CompanyLogo({ name, logoUrl, size = "md", className }: CompanyLogoProps) {
  const [imgError, setImgError] = useState(false);

  const resolvedUrl = resolveBackendAssetUrl(logoUrl);

  useEffect(() => {
    setImgError(false);
  }, [resolvedUrl]);

  const showImage = Boolean(resolvedUrl) && !imgError;

  return (
    <span
      className={classNames(styles.logo, styles[size], className)}
      aria-hidden="true"
    >
      {showImage ? (
        <img
          src={resolvedUrl!}
          alt=""
          className={styles.logoImg}
          onError={() => setImgError(true)}
        />
      ) : (
        initials(name)
      )}
    </span>
  );
}
