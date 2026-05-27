"use client";

import { RecruiterOverview } from "@/features/recruiter-vacancies/ui";
import { Button } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterDashboardPage() {
  return (
    <>
      <DashboardPageHeading
        title="Recruiter dashboard"
        subtitle="Manage live, draft, and archived job posts."
        action={<Button href="/recruiter/vacancies/create">Create vacancy</Button>}
      />
      <RecruiterOverview />
    </>
  );
}
