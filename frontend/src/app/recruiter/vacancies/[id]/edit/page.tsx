"use client";

import { useParams } from "next/navigation";

import { useGetRecruiterVacancyQuery } from "@/entities/vacancy/api/vacanciesApi";
import { VacancyForm } from "@/features/recruiter-vacancies/ui";
import { getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Button, ErrorState, Skeleton } from "@/shared/ui";
import { DashboardPageHeading } from "@/widgets/dashboard-shell";

export default function EditVacancyPage() {
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";
  const { data, isLoading, error, refetch } = useGetRecruiterVacancyQuery(id, { skip: !id });

  return (
    <>
      <DashboardPageHeading title={text.recruiter.vacancyPageHeadings.editTitle} subtitle={text.recruiter.vacancyPageHeadings.editSubtitle} />
      {isLoading ? <Skeleton rows={5} /> : null}
      {error ? <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} /> : null}
      {data ? <VacancyForm key={data.id} mode="edit" vacancy={data} /> : null}
    </>
  );
}
