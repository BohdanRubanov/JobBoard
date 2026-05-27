import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse, PaginationMeta } from "@/shared/types/api";

import {
  mapSalaryInsight,
  mapVacancy,
  type CategoryStat,
  type CategoryStatDto,
  type HomeStats,
  type HomeStatsDto,
  type RecruiterVacancyListQuery,
  type SalaryInsightDto,
  type SalaryInsightsQuery,
  type SalaryInsightsResult,
  type Vacancy,
  type VacancyDto,
  type VacancyListQuery,
  type VacancyListResult,
  type VacancyMutationRequest
} from "../model/types";

type BackendListMeta = {
  limit?: number;
  offset?: number;
  returned?: number;
  total?: number;
  next_offset?: number;
  next_cursor?: string | null;
};

function mapMeta(meta: BackendListMeta | undefined, itemCount: number): PaginationMeta {
  return {
    limit: meta?.limit ?? itemCount,
    offset: meta?.offset ?? 0,
    returned: meta?.returned ?? itemCount,
    total: meta?.total,
    nextOffset: meta?.next_offset,
    nextCursor: meta?.next_cursor
  };
}

function compactQuery<T extends object>(query?: T | void): Record<string, string | number> {
  if (!query) {
    return {};
  }

  return Object.fromEntries(
    Object.entries(query).filter((entry): entry is [string, string | number] => {
      const value = entry[1];
      return (typeof value === "string" && value !== "") || typeof value === "number";
    })
  ) as Record<string, string | number>;
}

export const vacanciesApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    listVacancies: builder.query<VacancyListResult, VacancyListQuery | void>({
      query: (params) => ({
        url: "/vacancies",
        params: compactQuery(params)
      }),
      transformResponse: (response: ApiSuccessResponse<VacancyDto[], BackendListMeta>) => ({
        items: response.data.map(mapVacancy),
        meta: mapMeta(response.meta, response.data.length)
      }),
      providesTags: (result) =>
        result
          ? [
              ...result.items.map((vacancy) => ({ type: "Vacancy" as const, id: vacancy.id })),
              { type: "Vacancy", id: "LIST" }
            ]
          : [{ type: "Vacancy", id: "LIST" }]
    }),
    getVacancy: builder.query<Vacancy, string>({
      query: (id) => `/vacancies/${id}`,
      transformResponse: (response: ApiSuccessResponse<VacancyDto>) => mapVacancy(response.data),
      providesTags: (_result, _error, id) => [{ type: "Vacancy", id }]
    }),
    listCategoryStats: builder.query<CategoryStat[], void>({
      query: () => "/vacancies/categories",
      transformResponse: (response: ApiSuccessResponse<CategoryStatDto[]>) =>
        response.data.map((item) => ({
          key: item.key,
          label: item.label,
          openCount: item.open_count
        })),
      providesTags: [{ type: "Vacancy", id: "CATEGORIES" }]
    }),
    getHomeStats: builder.query<HomeStats, void>({
      query: () => "/home/stats",
      transformResponse: (response: ApiSuccessResponse<HomeStatsDto>) => ({
        publishedRoles: response.data.published_roles,
        companiesHiring: response.data.companies_hiring,
        salaryBenchmarks: response.data.salary_benchmarks
      }),
      providesTags: [{ type: "Vacancy", id: "HOME_STATS" }]
    }),
    listSalaryInsights: builder.query<SalaryInsightsResult, SalaryInsightsQuery | void>({
      query: (params) => ({
        url: "/salaries",
        params: compactQuery(params)
      }),
      transformResponse: (response: ApiSuccessResponse<SalaryInsightDto[], BackendListMeta>) => ({
        items: response.data.map(mapSalaryInsight),
        meta: mapMeta(response.meta, response.data.length)
      }),
      providesTags: [{ type: "Vacancy", id: "SALARY_INSIGHTS" }]
    }),
    listRecruiterVacancies: builder.query<VacancyListResult, RecruiterVacancyListQuery | void>({
      query: (params) => ({
        url: "/recruiter/vacancies",
        params: compactQuery(params)
      }),
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<VacancyDto[], BackendListMeta>) => ({
        items: response.data.map(mapVacancy),
        meta: mapMeta(response.meta, response.data.length)
      }),
      providesTags: (result) =>
        result
          ? [
              ...result.items.map((vacancy) => ({ type: "Vacancy" as const, id: vacancy.id })),
              { type: "Vacancy", id: "RECRUITER_LIST" }
            ]
          : [{ type: "Vacancy", id: "RECRUITER_LIST" }]
    }),
    getRecruiterVacancy: builder.query<Vacancy, string>({
      query: (id) => `/recruiter/vacancies/${id}`,
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<VacancyDto>) => mapVacancy(response.data),
      providesTags: (_result, _error, id) => [{ type: "Vacancy", id }]
    }),
    createVacancy: builder.mutation<Vacancy, VacancyMutationRequest>({
      query: (body) => ({
        url: "/vacancies",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<VacancyDto>) => mapVacancy(response.data),
      invalidatesTags: [
        { type: "Vacancy", id: "RECRUITER_LIST" },
        { type: "Vacancy", id: "CATEGORIES" }
      ]
    }),
    updateVacancy: builder.mutation<Vacancy, { id: string; body: VacancyMutationRequest }>({
      query: ({ id, body }) => ({
        url: `/vacancies/${id}`,
        method: "PATCH",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<VacancyDto>) => mapVacancy(response.data),
      invalidatesTags: (_result, _error, arg) => [
        { type: "Vacancy", id: arg.id },
        { type: "Vacancy", id: "RECRUITER_LIST" },
        { type: "Vacancy", id: "LIST" },
        { type: "Vacancy", id: "CATEGORIES" }
      ]
    }),
    publishVacancy: builder.mutation<Vacancy, string>({
      query: (id) => ({
        url: `/vacancies/${id}/publish`,
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<VacancyDto>) => mapVacancy(response.data),
      invalidatesTags: (_result, _error, id) => [
        { type: "Vacancy", id },
        { type: "Vacancy", id: "RECRUITER_LIST" },
        { type: "Vacancy", id: "LIST" },
        { type: "Vacancy", id: "CATEGORIES" }
      ]
    }),
    closeVacancy: builder.mutation<Vacancy, string>({
      query: (id) => ({
        url: `/vacancies/${id}/close`,
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<VacancyDto>) => mapVacancy(response.data),
      invalidatesTags: (_result, _error, id) => [
        { type: "Vacancy", id },
        { type: "Vacancy", id: "RECRUITER_LIST" },
        { type: "Vacancy", id: "LIST" },
        { type: "Vacancy", id: "CATEGORIES" }
      ]
    }),
    archiveVacancy: builder.mutation<Vacancy, string>({
      query: (id) => ({
        url: `/vacancies/${id}/archive`,
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<VacancyDto>) => mapVacancy(response.data),
      invalidatesTags: (_result, _error, id) => [
        { type: "Vacancy", id },
        { type: "Vacancy", id: "RECRUITER_LIST" },
        { type: "Vacancy", id: "LIST" },
        { type: "Vacancy", id: "CATEGORIES" }
      ]
    })
  })
});

export const {
  useListVacanciesQuery,
  useGetVacancyQuery,
  useGetHomeStatsQuery,
  useListCategoryStatsQuery,
  useListSalaryInsightsQuery,
  useListRecruiterVacanciesQuery,
  useGetRecruiterVacancyQuery,
  useCreateVacancyMutation,
  useUpdateVacancyMutation,
  usePublishVacancyMutation,
  useCloseVacancyMutation,
  useArchiveVacancyMutation
} = vacanciesApi;
