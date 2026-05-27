import {
  employmentTypes,
  seniorityLevels,
  vacancyCategories,
  vacancySorts,
  workplaceTypes,
  type EmploymentType,
  type SeniorityLevel,
  type VacancyCategoryKey,
  type VacancySort,
  type WorkplaceType
} from "@/entities/vacancy/model/types";

import type { JobFiltersValue } from "./types";

export const defaultJobFilters: JobFiltersValue = {
  q: "",
  city: "",
  country: "",
  employment_type: "",
  workplace_type: "",
  seniority_level: "",
  category: "",
  salary_min: "",
  salary_max: "",
  sort: "newest"
};

export const employmentOptions = [
  { value: "full_time", label: "Повна зайнятість" },
  { value: "part_time", label: "Часткова зайнятість" },
  { value: "contract", label: "Контракт" },
  { value: "internship", label: "Стажування" }
] satisfies Array<{ value: EmploymentType; label: string }>;

export const workplaceOptions = [
  { value: "remote", label: "Віддалено" },
  { value: "hybrid", label: "Гібридно" },
  { value: "on_site", label: "В офісі" }
] satisfies Array<{ value: WorkplaceType; label: string }>;

export const seniorityOptions = [
  { value: "junior", label: "Junior" },
  { value: "mid", label: "Middle" },
  { value: "senior", label: "Senior" },
  { value: "lead", label: "Lead" },
  { value: "staff", label: "Staff" }
] satisfies Array<{ value: SeniorityLevel; label: string }>;

export const categoryOptions = [
  { value: "engineering", label: "Розробка" },
  { value: "design", label: "Дизайн" },
  { value: "product", label: "Продукт" },
  { value: "data", label: "Дані" },
  { value: "marketing", label: "Маркетинг" },
  { value: "sales", label: "Продажі" },
  { value: "customer_success", label: "Customer Success" },
  { value: "operations", label: "Операції" },
  { value: "other", label: "Інше" }
] satisfies Array<{ value: VacancyCategoryKey; label: string }>;

export const sortOptions = [
  { value: "newest", label: "Найновіші" },
  { value: "salary_asc", label: "Зарплата за зростанням" },
  { value: "salary_desc", label: "Зарплата за спаданням" },
  { value: "relevance", label: "Найбільш релевантні" }
] satisfies Array<{ value: VacancySort; label: string }>;

export function isEmploymentType(value: string | null): value is EmploymentType {
  return employmentTypes.includes(value as EmploymentType);
}

export function isWorkplaceType(value: string | null): value is WorkplaceType {
  return workplaceTypes.includes(value as WorkplaceType);
}

export function isSeniorityLevel(value: string | null): value is SeniorityLevel {
  return seniorityLevels.includes(value as SeniorityLevel);
}

export function isVacancyCategory(value: string | null): value is VacancyCategoryKey {
  return vacancyCategories.includes(value as VacancyCategoryKey);
}

export function isVacancySort(value: string | null): value is VacancySort {
  return vacancySorts.includes(value as VacancySort);
}
