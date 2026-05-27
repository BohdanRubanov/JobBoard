"use client";

import { RecruiterProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterProfilePage() {
  return (
    <>
      <DashboardPageHeading title="Edit profile" subtitle="Keep your recruiter contact details current." />
      <RecruiterProfileEditor />
    </>
  );
}
