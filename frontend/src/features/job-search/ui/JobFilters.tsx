"use client";

import { useState, type ChangeEvent, type FormEvent } from "react";

import { text } from "@/shared/text";
import { Button, Input, Select } from "@/shared/ui";

import {
  employmentOptions,
  categoryOptions,
  seniorityOptions,
  sortOptions,
  workplaceOptions
} from "../model/options";
import type { JobFiltersValue } from "../model/types";

import styles from "./JobFilters.module.scss";

type JobFiltersProps = {
  value: JobFiltersValue;
  resultSummary: string;
  activeFilterCount: number;
  onApply: (value: JobFiltersValue) => void;
  onReset: () => void;
};

function normalizeNumberInput(value: string): string {
  if (!value) {
    return "";
  }

  return value.replace(/[^\d]/g, "");
}

export function JobFilters({ value, resultSummary, activeFilterCount, onApply, onReset }: JobFiltersProps) {
  const [draft, setDraft] = useState(value);
  const [open, setOpen] = useState(false);
  const [salaryError, setSalaryError] = useState("");

  function updateField<K extends keyof JobFiltersValue>(key: K, nextValue: JobFiltersValue[K]) {
    setDraft((current) => ({ ...current, [key]: nextValue }));
    if (key === "salary_min" || key === "salary_max") {
      setSalaryError("");
    }
  }

  function handleSalaryChange(key: "salary_min" | "salary_max") {
    return (event: ChangeEvent<HTMLInputElement>) => {
      updateField(key, normalizeNumberInput(event.target.value));
    };
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const min = draft.salary_min ? Number(draft.salary_min) : undefined;
    const max = draft.salary_max ? Number(draft.salary_max) : undefined;

    if (min !== undefined && max !== undefined && min > max) {
      setSalaryError(text.jobFilters.salaryError);
      return;
    }

    onApply(draft);
    setOpen(false);
  }

  function handleReset() {
    setDraft(value);
    setSalaryError("");
    onReset();
    setOpen(false);
  }

  return (
    <aside className={styles.wrapper} aria-label={text.jobFilters.filters}>
      <div className={styles.summary}>
        <div>
          <span>{text.jobFilters.results}</span>
          <strong>{resultSummary}</strong>
        </div>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          className={styles.mobileToggle}
          onClick={() => setOpen((current) => !current)}
          aria-expanded={open}
          aria-controls="job-filter-panel"
        >
          {text.jobFilters.filters}{activeFilterCount ? ` (${activeFilterCount})` : ""}
        </Button>
      </div>

      <form id="job-filter-panel" className={`${styles.panel} ${open ? styles.panelOpen : ""}`} onSubmit={handleSubmit}>
        <div className={styles.panelHeader}>
          <h2>{text.jobFilters.refineJobs}</h2>
          {activeFilterCount ? (
            <span>{activeFilterCount} {text.jobFilters.active}</span>
          ) : (
            <span>{text.jobFilters.noActiveFilters}</span>
          )}
        </div>

        <Input
          label={text.jobFilters.keyword}
          name="q"
          placeholder={text.jobFilters.keywordPlaceholder}
          value={draft.q}
          onChange={(event) => updateField("q", event.target.value)}
        />
        <Input
          label={text.jobFilters.city}
          name="city"
          placeholder="Київ"
          value={draft.city}
          onChange={(event) => updateField("city", event.target.value)}
        />
        <Input
          label={text.jobFilters.country}
          name="country"
          placeholder="Україна"
          value={draft.country}
          onChange={(event) => updateField("country", event.target.value)}
        />

        <Select
          label={text.jobFilters.employment}
          name="employment_type"
          placeholder={text.common.any}
          value={draft.employment_type}
          onChange={(event) => updateField("employment_type", event.target.value as JobFiltersValue["employment_type"])}
          options={employmentOptions}
        />
        <Select
          label={text.jobFilters.workplace}
          name="workplace_type"
          placeholder={text.common.any}
          value={draft.workplace_type}
          onChange={(event) => updateField("workplace_type", event.target.value as JobFiltersValue["workplace_type"])}
          options={workplaceOptions}
        />
        <Select
          label={text.jobFilters.seniority}
          name="seniority_level"
          placeholder={text.common.any}
          value={draft.seniority_level}
          onChange={(event) => updateField("seniority_level", event.target.value as JobFiltersValue["seniority_level"])}
          options={seniorityOptions}
        />
        <Select
          label={text.jobFilters.category}
          name="category"
          placeholder={text.common.any}
          value={draft.category}
          onChange={(event) => updateField("category", event.target.value as JobFiltersValue["category"])}
          options={categoryOptions}
        />

        <div className={styles.salaryGrid}>
          <Input
            label={text.jobFilters.salaryMin}
            name="salary_min"
            inputMode="numeric"
            placeholder="50000"
            value={draft.salary_min}
            onChange={handleSalaryChange("salary_min")}
            error={salaryError}
          />
          <Input
            label={text.jobFilters.salaryMax}
            name="salary_max"
            inputMode="numeric"
            placeholder="120000"
            value={draft.salary_max}
            onChange={handleSalaryChange("salary_max")}
          />
        </div>

        <Select
          label={text.jobFilters.sort}
          name="sort"
          value={draft.sort}
          onChange={(event) => updateField("sort", event.target.value as JobFiltersValue["sort"])}
          options={sortOptions}
        />

        <div className={styles.actions}>
          <Button type="submit" fullWidth>
            {text.jobFilters.applyFilters}
          </Button>
          <Button type="button" variant="secondary" fullWidth onClick={handleReset}>
            {text.jobFilters.reset}
          </Button>
        </div>
      </form>
    </aside>
  );
}
