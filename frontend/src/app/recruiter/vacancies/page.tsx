"use client";

import { text } from "@/shared/text";
import { RecruiterVacancyList } from "@/features/recruiter-vacancies/ui";
import { Button } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterVacanciesPage() {
  return (
    <>
      <DashboardPageHeading
        title={text.recruiter.vacancies.title}
        subtitle={text.recruiter.vacancies.subtitle}
        action={<Button href="/recruiter/vacancies/create">{text.recruiter.vacancies.createVacancy}</Button>}
      />
      <RecruiterVacancyList />
    </>
  );
}
