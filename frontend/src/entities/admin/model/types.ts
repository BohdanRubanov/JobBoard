export type AdminOverview = {
  total_users: number;
  total_candidates: number;
  total_recruiters: number;
  total_companies: number;
  published_vacancies: number;
  draft_vacancies: number;
  archived_vacancies: number;
  total_applications: number;
  new_users_this_week: number;
  new_apps_this_week: number;
};

export type AdminUserSummary = {
  id: string;
  email: string;
  role: string;
  status: string;
  last_login_at?: string;
  created_at: string;
};

export type AdminUserDetail = {
  id: string;
  email: string;
  role: string;
  status: string;
  avatar_url?: string;
  email_verified_at?: string;
  last_login_at?: string;
  created_at: string;
  updated_at: string;
  sessions_count: number;
  first_name?: string;
  last_name?: string;
  title?: string;
};

export type AdminCandidateSummary = {
  user_id: string;
  email: string;
  first_name: string;
  last_name: string;
  status: string;
  current_title: string;
  city: string;
  country: string;
  skills_count: number;
  applications_count: number;
  has_resume: boolean;
  created_at: string;
};

export type AdminRecruiterSummary = {
  user_id: string;
  email: string;
  first_name: string;
  last_name: string;
  status: string;
  company_id?: string;
  company_name: string;
  vacancies_count: number;
  applications_count: number;
  created_at: string;
};

export type AdminCompanySummary = {
  id: string;
  name: string;
  slug: string;
  logo_url?: string;
  industry: string;
  city: string;
  country: string;
  size_range: string;
  status: string;
  vacancies_count: number;
  recruiters_count: number;
  created_at: string;
};

export type AdminCompanyDetail = {
  id: string;
  name: string;
  slug: string;
  logo_url?: string;
  description: string;
  website_url: string;
  industry: string;
  city: string;
  country: string;
  size_range: string;
  status: string;
  vacancies_count: number;
  recruiters_count: number;
  created_at: string;
  updated_at: string;
};

export type AdminVacancySummary = {
  id: string;
  title: string;
  company_id: string;
  company_name: string;
  company_logo_url?: string;
  status: string;
  employment_type: string;
  workplace_type: string;
  seniority_level: string;
  city: string;
  country: string;
  salary_min?: number;
  salary_max?: number;
  salary_currency: string;
  applications_count: number;
  created_at: string;
  published_at?: string;
};

export type AdminApplicationSummary = {
  id: string;
  vacancy_id: string;
  vacancy_title: string;
  company_id: string;
  company_name: string;
  company_logo_url?: string;
  candidate_user_id: string;
  candidate_email: string;
  candidate_name: string;
  stage: string;
  status: string;
  applied_at: string;
  updated_at: string;
};

export type AdminApplicationDetail = {
  id: string;
  vacancy_id: string;
  vacancy_title: string;
  company_id: string;
  company_name: string;
  company_logo_url?: string;
  candidate_user_id: string;
  candidate_email: string;
  candidate_name: string;
  cover_letter: string;
  stage: string;
  status: string;
  applied_at: string;
  reviewed_at?: string;
  updated_at: string;
};

export type AdminTopCompany = {
  id: string;
  name: string;
  vacancy_count: number;
};

export type AdminDailyCount = {
  date: string;
  count: number;
};

export type AdminAnalytics = {
  total_users: number;
  total_candidates: number;
  total_recruiters: number;
  total_companies: number;
  total_vacancies: number;
  published_vacancies: number;
  draft_vacancies: number;
  archived_vacancies: number;
  closed_vacancies: number;
  total_applications: number;
  apps_by_stage: Record<string, number>;
  top_companies_by_vacancies: AdminTopCompany[];
  new_users_last_7_days: AdminDailyCount[];
  new_vacancies_last_7_days: AdminDailyCount[];
};

export type AdminListMeta = {
  total: number;
  limit: number;
  offset: number;
  next_offset?: number;
};

export type AdminListParams = {
  q?: string;
  role?: string;
  status?: string;
  limit?: number;
  offset?: number;
};

export type AdminVacancyListParams = {
  q?: string;
  status?: string;
  company_id?: string;
  employment_type?: string;
  workplace_type?: string;
  seniority_level?: string;
  limit?: number;
  offset?: number;
};

export type AdminApplicationListParams = {
  vacancy_id?: string;
  company_id?: string;
  candidate_id?: string;
  stage?: string;
  status?: string;
  limit?: number;
  offset?: number;
};
