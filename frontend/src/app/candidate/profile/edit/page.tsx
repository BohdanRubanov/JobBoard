"use client";

import { text } from "@/shared/text";
import { CandidateProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function EditCandidateProfilePage() {
  return (
    <>
      <DashboardPageHeading
        title={text.candidate.profile.editTitle}
        subtitle={text.candidate.profile.editSubtitle}
      />
      <CandidateProfileEditor />
    </>
  );
}
