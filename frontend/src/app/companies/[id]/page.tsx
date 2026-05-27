"use client";

import Image from "next/image";
import Link from "next/link";
import { useParams } from "next/navigation";

import { useGetPublicCompanyQuery } from "@/entities/company/api/companiesApi";
import { useListVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import { JobCard } from "@/entities/vacancy/ui";
import { getApiErrorMessage, getApiErrorStatus } from "@/shared/api/error";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { text } from "@/shared/text";
import { Button, CompanyLogo, EmptyState, ErrorState, Loader, Skeleton } from "@/shared/ui";

import styles from "./CompanyDetailPage.module.scss";

export default function CompanyDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params?.id ?? "";
  const { data: company, isLoading, error, refetch } = useGetPublicCompanyQuery(id, { skip: !id });
  const {
    data: vacancies,
    isLoading: vacanciesLoading,
    error: vacanciesError,
    refetch: refetchVacancies
  } = useListVacanciesQuery({ company_id: id, limit: 8 }, { skip: !id });

  if (isLoading) {
    return <main className={styles.page}><Loader label={text.companyDetail.loadingLabel} /></main>;
  }

  const errorStatus = error ? getApiErrorStatus(error) : null;

  if (errorStatus === 404 || (!error && !company)) {
    return (
      <main className={styles.page}>
        <div className="container">
          <EmptyState
            title={text.companyDetail.notFound}
            description={text.companyDetail.notFoundDesc}
            action={<Button href="/companies">{text.companyDetail.browseCompanies}</Button>}
          />
        </div>
      </main>
    );
  }

  if (error) {
    const message = (errorStatus === 401 || errorStatus === 403)
      ? text.companyDetail.unavailable
      : getApiErrorMessage(error);
    return (
      <main className={styles.page}>
        <div className="container">
          <ErrorState
            message={message}
            action={<Button onClick={() => refetch()}>{text.common.retry}</Button>}
          />
        </div>
      </main>
    );
  }

  return (
    <main className={styles.page}>
      <section className={`container ${styles.hero}`}>
        <Link href="/companies" className={styles.backLink}>{text.companyDetail.backTo}</Link>
        <div className={styles.heroContent}>
          <CompanyLogo name={company.name} logoUrl={company.logoUrl} size="xl" className={styles.logo} />
          <div>
            <span className={styles.eyebrow}>{company.industry || text.companyDetail.employerProfile}</span>
            <h1>{company.name}</h1>
            <p>{company.description || text.companyDetail.noOverview}</p>
          </div>
          <div className={styles.companyArt} aria-hidden="true">
            <Image
              src={designAssets.companyDiscovery}
              alt=""
              width={wideIllustrationSize.width}
              height={wideIllustrationSize.height}
            />
          </div>
          <div className={styles.openRolesBadge}>
            <strong>{company.openVacanciesCount}</strong>
            <span>{company.openVacanciesCount === 1 ? text.companyDetail.openRole : text.companyDetail.openRoles}</span>
          </div>
        </div>
      </section>

      <section className={`container ${styles.details}`}>
        <div><span>{text.companyDetail.location}</span><strong>{[company.city, company.country].filter(Boolean).join(", ") || text.common.notSpecified}</strong></div>
        <div><span>{text.companyDetail.industry}</span><strong>{company.industry || text.common.notSpecified}</strong></div>
        <div><span>{text.companyDetail.companySize}</span><strong>{company.sizeRange || text.common.notSpecified}</strong></div>
        <div><span>{text.companyDetail.openRoles}</span><strong>{company.openVacanciesCount}</strong></div>
        {company.websiteUrl ? (
          <a href={company.websiteUrl} target="_blank" rel="noreferrer">{text.companyDetail.website}</a>
        ) : null}
      </section>

      <section className={`container ${styles.jobs}`}>
        <div className={styles.sectionHeader}>
          <div>
            <h2>{text.companyDetail.openVacancies}</h2>
            <p>{text.companyDetail.openVacanciesDescPrefix} {company.name}.</p>
          </div>
          <Button href={`/jobs?company_id=${company.id}`} variant="secondary">{text.companyDetail.viewAllJobs}</Button>
        </div>
        {vacanciesLoading ? (
          <div className={styles.jobList}>
            <Skeleton rows={3} />
            <Skeleton rows={3} />
          </div>
        ) : null}
        {!vacanciesLoading && vacanciesError ? (
          <ErrorState
            message={text.companyDetail.couldNotLoad}
            action={<Button type="button" variant="secondary" onClick={() => refetchVacancies()}>{text.common.retry}</Button>}
          />
        ) : null}
        {!vacanciesLoading && !vacanciesError && vacancies?.items.length === 0 ? (
          <EmptyState title={text.companyDetail.noOpenVacancies} description={text.companyDetail.noOpenVacanciesDesc} />
        ) : null}
        {!vacanciesLoading && !vacanciesError && vacancies && vacancies.items.length > 0 ? (
          <div className={styles.jobList}>
            {vacancies.items.map((vacancy) => <JobCard key={vacancy.id} vacancy={vacancy} variant="list" />)}
          </div>
        ) : null}
      </section>
    </main>
  );
}
