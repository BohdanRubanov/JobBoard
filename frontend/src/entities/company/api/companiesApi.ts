import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse, PaginationMeta } from "@/shared/types/api";

import { mapCompany, type CompaniesListQuery, type Company, type CompanyDto, type UpdateCompanyRequest } from "../model/types";

type BackendListMeta = {
  limit?: number;
  offset?: number;
  returned?: number;
  next_offset?: number;
};

type CompaniesListResult = {
  items: Company[];
  meta: PaginationMeta;
};

function compactQuery<T extends object>(query?: T | void): Record<string, string | number> {
  if (!query) return {};
  return Object.fromEntries(
    Object.entries(query).filter((entry): entry is [string, string | number] => {
      const value = entry[1];
      return (typeof value === "string" && value !== "") || typeof value === "number";
    })
  ) as Record<string, string | number>;
}

function mapMeta(meta: BackendListMeta | undefined, itemCount: number): PaginationMeta {
  return {
    limit: meta?.limit ?? itemCount,
    offset: meta?.offset ?? 0,
    returned: meta?.returned ?? itemCount,
    nextOffset: meta?.next_offset
  };
}

export const companiesApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    listCompanies: builder.query<CompaniesListResult, CompaniesListQuery | void>({
      query: (params) => ({
        url: "/companies",
        params: compactQuery(params)
      }),
      transformResponse: (response: ApiSuccessResponse<CompanyDto[], BackendListMeta>) => ({
        items: response.data.map(mapCompany),
        meta: mapMeta(response.meta, response.data.length)
      }),
      providesTags: [{ type: "Company", id: "PUBLIC_LIST" }]
    }),
    getPublicCompany: builder.query<Company, string>({
      query: (id) => `/companies/${id}`,
      transformResponse: (response: ApiSuccessResponse<CompanyDto>) => mapCompany(response.data),
      providesTags: (_result, _error, id) => [{ type: "Company", id }]
    }),
    getCompany: builder.query<Company, void>({
      query: () => "/companies/me",
      keepUnusedDataFor: 300,
      transformResponse: (response: ApiSuccessResponse<CompanyDto>) => mapCompany(response.data),
      providesTags: ["Company"]
    }),
    updateCompany: builder.mutation<Company, UpdateCompanyRequest>({
      query: (body) => ({
        url: "/companies/me",
        method: "PUT",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<CompanyDto>) => mapCompany(response.data),
      invalidatesTags: ["Company", "Vacancy", "SavedJob", "Application", "Admin"]
    }),
    uploadCompanyLogo: builder.mutation<Company, File>({
      query: (file) => {
        const body = new FormData();
        body.append("file", file);
        return {
          url: "/companies/me/logo",
          method: "POST",
          body
        };
      },
      transformResponse: (response: ApiSuccessResponse<CompanyDto>) => mapCompany(response.data),
      invalidatesTags: ["Company", "Vacancy", "SavedJob", "Application", "Admin"]
    }),
    deleteCompanyLogo: builder.mutation<Company, void>({
      query: () => ({
        url: "/companies/me/logo",
        method: "DELETE"
      }),
      transformResponse: (response: ApiSuccessResponse<CompanyDto>) => mapCompany(response.data),
      invalidatesTags: ["Company", "Vacancy", "SavedJob", "Application", "Admin"]
    })
  })
});

export const {
  useListCompaniesQuery,
  useGetPublicCompanyQuery,
  useGetCompanyQuery,
  useUpdateCompanyMutation,
  useUploadCompanyLogoMutation,
  useDeleteCompanyLogoMutation
} = companiesApi;
