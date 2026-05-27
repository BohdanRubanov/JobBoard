"use client";

import { useT } from "@/shared/i18n";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

import { CandidateProfileView } from "./CandidateProfileView";

export default function CandidateProfilePage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading
        title={t.candidate.profile.title}
        subtitle={t.candidate.profile.subtitle}
      />
      <CandidateProfileView />
    </>
  );
}
