"use client";

import { useT } from "@/shared/i18n";
import { RecruiterProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterProfilePage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading title={t.recruiter.profile.title} subtitle={t.recruiter.profile.subtitle} />
      <RecruiterProfileEditor />
    </>
  );
}
