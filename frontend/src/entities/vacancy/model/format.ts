import type { Vacancy } from "./types";

const enumLabels: Record<string, string> = {
  full_time: "Повна зайнятість",
  part_time: "Часткова зайнятість",
  contract: "Контракт",
  internship: "Стажування",
  remote: "Віддалено",
  hybrid: "Гібридно",
  on_site: "В офісі",
  junior: "Junior",
  mid: "Middle",
  senior: "Senior",
  lead: "Lead",
  staff: "Staff",
  engineering: "Розробка",
  design: "Дизайн",
  product: "Продукт",
  data: "Дані",
  marketing: "Маркетинг",
  sales: "Продажі",
  customer_success: "Customer Success",
  operations: "Операції",
  other: "Інше"
};

export function formatVacancyEnum(value: string): string {
  if (!value) {
    return "Гнучко";
  }

  return enumLabels[value] ?? value.replaceAll("_", " ");
}

export function formatVacancySalary(vacancy: Pick<Vacancy, "salaryMin" | "salaryMax" | "salaryCurrency">): string | null {
  const currency = vacancy.salaryCurrency || "USD";

  if (vacancy.salaryMin && vacancy.salaryMax) {
    return `${vacancy.salaryMin.toLocaleString("uk-UA")}-${vacancy.salaryMax.toLocaleString("uk-UA")} ${currency}`;
  }

  if (vacancy.salaryMin) {
    return `Від ${vacancy.salaryMin.toLocaleString("uk-UA")} ${currency}`;
  }

  if (vacancy.salaryMax) {
    return `До ${vacancy.salaryMax.toLocaleString("uk-UA")} ${currency}`;
  }

  return null;
}

export function formatVacancyLocation(vacancy: Pick<Vacancy, "city" | "country" | "workplaceType">): string {
  const location = [vacancy.city, vacancy.country].filter(Boolean).join(", ");

  if (location) {
    return location;
  }

  return vacancy.workplaceType === "remote" ? "Віддалено" : "Віддалено / гнучко";
}

export function formatPublishedDate(value?: string): string {
  if (!value) {
    return "Нещодавно опубліковано";
  }

  const date = new Date(value);

  if (Number.isNaN(date.getTime())) {
    return "Нещодавно опубліковано";
  }

  return new Intl.DateTimeFormat("uk-UA", {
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
