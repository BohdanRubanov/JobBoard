"use client";

import type { ReactNode } from "react";

import { AuthBootstrap } from "@/features/auth/ui";
import { LanguageProvider } from "@/shared/i18n";

import { StoreProvider } from "./StoreProvider";

type AppProvidersProps = {
  children: ReactNode;
};

export function AppProviders({ children }: AppProvidersProps) {
  return (
    <LanguageProvider>
      <StoreProvider>
        <AuthBootstrap />
        {children}
      </StoreProvider>
    </LanguageProvider>
  );
}
