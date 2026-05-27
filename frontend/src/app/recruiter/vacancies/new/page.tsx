"use client";

import { useT } from "@/shared/i18n";
import { VacancyForm } from "@/features/recruiter-vacancies/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function CreateVacancyPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading
        title={t.recruiter.vacancyPageHeadings.createTitle}
        subtitle={t.recruiter.vacancyPageHeadings.createSubtitle}
      />
      <VacancyForm mode="create" />
    </>
  );
}
