"use client";

import Image from "next/image";
import { useRouter, useSearchParams } from "next/navigation";
import { useMemo } from "react";

import { useListVacanciesQuery } from "@/entities/vacancy/api/vacanciesApi";
import type { VacancyListQuery } from "@/entities/vacancy/model/types";
import { JobCard } from "@/entities/vacancy/ui";
import {
  JobFilters,
  defaultJobFilters,
  isEmploymentType,
  isSeniorityLevel,
  isVacancyCategory,
  isVacancySort,
  isWorkplaceType,
  type JobFiltersValue
} from "@/features/job-search";
import { getApiErrorMessage } from "@/shared/api/error";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { text } from "@/shared/text";
import { Badge, Button, EmptyState, ErrorState, SearchBar, Select, Skeleton } from "@/shared/ui";

import styles from "./JobsPage.module.scss";

const PAGE_LIMIT = 20;

const categoryLabels: Record<string, string> = {
  engineering: "Engineering",
  design: "Design",
  product: "Product",
  data: "Data",
  marketing: "Marketing",
  sales: "Sales",
  customer_success: "Customer Success",
  operations: "Operations",
  other: "Other"
};

type QueryReader = {
  get: (name: string) => string | null;
  toString: () => string;
};

function positiveNumber(value: string | null): number | undefined {
  if (!value) {
    return undefined;
  }

  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed >= 0 ? parsed : undefined;
}

function readQuery(searchParams: QueryReader): VacancyListQuery {
  const seniority = searchParams.get("seniority_level");
  const sort = searchParams.get("sort");
  const workplace = searchParams.get("workplace_type");
  const employment = searchParams.get("employment_type");
  const category = searchParams.get("category");

  return {
    q: searchParams.get("q") ?? undefined,
    city: searchParams.get("city") ?? undefined,
    country: searchParams.get("country") ?? undefined,
    workplace_type: isWorkplaceType(workplace) ? workplace : undefined,
    employment_type: isEmploymentType(employment) ? employment : undefined,
    seniority_level: isSeniorityLevel(seniority) ? seniority : undefined,
    salary_min: positiveNumber(searchParams.get("salary_min")),
    salary_max: positiveNumber(searchParams.get("salary_max")),
    company_id: searchParams.get("company_id") ?? undefined,
    category: isVacancyCategory(category) ? category : undefined,
    sort: isVacancySort(sort) ? sort : "relevance",
    limit: PAGE_LIMIT,
    offset: positiveNumber(searchParams.get("offset")) ?? 0
  };
}

function toFiltersValue(query: VacancyListQuery): JobFiltersValue {
  return {
    q: query.q ?? "",
    city: query.city ?? "",
    country: query.country ?? "",
    employment_type: query.employment_type ?? "",
    workplace_type: query.workplace_type ?? "",
    seniority_level: query.seniority_level ?? "",
    category: query.category ?? "",
    salary_min: query.salary_min?.toString() ?? "",
    salary_max: query.salary_max?.toString() ?? "",
    sort: query.sort ?? defaultJobFilters.sort
  };
}

function countActiveFilters(value: JobFiltersValue): number {
  return Object.entries(value).filter(([key, val]) => key !== "sort" && String(val).trim() !== "").length;
}

export function JobsPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const activeSearchParams = useMemo(() => searchParams ?? new URLSearchParams(), [searchParams]);
  const query = useMemo(() => readQuery(activeSearchParams), [activeSearchParams]);
  const filtersValue = useMemo(() => toFiltersValue(query), [query]);
  const { data, isLoading, error, refetch } = useListVacanciesQuery(query);

  function updateParams(values: Record<string, string | number | undefined>) {
    const params = new URLSearchParams(activeSearchParams.toString());
    Object.entries(values).forEach(([key, value]) => {
      if (value === undefined || value === "") {
        params.delete(key);
      } else {
        params.set(key, String(value));
      }
    });
    params.delete("offset");
    const queryString = params.toString();
    router.push(queryString ? `/jobs?${queryString}` : "/jobs");
  }

  function applyFilters(value: JobFiltersValue) {
    updateParams({
      q: value.q,
      city: value.city,
      country: value.country,
      employment_type: value.employment_type,
      workplace_type: value.workplace_type,
      seniority_level: value.seniority_level,
      category: value.category,
      salary_min: value.salary_min,
      salary_max: value.salary_max,
      sort: value.sort
    });
  }

  const resultCount = data?.meta.total ?? data?.meta.returned ?? 0;
  const activeSalary = query.salary_min ? `$${Math.round(query.salary_min / 1000)}k+` : "$120k+";
  const activeFilterCount = countActiveFilters(filtersValue) + (query.company_id ? 1 : 0);
  const scopedFilters = [
    query.category ? `Category: ${categoryLabels[query.category] ?? query.category}` : "",
    query.company_id ? "Company-specific jobs" : ""
  ].filter(Boolean);

  return (
    <div className={styles.page}>
      <div className={`container ${styles.searchPanel}`}>
        <div className={styles.searchContent}>
          <div className={styles.searchIntro}>
            <Badge tone="primary">{text.jobs.badge}</Badge>
            <div>
              <h1>{text.jobs.searchTitle}</h1>
              <p>{text.jobs.searchDesc}</p>
            </div>
          </div>
          <SearchBar
            key={activeSearchParams.toString()}
            initialValue={{ q: query.q ?? "", city: query.city ?? "" }}
            onSubmit={(value) => updateParams({ q: value.q, city: value.city })}
          />
          <div className={styles.quickChips} aria-label="Quick filters">
            <button
              type="button"
              className={query.workplace_type === "remote" ? styles.activeChip : undefined}
              onClick={() => updateParams({ workplace_type: query.workplace_type === "remote" ? undefined : "remote" })}
            >
              {text.jobs.remote}
            </button>
            <button
              type="button"
              className={query.category === "engineering" ? styles.activeChip : undefined}
              onClick={() => updateParams({ category: query.category === "engineering" ? undefined : "engineering" })}
            >
              {text.jobs.engineering}
            </button>
            <button
              type="button"
              className={query.employment_type === "full_time" ? styles.activeChip : undefined}
              onClick={() => updateParams({ employment_type: query.employment_type === "full_time" ? undefined : "full_time" })}
            >
              {text.jobs.fullTime}
            </button>
            <button
              type="button"
              className={query.salary_min ? styles.activeChip : undefined}
              onClick={() => updateParams({ salary_min: query.salary_min ? undefined : 120000 })}
            >
              {activeSalary}
            </button>
          </div>
        </div>
        <div className={styles.searchVisual} aria-hidden="true">
          <Image
            src={designAssets.platformHero}
            alt=""
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            className={styles.searchImage}
          />
        </div>
      </div>

      <section className={`container ${styles.layout}`}>
        <JobFilters
          key={activeSearchParams.toString()}
          value={filtersValue}
          resultSummary={`${resultCount || 0} ${text.jobs.roles}`}
          activeFilterCount={activeFilterCount}
          onApply={applyFilters}
          onReset={() => router.push("/jobs")}
        />

        <section className={styles.results} aria-live="polite">
          <div className={styles.resultsToolbar}>
            <div>
              <p>
                {text.jobs.showing} {data?.items.length ? `1-${data.items.length}` : "0"} {text.jobs.of} {resultCount || "many"} {text.jobs.roles}
              </p>
              {scopedFilters.length > 0 ? (
                <div className={styles.scopeChips} aria-label="Active URL filters">
                  {scopedFilters.map((filter) => <span key={filter}>{filter}</span>)}
                </div>
              ) : null}
            </div>
            <Select
              aria-label={text.jobs.sortLabel}
              name="sort"
              value={query.sort ?? "relevance"}
              onChange={(event) => updateParams({ sort: event.target.value })}
              options={[
                { value: "relevance", label: text.jobs.sortRelevance },
                { value: "newest", label: text.jobs.sortNewest },
                { value: "salary_asc", label: text.jobs.sortSalaryAsc },
                { value: "salary_desc", label: text.jobs.sortSalaryDesc }
              ]}
            />
          </div>

          {isLoading ? (
            <div className={styles.cards}>
              <Skeleton rows={4} />
              <Skeleton rows={4} />
            </div>
          ) : null}

          {error ? (
            <ErrorState
              message={getApiErrorMessage(error)}
              action={
                <Button type="button" variant="secondary" onClick={() => refetch()}>
                  {text.common.retry}
                </Button>
              }
            />
          ) : null}

          {!isLoading && !error && data?.items.length === 0 ? (
            <EmptyState
              title={text.jobs.noJobsFound}
              description={text.jobs.noJobsFoundDesc}
              action={
                <Button type="button" variant="secondary" onClick={() => router.push("/jobs")}>
                  {text.jobs.resetSearch}
                </Button>
              }
            />
          ) : null}

          {data && data.items.length > 0 ? (
            <div className={styles.cards}>
              {data.items.map((vacancy) => (
                <JobCard key={vacancy.id} vacancy={vacancy} variant="list" />
              ))}
            </div>
          ) : null}

          {data && data.items.length > 0 ? (
            <div className={styles.pagination} aria-label="Jobs pagination">
              <Button
                type="button"
                variant="secondary"
                disabled={(query.offset ?? 0) <= 0}
                onClick={() => updateParams({ offset: Math.max(0, (query.offset ?? 0) - PAGE_LIMIT) })}
              >
                {text.jobs.previous}
              </Button>
              <Badge>Page {Math.floor((query.offset ?? 0) / PAGE_LIMIT) + 1}</Badge>
              <Button
                type="button"
                variant="secondary"
                disabled={data.meta.nextOffset === undefined}
                onClick={() => updateParams({ offset: data.meta.nextOffset })}
              >
                {text.jobs.next}
              </Button>
            </div>
          ) : null}
        </section>
      </section>
    </div>
  );
}
