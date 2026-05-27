import type { PaginationMeta } from "@/shared/types/api";

export type EmploymentType = "full_time" | "part_time" | "contract" | "internship";
export type WorkplaceType = "remote" | "hybrid" | "on_site";
export type SeniorityLevel = "junior" | "mid" | "senior" | "lead" | "staff";
export type VacancyStatus = "draft" | "published" | "closed" | "archived";
export type VacancySort = "newest" | "salary_asc" | "salary_desc" | "relevance";
export type RecruiterVacancySort = "newest" | "updated_desc" | "published_desc";
export type VacancyCategoryKey =
  | "engineering"
  | "design"
  | "product"
  | "data"
  | "marketing"
  | "sales"
  | "customer_success"
  | "operations"
  | "other";

export const employmentTypes = ["full_time", "part_time", "contract", "internship"] as const;
export const workplaceTypes = ["remote", "hybrid", "on_site"] as const;
export const seniorityLevels = ["junior", "mid", "senior", "lead", "staff"] as const;
export const vacancySorts = ["newest", "salary_asc", "salary_desc", "relevance"] as const;
export const vacancyCategories = [
  "engineering",
  "design",
  "product",
  "data",
  "marketing",
  "sales",
  "customer_success",
  "operations",
  "other"
] as const;

export type CompanySummary = {
  id: string;
  name: string;
  slug: string;
  city: string;
  country: string;
  logoUrl?: string;
};

export type CompanySummaryDto = {
  id: string;
  name: string;
  slug: string;
  city: string;
  country: string;
  logo_url?: string;
};

export type Vacancy = {
  id: string;
  title: string;
  slug: string;
  department: string;
  employmentType: EmploymentType | "";
  workplaceType: WorkplaceType | "";
  seniorityLevel: SeniorityLevel | "";
  city: string;
  country: string;
  salaryMin?: number;
  salaryMax?: number;
  salaryCurrency: string;
  status?: VacancyStatus;
  description?: string;
  requirements?: string;
  benefits?: string;
  createdAt: string;
  publishedAt?: string;
  updatedAt: string;
  company: CompanySummary;
  applicantCount?: number;
};

export type VacancyDto = {
  id: string;
  title: string;
  slug: string;
  department: string;
  employment_type: EmploymentType | "";
  workplace_type: WorkplaceType | "";
  seniority_level: SeniorityLevel | "";
  city: string;
  country: string;
  salary_min?: number;
  salary_max?: number;
  salary_currency: string;
  status?: VacancyStatus;
  description?: string;
  requirements?: string;
  benefits?: string;
  created_at: string;
  published_at?: string;
  updated_at: string;
  company: CompanySummaryDto;
  applicant_count?: number;
};

export type VacancyListQuery = {
  q?: string;
  city?: string;
  country?: string;
  employment_type?: EmploymentType;
  workplace_type?: WorkplaceType;
  seniority_level?: SeniorityLevel;
  salary_min?: number;
  salary_max?: number;
  company_id?: string;
  category?: VacancyCategoryKey;
  sort?: VacancySort;
  limit?: number;
  offset?: number;
  cursor?: string;
};

export type RecruiterVacancyListQuery = {
  status?: VacancyStatus;
  sort?: RecruiterVacancySort;
  limit?: number;
  offset?: number;
};

export type VacancyMutationRequest = {
  title?: string;
  department?: string;
  employment_type?: EmploymentType | "";
  workplace_type?: WorkplaceType | "";
  seniority_level?: SeniorityLevel | "";
  city?: string;
  country?: string;
  salary_min?: number;
  salary_max?: number;
  salary_currency?: string;
  description?: string;
  requirements?: string;
  benefits?: string;
};

export type VacancyListResult = {
  items: Vacancy[];
  meta: PaginationMeta;
};

export type SalaryInsight = {
  roleTitle: string;
  city: string;
  country: string;
  location: string;
  seniorityLevel: string;
  workplaceType: string;
  currency: string;
  averageMin: number;
  averageMax: number;
  lowestMin: number;
  highestMax: number;
  jobCount: number;
};

export type SalaryInsightDto = {
  role_title: string;
  city: string;
  country: string;
  location: string;
  seniority_level: string;
  workplace_type: string;
  currency: string;
  average_min: number;
  average_max: number;
  lowest_min: number;
  highest_max: number;
  job_count: number;
};

export type SalaryInsightsQuery = {
  q?: string;
  location?: string;
  level?: SeniorityLevel;
  workplace?: WorkplaceType;
  limit?: number;
  offset?: number;
};

export type SalaryInsightsResult = {
  items: SalaryInsight[];
  meta: PaginationMeta;
};

export type CategoryStat = {
  key: string;
  label: string;
  openCount: number;
};

export type CategoryStatDto = {
  key: string;
  label: string;
  open_count: number;
};

export type HomeStatsDto = {
  published_roles: number;
  companies_hiring: number;
  salary_benchmarks: number;
};

export type HomeStats = {
  publishedRoles: number;
  companiesHiring: number;
  salaryBenchmarks: number;
};

export type VacancyFilters = VacancyListQuery;
export type VacancyListResponse = VacancyListResult;
export type VacancyDetailResponse = Vacancy;

export function mapCompanySummary(dto: CompanySummaryDto): CompanySummary {
  return {
    id: dto.id,
    name: dto.name,
    slug: dto.slug,
    city: dto.city,
    country: dto.country,
    logoUrl: dto.logo_url || undefined
  };
}

export function mapVacancy(dto: VacancyDto): Vacancy {
  return {
    id: dto.id,
    title: dto.title,
    slug: dto.slug,
    department: dto.department,
    employmentType: dto.employment_type,
    workplaceType: dto.workplace_type,
    seniorityLevel: dto.seniority_level,
    city: dto.city,
    country: dto.country,
    salaryMin: dto.salary_min,
    salaryMax: dto.salary_max,
    salaryCurrency: dto.salary_currency,
    status: dto.status,
    description: dto.description,
    requirements: dto.requirements,
    benefits: dto.benefits,
    createdAt: dto.created_at,
    publishedAt: dto.published_at,
    updatedAt: dto.updated_at,
    company: mapCompanySummary(dto.company),
    applicantCount: dto.applicant_count
  };
}

export function mapSalaryInsight(dto: SalaryInsightDto): SalaryInsight {
  return {
    roleTitle: dto.role_title,
    city: dto.city,
    country: dto.country,
    location: dto.location,
    seniorityLevel: dto.seniority_level,
    workplaceType: dto.workplace_type,
    currency: dto.currency,
    averageMin: dto.average_min,
    averageMax: dto.average_max,
    lowestMin: dto.lowest_min,
    highestMax: dto.highest_max,
    jobCount: dto.job_count
  };
}
