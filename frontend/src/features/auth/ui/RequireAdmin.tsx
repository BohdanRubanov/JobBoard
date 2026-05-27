"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { type ReactNode, useSyncExternalStore } from "react";
import { useAppSelector } from "@/app/store/hooks";
import { useAdminMeQuery } from "@/entities/admin/api/adminApi";
import { useT } from "@/shared/i18n";
import { Skeleton } from "@/shared/ui";

import styles from "./RequireAdmin.module.scss";

function useIsClient(): boolean {
  return useSyncExternalStore(
    () => () => { },
    () => true,
    () => false,
  );
}

type RequireAdminProps = {
  children: ReactNode;
};

export function RequireAdmin({ children }: RequireAdminProps) {
  const router = useRouter();
  const t = useT();
  const accessToken = useAppSelector((s) => s.auth.accessToken);
  const hydrated = useAppSelector((s) => s.auth.hydrated);
  const isClient = useIsClient();

  const { data, isLoading, isError, error } = useAdminMeQuery(undefined, {
    skip: !hydrated || !accessToken,
  });

  if (!isClient) return <Skeleton rows={4} />;

  if (!hydrated || !accessToken) {
    if (hydrated && !accessToken) {
      router.replace("/auth/sign-in?next=/admin");
      return <Skeleton rows={4} />;
    }
    return <Skeleton rows={4} />;
  }

  if (isLoading) return <Skeleton rows={4} />;

  if (isError || !data?.is_admin) {
    const isForbidden =
      isError && (error as { status?: number })?.status === 403;
    return (
      <div className={styles.forbidden}>
        <div className={styles.forbiddenCard}>
          <span className={styles.forbiddenIcon}>!</span>
          <h1>{t.auth.requireAdmin.accessDenied}</h1>
          <p>
            {isForbidden
              ? t.auth.requireAdmin.forbidden
              : t.auth.requireAdmin.adminRequired}
          </p>
          <Link href="/" className={styles.backLink}>
            {t.auth.requireAdmin.backToHome}
          </Link>
        </div>
      </div>
    );
  }

  return <>{children}</>;
}
