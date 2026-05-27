"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect, useSyncExternalStore, type ReactNode } from "react";

import { useAppSelector } from "@/app/store/hooks";
import { Skeleton } from "@/shared/ui";

type RequireAuthenticatedProps = {
  children: ReactNode;
};

function useIsClient(): boolean {
  return useSyncExternalStore(
    () => () => {},
    () => true,
    () => false
  );
}

export function RequireAuthenticated({ children }: RequireAuthenticatedProps) {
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
    }
  }, [accessToken, hydrated, pathname, router]);

  if (!isClient) return <Skeleton rows={4} />;
  if (!hydrated || !accessToken || !currentUser) return <Skeleton rows={4} />;
  return <>{children}</>;
}
