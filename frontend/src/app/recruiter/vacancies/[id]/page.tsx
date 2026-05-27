"use client";

import { useParams } from "next/navigation";

import { RecruiterVacancyDetail } from "@/features/recruiter-vacancies/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterVacancyDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";

  return (
    <>
      <DashboardPageHeading title="Preview vacancy" subtitle="Review before publishing to candidates." />
      <RecruiterVacancyDetail id={id} />
    </>
  );
}
