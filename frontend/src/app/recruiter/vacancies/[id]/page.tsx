"use client";

import { useParams } from "next/navigation";

import { useT } from "@/shared/i18n";
import { RecruiterVacancyDetail } from "@/features/recruiter-vacancies/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterVacancyDetailPage() {
  const t = useT();
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";

  return (
    <>
      <DashboardPageHeading title={t.recruiter.vacancyPageHeadings.previewTitle} subtitle={t.recruiter.vacancyPageHeadings.previewSubtitle} />
      <RecruiterVacancyDetail id={id} />
    </>
  );
}
