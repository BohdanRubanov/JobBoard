import type {
  EmploymentType,
  SeniorityLevel,
  VacancyCategoryKey,
  VacancySort,
  WorkplaceType
} from "@/entities/vacancy/model/types";

export type JobFiltersValue = {
  q: string;
  city: string;
  country: string;
  employment_type: EmploymentType | "";
  workplace_type: WorkplaceType | "";
  seniority_level: SeniorityLevel | "";
  category: VacancyCategoryKey | "";
  salary_min: string;
  salary_max: string;
  sort: VacancySort;
};
