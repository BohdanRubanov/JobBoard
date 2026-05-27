"use client";

import { useT } from "@/shared/i18n";
import { RecruiterOverview } from "@/features/recruiter-vacancies/ui";
import { Button } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterDashboardPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading
        title={t.recruiter.dashboard.title}
        subtitle={t.recruiter.dashboard.subtitle}
        action={<Button href="/recruiter/vacancies/create">{t.recruiter.dashboard.createVacancy}</Button>}
      />
      <RecruiterOverview />
    </>
  );
}
