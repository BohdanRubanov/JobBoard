"use client";

import { VacancyForm } from "@/features/recruiter-vacancies/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function CreateVacancyPage() {
  return (
    <>
      <DashboardPageHeading
        title="Create vacancy"
        subtitle="Build a job post that candidates can trust."
      />
      <VacancyForm mode="create" />
    </>
  );
}
