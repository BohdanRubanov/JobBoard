"use client";

import type { ReactNode } from "react";

import { RequireRole } from "@/features/auth/ui";
import { DashboardShell } from "@/widgets/dashboard-shell";

export default function CandidateLayout({ children }: { children: ReactNode }) {
  return (
    <DashboardShell role="candidate">
      <RequireRole role="candidate">{children}</RequireRole>
    </DashboardShell>
  );
}
