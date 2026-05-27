"use client";

import { CandidateProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function EditCandidateProfilePage() {
  return (
    <>
      <DashboardPageHeading
        title="Edit profile"
        subtitle="Keep your candidate profile complete and current."
      />
      <CandidateProfileEditor />
    </>
  );
}
