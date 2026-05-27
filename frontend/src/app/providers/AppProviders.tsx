"use client";

import type { ReactNode } from "react";

import { AuthBootstrap } from "@/features/auth/ui";

import { StoreProvider } from "./StoreProvider";

type AppProvidersProps = {
  children: ReactNode;
};

export function AppProviders({ children }: AppProvidersProps) {
  return (
    <StoreProvider>
      <AuthBootstrap />
      {children}
    </StoreProvider>
  );
}
