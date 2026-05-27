"use client";

import { useState, type FormEvent } from "react";

import { text } from "@/shared/text";
import { Button } from "@/shared/ui/Button";
import { Input } from "@/shared/ui/Input";

import styles from "./SearchBar.module.scss";

export type SearchBarValue = {
  q: string;
  city: string;
};

export type SearchBarProps = {
  initialValue?: Partial<SearchBarValue>;
  onSubmit: (value: SearchBarValue) => void;
  loading?: boolean;
  className?: string;
};

export function SearchBar({ initialValue, onSubmit, loading = false, className }: SearchBarProps) {
  const [q, setQ] = useState(initialValue?.q ?? "");
  const [city, setCity] = useState(initialValue?.city ?? "");

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onSubmit({ q: q.trim(), city: city.trim() });
  }

  return (
    <form className={`${styles.search} ${className ?? ""}`} onSubmit={handleSubmit}>
      <Input
        label={text.jobFilters.keyword}
        aria-label={text.jobs.searchTitle}
        name="q"
        placeholder={text.jobFilters.keywordPlaceholder}
        value={q}
        onChange={(event) => setQ(event.target.value)}
      />
      <Input
        label={text.jobFilters.city}
        aria-label={text.jobFilters.city}
        name="city"
        placeholder={text.jobFilters.city}
        value={city}
        onChange={(event) => setCity(event.target.value)}
      />
      <Button type="submit" size="lg" loading={loading}>
        Пошук вакансій
      </Button>
    </form>
  );
}
