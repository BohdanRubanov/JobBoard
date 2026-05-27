"use client";

import Image from "next/image";
import { useMemo, useState } from "react";

import { useListCompaniesQuery } from "@/entities/company/api/companiesApi";
import type { CompaniesListQuery } from "@/entities/company/model/types";
import { useDebounce } from "@/shared/lib/useDebounce";
import { getApiErrorMessage } from "@/shared/api/error";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { Button, CompanyLogo, EmptyState, ErrorState, Loader } from "@/shared/ui";

import styles from "./CompaniesPage.module.scss";

const PAGE_LIMIT = 20;

export default function CompaniesPage() {
  const [keyword, setKeyword] = useState("");
  const [location, setLocation] = useState("");
  const [industry, setIndustry] = useState("");
  const [sizeRange, setSizeRange] = useState("");
  const [offset, setOffset] = useState(0);

  const debouncedKeyword = useDebounce(keyword, 350);
  const debouncedLocation = useDebounce(location, 350);
  const debouncedIndustry = useDebounce(industry, 350);

  const query = useMemo<CompaniesListQuery>(() => ({
    q: debouncedKeyword.trim() || undefined,
    location: debouncedLocation.trim() || undefined,
    industry: debouncedIndustry.trim() || undefined,
    size_range: sizeRange || undefined,
    limit: PAGE_LIMIT,
    offset
  }), [debouncedIndustry, debouncedKeyword, debouncedLocation, sizeRange, offset]);

  const { data, isLoading, isFetching, error, refetch } = useListCompaniesQuery(query);
  const companies = data?.items ?? [];

  function clearFilters() {
    setKeyword("");
    setLocation("");
    setIndustry("");
    setSizeRange("");
    setOffset(0);
  }

  function handleFilterChange() {
    setOffset(0);
  }

  return (
    <main className={styles.page}>
      <section className={`container ${styles.hero}`}>
        <div>
          <p className={styles.eyebrow}>Company directory</p>
          <h1>Research employers before you apply.</h1>
          <p>Compare company profiles, hiring locations, industries, and open roles from employers publishing vacancies on JobBoard.</p>
        </div>
        <div className={styles.heroArtwork}>
          <Image
            src={designAssets.companyDiscovery}
            alt="Company discovery dashboard illustration"
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            className={styles.heroImage}
          />
          <div className={styles.heroPanel}>
            <span>Directory snapshot</span>
            <strong>{companies.length}{data?.meta.nextOffset !== undefined ? "+" : ""}</strong>
            <p>{isFetching ? "Refreshing company matches" : "Companies matching your current filters"}</p>
          </div>
        </div>
      </section>

      <section className={`container ${styles.filters}`} aria-label="Company filters">
        <input
          value={keyword}
          onChange={(event) => { setKeyword(event.target.value); handleFilterChange(); }}
          placeholder="Search by company name"
        />
        <input
          value={location}
          onChange={(event) => { setLocation(event.target.value); handleFilterChange(); }}
          placeholder="Location"
        />
        <input
          value={industry}
          onChange={(event) => { setIndustry(event.target.value); handleFilterChange(); }}
          placeholder="Industry"
        />
        <select
          value={sizeRange}
          onChange={(event) => { setSizeRange(event.target.value); handleFilterChange(); }}
          aria-label="Company size"
        >
          <option value="">Any size</option>
          <option value="1-10">1-10 employees</option>
          <option value="11-50">11-50 employees</option>
          <option value="51-200">51-200 employees</option>
          <option value="201-500">201-500 employees</option>
          <option value="501-1000">501-1000 employees</option>
          <option value="1001+">1001+ employees</option>
        </select>
      </section>

      <section className={`container ${styles.results}`} aria-live="polite">
        <div className={styles.toolbar}>
          <p>{isFetching ? "Loading companies..." : `${companies.length} compan${companies.length === 1 ? "y" : "ies"} found`}</p>
          <Button type="button" variant="secondary" onClick={clearFilters}>
            Clear filters
          </Button>
        </div>

        {isLoading ? <Loader label="Loading companies" /> : null}
        {error ? <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>Retry</Button>} /> : null}
        {!isLoading && !error && companies.length === 0 ? (
          <EmptyState title="No companies found" description="Try a broader keyword, location, or industry filter." />
        ) : null}

        {companies.length > 0 ? (
          <div className={`${styles.grid} ${isFetching ? styles.faded : ""}`}>
            {companies.map((company) => (
              <article key={company.id} className={styles.card}>
                <CompanyLogo name={company.name} logoUrl={company.logoUrl} size="md" className={styles.logo} />
                <div className={styles.cardBody}>
                  <h2>{company.name}</h2>
                  <p>{company.description || "Company overview has not been added yet."}</p>
                  <dl>
                    <div><dt>Location</dt><dd>{[company.city, company.country].filter(Boolean).join(", ") || "Not specified"}</dd></div>
                    <div><dt>Industry</dt><dd>{company.industry || "Not specified"}</dd></div>
                    <div><dt>Size</dt><dd>{company.sizeRange || "Not specified"}</dd></div>
                    <div><dt>Open roles</dt><dd>{company.openVacanciesCount}</dd></div>
                  </dl>
                </div>
                <div className={styles.cardActions}>
                  <Button href={`/companies/${company.id}`} size="sm">View company</Button>
                  <Button href={`/jobs?company_id=${company.id}`} size="sm" variant="secondary">Open jobs</Button>
                </div>
              </article>
            ))}
          </div>
        ) : null}

        {(data?.meta.nextOffset !== undefined || offset > 0) ? (
          <div className={styles.pagination} aria-label="Companies pagination">
            <Button
              type="button"
              variant="secondary"
              disabled={offset <= 0}
              onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}
            >
              Previous
            </Button>
            <span>Page {Math.floor(offset / PAGE_LIMIT) + 1}</span>
            <Button
              type="button"
              variant="secondary"
              disabled={data?.meta.nextOffset === undefined}
              onClick={() => setOffset(data?.meta.nextOffset ?? offset)}
            >
              Next
            </Button>
          </div>
        ) : null}
      </section>
    </main>
  );
}
