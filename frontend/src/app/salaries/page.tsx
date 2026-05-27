"use client";

import Image from "next/image";
import { useMemo, useState } from "react";

import { useListSalaryInsightsQuery } from "@/entities/vacancy/api/vacanciesApi";
import type { SalaryInsightsQuery, SeniorityLevel, WorkplaceType } from "@/entities/vacancy/model/types";
import { useDebounce } from "@/shared/lib/useDebounce";
import { getApiErrorMessage } from "@/shared/api/error";
import { designAssets, wideIllustrationSize } from "@/shared/config/designAssets";
import { Button, EmptyState, ErrorState, Loader } from "@/shared/ui";

import styles from "./SalariesPage.module.scss";

const PAGE_LIMIT = 20;

const levels: Array<{ value: SeniorityLevel; label: string }> = [
  { value: "junior", label: "Junior" },
  { value: "mid", label: "Mid-level" },
  { value: "senior", label: "Senior" },
  { value: "lead", label: "Lead" },
  { value: "staff", label: "Staff" }
];

const workplaces: Array<{ value: WorkplaceType; label: string }> = [
  { value: "remote", label: "Remote" },
  { value: "hybrid", label: "Hybrid" },
  { value: "on_site", label: "On-site" }
];

function money(value: number, currency: string): string {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: currency || "USD",
    maximumFractionDigits: 0
  }).format(value);
}

function buildJobsLink(item: { roleTitle: string; city: string; country: string; seniorityLevel: string; workplaceType: string }): string {
  const params = new URLSearchParams();
  params.set("q", item.roleTitle);
  if (item.city) params.set("city", item.city);
  if (item.country) params.set("country", item.country);
  if (item.seniorityLevel) params.set("seniority_level", item.seniorityLevel);
  if (item.workplaceType) params.set("workplace_type", item.workplaceType);
  return `/jobs?${params.toString()}`;
}

export default function SalariesPage() {
  const [keyword, setKeyword] = useState("");
  const [location, setLocation] = useState("");
  const [level, setLevel] = useState("");
  const [workplace, setWorkplace] = useState("");
  const [offset, setOffset] = useState(0);

  const debouncedKeyword = useDebounce(keyword, 350);
  const debouncedLocation = useDebounce(location, 350);

  const query = useMemo<SalaryInsightsQuery>(() => ({
    q: debouncedKeyword.trim() || undefined,
    location: debouncedLocation.trim() || undefined,
    level: level ? level as SeniorityLevel : undefined,
    workplace: workplace ? workplace as WorkplaceType : undefined,
    limit: PAGE_LIMIT,
    offset
  }), [debouncedKeyword, debouncedLocation, level, workplace, offset]);

  const { data, isLoading, isFetching, error, refetch } = useListSalaryInsightsQuery(query);
  const insights = data?.items ?? [];

  function clearFilters() {
    setKeyword("");
    setLocation("");
    setLevel("");
    setWorkplace("");
    setOffset(0);
  }

  function handleSelectChange(setter: (v: string) => void) {
    return (event: React.ChangeEvent<HTMLSelectElement>) => {
      setter(event.target.value);
      setOffset(0);
    };
  }

  return (
    <main className={styles.page}>
      <section className={`container ${styles.hero}`}>
        <div>
          <p className={styles.eyebrow}>Salary guide</p>
          <h1>Compare compensation using published vacancy data.</h1>
          <p>Use salary ranges, seniority, location, and workplace filters to decide which roles are worth your time.</p>
        </div>
        <div className={styles.heroArtwork}>
          <Image
            src={designAssets.salaryAnalytics}
            alt="Salary analytics dashboard illustration"
            width={wideIllustrationSize.width}
            height={wideIllustrationSize.height}
            className={styles.heroImage}
          />
          <div className={styles.heroPanel}>
            <span>Benchmarks shown</span>
            <strong>{insights.length}{data?.meta.nextOffset !== undefined ? "+" : ""}</strong>
            <p>{isFetching ? "Refreshing salary data" : "Matching your current filters"}</p>
          </div>
        </div>
      </section>

      <section className={`container ${styles.filters}`} aria-label="Salary filters">
        <input value={keyword} onChange={(event) => { setKeyword(event.target.value); setOffset(0); }} placeholder="Job title or keyword" />
        <input value={location} onChange={(event) => { setLocation(event.target.value); setOffset(0); }} placeholder="Location" />
        <select value={level} onChange={handleSelectChange(setLevel)} aria-label="Seniority level">
          <option value="">Any level</option>
          {levels.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
        </select>
        <select value={workplace} onChange={handleSelectChange(setWorkplace)} aria-label="Workplace type">
          <option value="">Any workplace</option>
          {workplaces.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
        </select>
      </section>

      <section className={`container ${styles.results}`} aria-live="polite">
        <div className={styles.toolbar}>
          <p>{isFetching ? "Loading salary data..." : `${insights.length} salary benchmark${insights.length === 1 ? "" : "s"}`}</p>
          <Button type="button" variant="secondary" onClick={clearFilters}>
            Clear filters
          </Button>
        </div>

        {isLoading ? <Loader label="Loading salary data" /> : null}
        {error ? <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>Retry</Button>} /> : null}
        {!isLoading && !error && insights.length === 0 ? (
          <EmptyState
            title="No salary data found"
            description="Salary insights appear once published vacancies include both minimum and maximum salary values."
          />
        ) : null}

        {insights.length > 0 ? (
          <div className={`${styles.grid} ${isFetching ? styles.faded : ""}`}>
            {insights.map((item) => (
              <article key={`${item.roleTitle}-${item.city}-${item.country}-${item.seniorityLevel}-${item.workplaceType}`} className={styles.card}>
                <div className={styles.cardHeader}>
                  <div>
                    <h2>{item.roleTitle}</h2>
                    <p>{item.location || "Any location"} · {item.seniorityLevel || "Any level"} · {item.workplaceType || "Any workplace"}</p>
                  </div>
                  <strong>{item.jobCount} job{item.jobCount === 1 ? "" : "s"}</strong>
                </div>
                <div className={styles.salaryRange}>
                  <span>{money(item.lowestMin, item.currency)}</span>
                  <span>{money(item.highestMax, item.currency)}</span>
                </div>
                <div className={styles.rangeBar} aria-hidden="true">
                  <span />
                </div>
                <dl>
                  <div><dt>Observed range</dt><dd>{money(item.lowestMin, item.currency)} – {money(item.highestMax, item.currency)}</dd></div>
                  <div><dt>Average range</dt><dd>{money(item.averageMin, item.currency)} – {money(item.averageMax, item.currency)}</dd></div>
                </dl>
                <Button
                  href={buildJobsLink(item)}
                  variant="secondary"
                >
                  View matching jobs
                </Button>
              </article>
            ))}
          </div>
        ) : null}

        {(data?.meta.nextOffset !== undefined || offset > 0) ? (
          <div className={styles.pagination} aria-label="Salaries pagination">
            <Button type="button" variant="secondary" disabled={offset <= 0} onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}>
              Previous
            </Button>
            <span>Page {Math.floor(offset / PAGE_LIMIT) + 1}</span>
            <Button type="button" variant="secondary" disabled={data?.meta.nextOffset === undefined} onClick={() => setOffset(data?.meta.nextOffset ?? offset)}>
              Next
            </Button>
          </div>
        ) : null}
      </section>
    </main>
  );
}
