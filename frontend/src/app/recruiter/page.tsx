"use client";

import { text } from "@/shared/text";
import { RecruiterOverview } from "@/features/recruiter-vacancies/ui";
import { Button } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterDashboardPage() {
  return (
    <>
      <DashboardPageHeading
        title={text.recruiter.dashboard.title}
        subtitle={text.recruiter.dashboard.subtitle}
        action={<Button href="/recruiter/vacancies/create">{text.recruiter.dashboard.createVacancy}</Button>}
      />
      <RecruiterOverview />
    </>
  );
}
