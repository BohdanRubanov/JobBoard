"use client";

import { CompanyProfileEditor } from "@/features/profile-editor/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterCompanyPage() {
  return (
    <>
      <DashboardPageHeading title="Company/Profile" subtitle="Manage your company profile and recruiter context." />
      <CompanyProfileEditor />
    </>
  );
}
