import type { Vacancy } from "./types";

export function formatVacancyEnum(value: string): string {
  return value
    ? value
        .replaceAll("_", " ")
        .replace(/\b\w/g, (letter) => letter.toUpperCase())
    : "Flexible";
}

export function formatVacancySalary(vacancy: Pick<Vacancy, "salaryMin" | "salaryMax" | "salaryCurrency">): string | null {
  const currency = vacancy.salaryCurrency || "USD";

  if (vacancy.salaryMin && vacancy.salaryMax) {
    return `${vacancy.salaryMin.toLocaleString()}-${vacancy.salaryMax.toLocaleString()} ${currency}`;
  }

  if (vacancy.salaryMin) {
    return `From ${vacancy.salaryMin.toLocaleString()} ${currency}`;
  }

  if (vacancy.salaryMax) {
    return `Up to ${vacancy.salaryMax.toLocaleString()} ${currency}`;
  }

  return null;
}

export function formatVacancyLocation(vacancy: Pick<Vacancy, "city" | "country" | "workplaceType">): string {
  const location = [vacancy.city, vacancy.country].filter(Boolean).join(", ");

  if (location) {
    return location;
  }

  return vacancy.workplaceType === "remote" ? "Remote" : "Remote / flexible";
}

export function formatPublishedDate(value?: string): string {
  if (!value) {
    return "Recently published";
  }

  const date = new Date(value);

  if (Number.isNaN(date.getTime())) {
    return "Recently published";
  }

  return new Intl.DateTimeFormat("en", {
    month: "short",
    day: "numeric",
    year: "numeric"
  }).format(date);
}

export function trimText(value: string | undefined, maxLength: number): string {
  if (!value) {
    return "";
  }

  const normalized = value.replace(/\s+/g, " ").trim();

  if (normalized.length <= maxLength) {
    return normalized;
  }

  return `${normalized.slice(0, maxLength - 3).trimEnd()}...`;
}
