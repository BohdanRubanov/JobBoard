"use client";

import { text } from "@/shared/text";
import { RecruiterProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterProfilePage() {
  return (
    <>
      <DashboardPageHeading title={text.recruiter.profile.title} subtitle={text.recruiter.profile.subtitle} />
      <RecruiterProfileEditor />
    </>
  );
}
