"use client";

import { useT } from "@/shared/i18n";
import { RecruiterVacancyList } from "@/features/recruiter-vacancies/ui";
import { Button } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterVacanciesPage() {
  const t = useT();
  return (
    <>
      <DashboardPageHeading
        title={t.recruiter.vacancies.title}
        subtitle={t.recruiter.vacancies.subtitle}
        action={<Button href="/recruiter/vacancies/create">{t.recruiter.vacancies.createVacancy}</Button>}
      />
      <RecruiterVacancyList />
    </>
  );
}
