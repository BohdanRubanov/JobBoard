"use client";

import Image from "next/image";
import Link from "next/link";
import { useParams } from "next/navigation";

import { useGetPublicCompanyQuery } from "@/entities/company/api/companiesApi";
import { useListVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import { JobCard } from "@/entities/vacancy/ui";
import { getApiErrorMessage, getApiErrorStatus } from "@/shared/api/error";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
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
    return <main className={styles.page}><Loader label="Loading company" /></main>;
  }

  const errorStatus = error ? getApiErrorStatus(error) : null;

  if (errorStatus === 404 || (!error && !company)) {
    return (
      <main className={styles.page}>
        <div className="container">
          <EmptyState
            title="Company not found"
            description="This company does not exist or may have been removed."
            action={<Button href="/companies">Browse companies</Button>}
          />
        </div>
      </main>
    );
  }

  if (error) {
    const message = (errorStatus === 401 || errorStatus === 403)
      ? "This company page is currently unavailable."
      : getApiErrorMessage(error);
    return (
      <main className={styles.page}>
        <div className="container">
          <ErrorState
            message={message}
            action={<Button onClick={() => refetch()}>Retry</Button>}
          />
        </div>
      </main>
    );
  }

  return (
    <main className={styles.page}>
      <section className={`container ${styles.hero}`}>
        <Link href="/companies" className={styles.backLink}>Back to companies</Link>
        <div className={styles.heroContent}>
          <CompanyLogo name={company.name} logoUrl={company.logoUrl} size="xl" className={styles.logo} />
          <div>
            <span className={styles.eyebrow}>{company.industry || "Employer profile"}</span>
            <h1>{company.name}</h1>
            <p>{company.description || "This employer has not added a detailed overview yet."}</p>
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
            <span>{company.openVacanciesCount === 1 ? "open role" : "open roles"}</span>
          </div>
        </div>
      </section>

      <section className={`container ${styles.details}`}>
        <div><span>Location</span><strong>{[company.city, company.country].filter(Boolean).join(", ") || "Not specified"}</strong></div>
        <div><span>Industry</span><strong>{company.industry || "Not specified"}</strong></div>
        <div><span>Company size</span><strong>{company.sizeRange || "Not specified"}</strong></div>
        <div><span>Open roles</span><strong>{company.openVacanciesCount}</strong></div>
        {company.websiteUrl ? (
          <a href={company.websiteUrl} target="_blank" rel="noreferrer">Company website</a>
        ) : null}
      </section>

      <section className={`container ${styles.jobs}`}>
        <div className={styles.sectionHeader}>
          <div>
            <h2>Open vacancies</h2>
            <p>Published roles currently available at {company.name}.</p>
          </div>
          <Button href={`/jobs?company_id=${company.id}`} variant="secondary">View all jobs</Button>
        </div>
        {vacanciesLoading ? (
          <div className={styles.jobList}>
            <Skeleton rows={3} />
            <Skeleton rows={3} />
          </div>
        ) : null}
        {!vacanciesLoading && vacanciesError ? (
          <ErrorState
            message="Could not load open roles. Please try again."
            action={<Button type="button" variant="secondary" onClick={() => refetchVacancies()}>Retry</Button>}
          />
        ) : null}
        {!vacanciesLoading && !vacanciesError && vacancies?.items.length === 0 ? (
          <EmptyState title="No open vacancies" description="This company has no published roles right now." />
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
