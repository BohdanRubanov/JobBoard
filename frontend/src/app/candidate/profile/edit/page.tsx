"use client";

import { useT } from "@/shared/i18n";
import { CandidateProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function EditCandidateProfilePage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading
        title={t.candidate.profile.editTitle}
        subtitle={t.candidate.profile.editSubtitle}
      />
      <CandidateProfileEditor />
    </>
  );
}
