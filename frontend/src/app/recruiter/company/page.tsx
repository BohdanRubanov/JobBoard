"use client";

import { text } from "@/shared/text";
import { CompanyProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterCompanyPage() {
  return (
    <>
      <DashboardPageHeading title={text.recruiter.company.title} subtitle={text.recruiter.company.subtitle} />
      <CompanyProfileEditor />
    </>
  );
}
