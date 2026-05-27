export type Company = {
  id: string;
  name: string;
  slug: string;
  description: string;
  websiteUrl: string;
  industry: string;
  sizeRange: string;
  country: string;
  city: string;
  status: string;
  logoUrl?: string;
  createdByUserId: string;
  openVacanciesCount: number;
  createdAt: string;
  updatedAt: string;
};

export type CompanyDto = {
  id: string;
  name: string;
  slug: string;
  description: string;
  website_url: string;
  industry: string;
  size_range: string;
  country: string;
  city: string;
  status: string;
  logo_url?: string;
  created_by_user_id: string;
  open_vacancies_count?: number;
  created_at: string;
  updated_at: string;
};

export type CompaniesListQuery = {
  q?: string;
  location?: string;
  industry?: string;
  size_range?: string;
  limit?: number;
  offset?: number;
};

export type UpdateCompanyRequest = {
  name: string;
  slug: string;
  description: string;
  website_url: string;
  industry: string;
  size_range: string;
  country: string;
  city: string;
  logo_url?: string;
};

export function mapCompany(dto: CompanyDto): Company {
  return {
    id: dto.id,
    name: dto.name,
    slug: dto.slug,
    description: dto.description,
    websiteUrl: dto.website_url,
    industry: dto.industry,
    sizeRange: dto.size_range,
    country: dto.country,
    city: dto.city,
    status: dto.status,
    logoUrl: dto.logo_url || undefined,
    createdByUserId: dto.created_by_user_id,
    openVacanciesCount: dto.open_vacancies_count ?? 0,
    createdAt: dto.created_at,
    updatedAt: dto.updated_at
  };
}
