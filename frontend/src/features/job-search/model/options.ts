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
  { value: "full_time", label: "Full-time" },
  { value: "part_time", label: "Part-time" },
  { value: "contract", label: "Contract" },
  { value: "internship", label: "Internship" }
] satisfies Array<{ value: EmploymentType; label: string }>;

export const workplaceOptions = [
  { value: "remote", label: "Remote" },
  { value: "hybrid", label: "Hybrid" },
  { value: "on_site", label: "On-site" }
] satisfies Array<{ value: WorkplaceType; label: string }>;

export const seniorityOptions = [
  { value: "junior", label: "Junior" },
  { value: "mid", label: "Mid" },
  { value: "senior", label: "Senior" },
  { value: "lead", label: "Lead" },
  { value: "staff", label: "Staff" }
] satisfies Array<{ value: SeniorityLevel; label: string }>;

export const categoryOptions = [
  { value: "engineering", label: "Engineering" },
  { value: "design", label: "Design" },
  { value: "product", label: "Product" },
  { value: "data", label: "Data" },
  { value: "marketing", label: "Marketing" },
  { value: "sales", label: "Sales" },
  { value: "customer_success", label: "Customer Success" },
  { value: "operations", label: "Operations" },
  { value: "other", label: "Other" }
] satisfies Array<{ value: VacancyCategoryKey; label: string }>;

export const sortOptions = [
  { value: "newest", label: "Newest" },
  { value: "salary_asc", label: "Salary ascending" },
  { value: "salary_desc", label: "Salary descending" },
  { value: "relevance", label: "Relevance" }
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
