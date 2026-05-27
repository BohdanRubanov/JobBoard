"use client";

import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";

import { useAppSelector } from "@/app/store/hooks";
import { getDefaultAuthenticatedPath } from "@/features/auth/lib/routes";

type AuthPageGateProps = {
  children: ReactNode;
};

export function AuthPageGate({ children }: AuthPageGateProps) {
  const router = useRouter();
  const currentUser = useAppSelector((state) => state.auth.currentUser);
  const hydrated = useAppSelector((state) => state.auth.hydrated);

  useEffect(() => {
    if (hydrated && currentUser) {
      router.replace(getDefaultAuthenticatedPath(currentUser.role));
    }
  }, [currentUser, hydrated, router]);

  if (!hydrated) {
    return <>{children}</>;
  }

  if (currentUser) {
    return null;
  }

  return <>{children}</>;
}
