"use client";

import { useParams } from "next/navigation";

import { text } from "@/shared/text";
import { RecruiterVacancyDetail } from "@/features/recruiter-vacancies/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function RecruiterVacancyDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";

  return (
    <>
      <DashboardPageHeading title={text.recruiter.vacancyPageHeadings.previewTitle} subtitle={text.recruiter.vacancyPageHeadings.previewSubtitle} />
      <RecruiterVacancyDetail id={id} />
    </>
  );
}
