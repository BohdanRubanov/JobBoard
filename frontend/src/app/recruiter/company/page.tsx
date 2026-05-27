"use client";

import { useT } from "@/shared/i18n";
import { CompanyProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterCompanyPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading title={t.recruiter.company.title} subtitle={t.recruiter.company.subtitle} />
      <CompanyProfileEditor />
    </>
  );
}
