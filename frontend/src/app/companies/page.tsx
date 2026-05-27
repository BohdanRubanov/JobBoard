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
          <p className={styles.eyebrow}>{t.companies.eyebrow}</p>
          <h1>{t.companies.title}</h1>
          <p>{t.companies.desc}</p>
        </div>
        <div className={styles.heroArtwork}>
          <Image
            src={designAssets.companyDiscovery}
            alt={t.companies.heroImageAlt}
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            className={styles.heroImage}
          />
          <div className={styles.heroPanel}>
            <span>{t.companies.directoryLabel}</span>
            <strong>
              {companies.length}
              {data?.meta.nextOffset !== undefined ? "+" : ""}
            </strong>
            <p>
              {isFetching
                ? t.companies.refreshing
                : t.companies.matchingFilters}
            </p>
          </div>
        </div>
      </section>

      <section
        className={`container ${styles.filters}`}
        aria-label={t.companies.filterPanelLabel}
      >
        <input
          value={keyword}
          onChange={(event) => {
            setKeyword(event.target.value);
            handleFilterChange();
          }}
          placeholder={t.companies.searchByName}
        />
        <input
          value={location}
          onChange={(event) => {
            setLocation(event.target.value);
            handleFilterChange();
          }}
          placeholder={t.companies.locationPlaceholder}
        />
        <input
          value={industry}
          onChange={(event) => {
            setIndustry(event.target.value);
            handleFilterChange();
          }}
          placeholder={t.companies.industryPlaceholder}
        />
        <select
          value={sizeRange}
          onChange={(event) => {
            setSizeRange(event.target.value);
            handleFilterChange();
          }}
          aria-label={t.companies.sizeLabel}
        >
          <option value="">{t.companies.anySize}</option>
          <option value="1-10">{t.companies.size_1_10}</option>
          <option value="11-50">{t.companies.size_11_50}</option>
          <option value="51-200">{t.companies.size_51_200}</option>
          <option value="201-500">{t.companies.size_201_500}</option>
          <option value="501-1000">{t.companies.size_501_1000}</option>
          <option value="1001+">{t.companies.size_1001plus}</option>
        </select>
      </section>

      <section className={`container ${styles.results}`} aria-live="polite">
        <div className={styles.toolbar}>
          <p>
            {isFetching
              ? t.companies.loading
              : `${companies.length} ${t.companies.companiesFound}`}
          </p>
          <Button type="button" variant="secondary" onClick={clearFilters}>
            {t.common.clearFilters}
          </Button>
        </div>

        {isLoading ? <Loader label={t.companies.loadingLabel} /> : null}
        {error ? (
          <ErrorState
            message={getApiErrorMessage(error)}
            action={<Button onClick={() => refetch()}>{t.common.retry}</Button>}
          />
        ) : null}
        {!isLoading && !error && companies.length === 0 ? (
          <EmptyState
            title={t.companies.noFound}
            description={t.companies.noFoundDesc}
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
                  <p>{company.description || t.companies.noOverview}</p>
                  <dl>
                    <div>
                      <dt>{t.companyDetail.location}</dt>
                      <dd>
                        {[company.city, company.country]
                          .filter(Boolean)
                          .join(", ") || t.common.notSpecified}
                      </dd>
                    </div>
                    <div>
                      <dt>{t.companyDetail.industry}</dt>
                      <dd>{company.industry || t.common.notSpecified}</dd>
                    </div>
                    <div>
                      <dt>{t.companyDetail.sizeLabel}</dt>
                      <dd>{company.sizeRange || t.common.notSpecified}</dd>
                    </div>
                    <div>
                      <dt>{t.companyDetail.openRoles}</dt>
                      <dd>{company.openVacanciesCount}</dd>
                    </div>
                  </dl>
                </div>
                <div className={styles.cardActions}>
                  <Button href={`/companies/${company.id}`} size="sm">
                    {t.companyDetail.viewCompany}
                  </Button>
                  <Button
                    href={`/jobs?company_id=${company.id}`}
                    size="sm"
                    variant="secondary"
                  >
                    {t.companyDetail.openJobs}
                  </Button>
                </div>
              </article>
            ))}
          </div>
        ) : null}

        {data?.meta.nextOffset !== undefined || offset > 0 ? (
          <div
            className={styles.pagination}
            aria-label={t.companies.paginationLabel}
          >
            <Button
              type="button"
              variant="secondary"
              disabled={offset <= 0}
              onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}
            >
              {t.common.previous}
            </Button>
            <span>
              {t.common.page} {Math.floor(offset / PAGE_LIMIT) + 1}
            </span>
            <Button
              type="button"
              variant="secondary"
              disabled={data?.meta.nextOffset === undefined}
              onClick={() => setOffset(data?.meta.nextOffset ?? offset)}
            >
              {t.common.next}
            </Button>
          </div>
        ) : null}
      </section>
    </main>
  );
}
<article key={company.id} className={styles.card}>
  <CompanyLogo
    name={company.name}
    logoUrl={company.logoUrl}
    size="md"
    className={styles.logo}
  />
  <div className={styles.cardBody}>
    <h2>{company.name}</h2>
    <p>{company.description || t.companies.noOverview}</p>
    <dl>
      <div>
        <dt>{t.companyDetail.location}</dt>
        <dd>
          {[company.city, company.country]
            .filter(Boolean)
            .join(", ") || t.common.notSpecified}
        </dd>
      </div>
      <div>
        <dt>{t.companyDetail.industry}</dt>
        <dd>{company.industry || t.common.notSpecified}</dd>
      </div>
      <div>
        <dt>{t.companyDetail.sizeLabel}</dt>
        <dd>{company.sizeRange || t.common.notSpecified}</dd>
      </div>
      <div>
        <dt>{t.companyDetail.openRoles}</dt>
        <dd>{company.openVacanciesCount}</dd>
      </div>
    </dl>
  </div>
  <div className={styles.cardActions}>
    <Button href={`/companies/${company.id}`} size="sm">
      {t.companyDetail.viewCompany}
    </Button>
    <Button
      href={`/jobs?company_id=${company.id}`}
      size="sm"
      variant="secondary"
    >
      {t.companyDetail.openJobs}
    </Button>
  </div>
</article>
						))}
					</div >
				) : null}

{
  data?.meta.nextOffset !== undefined || offset > 0 ? (
    <div
      className={styles.pagination}
      aria-label={t.companies.paginationLabel}
    >
      <Button
        type="button"
        variant="secondary"
        disabled={offset <= 0}
        onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}
      >
        {t.common.previous}
      </Button>
      <span>
        {t.common.page} {Math.floor(offset / PAGE_LIMIT) + 1}
      </span>
      <Button
        type="button"
        variant="secondary"
        disabled={data?.meta.nextOffset === undefined}
        onClick={() => setOffset(data?.meta.nextOffset ?? offset)}
      >
        {t.common.next}
      </Button>
    </div>
  ) : null
}
			</section >
		</main >
	);
}
<article key={company.id} className={styles.card}>
  <CompanyLogo
    name={company.name}
    logoUrl={company.logoUrl}
    size="md"
    className={styles.logo}
  />
  <div className={styles.cardBody}>
    <h2>{company.name}</h2>
    <p>{company.description || t.companies.noOverview}</p>
    <dl>
      <div>
        <dt>{t.companyDetail.location}</dt>
        <dd>
          {[company.city, company.country]
            .filter(Boolean)
            .join(", ") || t.common.notSpecified}
        </dd>
      </div>
      <div>
        <dt>{t.companyDetail.industry}</dt>
        <dd>{company.industry || t.common.notSpecified}</dd>
      </div>
      <div>
        <dt>{t.companyDetail.sizeLabel}</dt>
        <dd>{company.sizeRange || t.common.notSpecified}</dd>
      </div>
      <div>
        <dt>{t.companyDetail.openRoles}</dt>
        <dd>{company.openVacanciesCount}</dd>
      </div>
    </dl>
  </div>
  <div className={styles.cardActions}>
    <Button href={`/companies/${company.id}`} size="sm">
      {t.companyDetail.viewCompany}
    </Button>
    <Button
      href={`/jobs?company_id=${company.id}`}
      size="sm"
      variant="secondary"
    >
      {t.companyDetail.openJobs}
    </Button>
  </div>
</article>
						))}
					</div >
				) : null}

{
  data?.meta.nextOffset !== undefined || offset > 0 ? (
    <div
      className={styles.pagination}
      aria-label={t.companies.paginationLabel}
    >
      <Button
        type="button"
        variant="secondary"
        disabled={offset <= 0}
        onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}
      >
        {t.common.previous}
      </Button>
      <span>
        {t.common.page} {Math.floor(offset / PAGE_LIMIT) + 1}
      </span>
      <Button
        type="button"
        variant="secondary"
        disabled={data?.meta.nextOffset === undefined}
        onClick={() => setOffset(data?.meta.nextOffset ?? offset)}
      >
        {t.common.next}
      </Button>
    </div>
  ) : null
}
			</section >
		</main >
	);
}
