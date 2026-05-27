"use client";

import Image from "next/image";
import { useMemo, useState } from "react";

import { useListCompaniesQuery } from "@/entities/company/api/companiesApi";
import type { CompaniesListQuery } from "@/entities/company/model/types";
import { getApiErrorMessage } from "@/shared/api/error";
import {
  designAssets,
  wideIllustrationSize,
} from "@/shared/config/designAssets";
import { useDebounce } from "@/shared/lib/useDebounce";
import { text } from "@/shared/text";
import {
  Button,
  CompanyLogo,
  EmptyState,
  ErrorState,
  Loader,
} from "@/shared/ui";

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

  const query = useMemo<CompaniesListQuery>(
    () => ({
      q: debouncedKeyword.trim() || undefined,
      location: debouncedLocation.trim() || undefined,
      industry: debouncedIndustry.trim() || undefined,
      size_range: sizeRange || undefined,
      limit: PAGE_LIMIT,
      offset,
    }),
    [debouncedIndustry, debouncedKeyword, debouncedLocation, sizeRange, offset],
  );

  const { data, isLoading, isFetching, error, refetch } =
    useListCompaniesQuery(query);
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
          <p className={styles.eyebrow}>{text.companies.eyebrow}</p>
          <h1>{text.companies.title}</h1>
          <p>{text.companies.desc}</p>
        </div>
        <div className={styles.heroArtwork}>
          <Image
            src={designAssets.companyDiscovery}
            alt={text.companies.heroImageAlt}
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            className={styles.heroImage}
          />
          <div className={styles.heroPanel}>
            <span>{text.companies.directoryLabel}</span>
            <strong>
              {companies.length}
              {data?.meta.nextOffset !== undefined ? "+" : ""}
            </strong>
            <p>
              {isFetching
                ? text.companies.refreshing
                : text.companies.matchingFilters}
            </p>
          </div>
        </div>
      </section>

      <section
        className={`container ${styles.filters}`}
        aria-label={text.companies.filterPanelLabel}
      >
        <input
          value={keyword}
          onChange={(event) => {
            setKeyword(event.target.value);
            handleFilterChange();
          }}
          placeholder={text.companies.searchByName}
        />
        <input
          value={location}
          onChange={(event) => {
            setLocation(event.target.value);
            handleFilterChange();
          }}
          placeholder={text.companies.locationPlaceholder}
        />
        <input
          value={industry}
          onChange={(event) => {
            setIndustry(event.target.value);
            handleFilterChange();
          }}
          placeholder={text.companies.industryPlaceholder}
        />
        <select
          value={sizeRange}
          onChange={(event) => {
            setSizeRange(event.target.value);
            handleFilterChange();
          }}
          aria-label={text.companies.sizeLabel}
        >
          <option value="">{text.companies.anySize}</option>
          <option value="1-10">{text.companies.size_1_10}</option>
          <option value="11-50">{text.companies.size_11_50}</option>
          <option value="51-200">{text.companies.size_51_200}</option>
          <option value="201-500">{text.companies.size_201_500}</option>
          <option value="501-1000">{text.companies.size_501_1000}</option>
          <option value="1001+">{text.companies.size_1001plus}</option>
        </select>
      </section>

      <section className={`container ${styles.results}`} aria-live="polite">
        <div className={styles.toolbar}>
          <p>
            {isFetching
              ? text.companies.loading
              : `${companies.length} ${text.companies.companiesFound}`}
          </p>
          <Button type="button" variant="secondary" onClick={clearFilters}>
            {text.common.clearFilters}
          </Button>
        </div>

        {isLoading ? <Loader label={text.companies.loadingLabel} /> : null}
        {error ? (
          <ErrorState
            message={getApiErrorMessage(error)}
            action={<Button onClick={() => refetch()}>{text.common.retry}</Button>}
          />
        ) : null}
        {!isLoading && !error && companies.length === 0 ? (
          <EmptyState
            title={text.companies.noFound}
            description={text.companies.noFoundDesc}
          />
        ) : null}

        {companies.length > 0 ? (
          <div className={`${styles.grid} ${isFetching ? styles.faded : ""}`}>
            {companies.map((company) => (
              <article key={company.id} className={styles.card}>
                <CompanyLogo
                  name={company.name}
                  logoUrl={company.logoUrl}
                  size="md"
                  className={styles.logo}
                />
                <div className={styles.cardBody}>
                  <h2>{company.name}</h2>
                  <p>{company.description || text.companies.noOverview}</p>
                  <dl>
                    <div>
                      <dt>{text.companyDetail.location}</dt>
                      <dd>
                        {[company.city, company.country]
                          .filter(Boolean)
                          .join(", ") || text.common.notSpecified}
                      </dd>
                    </div>
                    <div>
                      <dt>{text.companyDetail.industry}</dt>
                      <dd>{company.industry || text.common.notSpecified}</dd>
                    </div>
                    <div>
                      <dt>{text.companies.sizeLabel}</dt>
                      <dd>{company.sizeRange || text.common.notSpecified}</dd>
                    </div>
                    <div>
                      <dt>{text.companyDetail.openRoles}</dt>
                      <dd>{company.openVacanciesCount}</dd>
                    </div>
                  </dl>
                </div>
                <div className={styles.cardActions}>
                  <Button href={`/companies/${company.id}`} size="sm">
                    {text.companies.viewCompany}
                  </Button>
                  <Button
                    href={`/jobs?company_id=${company.id}`}
                    size="sm"
                    variant="secondary"
                  >
                    {text.companies.openJobs}
                  </Button>
                </div>
              </article>
            ))}
          </div>
        ) : null}

        {data?.meta.nextOffset !== undefined || offset > 0 ? (
          <div
            className={styles.pagination}
            aria-label={text.companies.paginationLabel}
          >
            <Button
              type="button"
              variant="secondary"
              disabled={offset <= 0}
              onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}
            >
              {text.common.previous}
            </Button>
            <span>
              {text.common.page} {Math.floor(offset / PAGE_LIMIT) + 1}
            </span>
            <Button
              type="button"
              variant="secondary"
              disabled={data?.meta.nextOffset === undefined}
              onClick={() => setOffset(data?.meta.nextOffset ?? offset)}
            >
              {text.common.next}
            </Button>
          </div>
        ) : null}
      </section>
    </main>
  );
}
