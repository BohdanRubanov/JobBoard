"use client";

import { useState, type FormEvent } from "react";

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
        label="Keyword"
        aria-label="Search jobs"
        name="q"
        placeholder="Job title, skill, or company"
        value={q}
        onChange={(event) => setQ(event.target.value)}
      />
      <Input
        label="City"
        aria-label="City"
        name="city"
        placeholder="City"
        value={city}
        onChange={(event) => setCity(event.target.value)}
      />
      <Button type="submit" size="lg" loading={loading}>
        Search jobs
      </Button>
    </form>
  );
}
