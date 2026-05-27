"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect, useSyncExternalStore, type ReactNode } from "react";

import { useAppSelector } from "@/app/store/hooks";
import type { UserRole } from "@/entities/user/model/types";
import { Skeleton } from "@/shared/ui";

type RequireRoleProps = {
  role: UserRole;
  children: ReactNode;
};

function useIsClient(): boolean {
  return useSyncExternalStore(
    () => () => {},
    () => true,
    () => false
  );
}

export function RequireRole({ role, children }: RequireRoleProps) {
  const router = useRouter();
  const pathname = usePathname();
  const accessToken = useAppSelector((state) => state.auth.accessToken);
  const currentUser = useAppSelector((state) => state.auth.currentUser);
  const hydrated = useAppSelector((state) => state.auth.hydrated);
  const isClient = useIsClient();

  useEffect(() => {
    if (!hydrated) {
      return;
    }

    if (!accessToken) {
      router.replace(`/auth/sign-in?next=${encodeURIComponent(pathname ?? "/")}`);
      return;
    }

    if (currentUser && currentUser.role !== role) {
      router.replace("/403");
    }
  }, [accessToken, currentUser, hydrated, pathname, role, router]);

  if (!isClient) return <Skeleton rows={4} />;
  if (!hydrated || !accessToken || !currentUser) return <Skeleton rows={4} />;
  if (currentUser.role !== role) return <Skeleton rows={4} />;
  return <>{children}</>;
}
