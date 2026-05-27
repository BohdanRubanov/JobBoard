"use client";

import { RecruiterVacancyList } from "@/features/recruiter-vacancies/ui";
import { Button } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterVacanciesPage() {
  return (
    <>
      <DashboardPageHeading
        title="My vacancies"
        subtitle="Manage live, draft, and archived job posts."
        action={<Button href="/recruiter/vacancies/create">Create vacancy</Button>}
      />
      <RecruiterVacancyList />
    </>
  );
}
