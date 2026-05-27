"use client";

import { text } from "@/shared/text";
import { VacancyForm } from "@/features/recruiter-vacancies/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function CreateVacancyPage() {
  return (
    <>
      <DashboardPageHeading
        title={text.recruiter.vacancyPageHeadings.createTitle}
        subtitle={text.recruiter.vacancyPageHeadings.createSubtitle}
      />
      <VacancyForm mode="create" />
    </>
  );
}
