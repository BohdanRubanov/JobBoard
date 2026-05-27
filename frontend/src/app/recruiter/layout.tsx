"use client";

import type { ReactNode } from "react";

import { RequireRole } from "@/features/auth/ui";
import { DashboardShell } from "@/widgets/dashboard-shell";

export default function RecruiterLayout({ children }: { children: ReactNode }) {
  return (
    <DashboardShell role="recruiter">
      <RequireRole role="recruiter">{children}</RequireRole>
    </DashboardShell>
  );
}
