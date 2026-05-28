import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse } from "@/shared/types/api";
import type {
  AdminAnalytics,
  AdminApplicationDetail,
  AdminApplicationListParams,
  AdminApplicationSummary,
  AdminCandidateSummary,
  AdminCompanyDetail,
  AdminCompanySummary,
  AdminListMeta,
  AdminListParams,
  AdminOverview,
  AdminRecruiterSummary,
  AdminUserDetail,
  AdminUserSummary,
  AdminVacancyListParams,
  AdminVacancySummary,
} from "../model/types";

type AdminMeResponse = { email: string; is_admin: boolean };

type AdminListResponse<T> = ApiSuccessResponse<T[], AdminListMeta>;

export const adminApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    adminMe: builder.query<AdminMeResponse, void>({
      query: () => "/admin/me",
      transformResponse: (resp: { data: AdminMeResponse }) => resp.data,
      keepUnusedDataFor: 60,
    }),

    adminOverview: builder.query<AdminOverview, void>({
      query: () => "/admin/overview",
      transformResponse: (resp: ApiSuccessResponse<AdminOverview>) => resp.data,
      providesTags: ["Admin"],
    }),

    adminUsers: builder.query<{ items: AdminUserSummary[]; meta: AdminListMeta }, AdminListParams>({
      query: (params) => ({ url: "/admin/users", params }),
      transformResponse: (resp: AdminListResponse<AdminUserSummary>) => ({
        items: resp.data,
        meta: resp.meta,
      }),
      providesTags: ["Admin"],
    }),

    adminGetUser: builder.query<AdminUserDetail, string>({
      query: (id) => `/admin/users/${id}`,
      transformResponse: (resp: ApiSuccessResponse<AdminUserDetail>) => resp.data,
      providesTags: (_r, _e, id) => [{ type: "Admin", id }],
    }),

    adminBlockUser: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/users/${id}/block`, method: "POST" }),
      invalidatesTags: ["Admin"],
    }),

    adminUnblockUser: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/users/${id}/unblock`, method: "POST" }),
      invalidatesTags: ["Admin"],
    }),

    adminDeleteUser: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/users/${id}`, method: "DELETE" }),
      invalidatesTags: ["Admin"],
    }),

    adminCandidates: builder.query<{ items: AdminCandidateSummary[]; meta: AdminListMeta }, AdminListParams>({
      query: (params) => ({ url: "/admin/candidates", params }),
      transformResponse: (resp: AdminListResponse<AdminCandidateSummary>) => ({
        items: resp.data,
        meta: resp.meta,
      }),
      providesTags: ["Admin"],
    }),

    adminRecruiters: builder.query<{ items: AdminRecruiterSummary[]; meta: AdminListMeta }, AdminListParams>({
      query: (params) => ({ url: "/admin/recruiters", params }),
      transformResponse: (resp: AdminListResponse<AdminRecruiterSummary>) => ({
        items: resp.data,
        meta: resp.meta,
      }),
      providesTags: ["Admin"],
    }),

    adminCompanies: builder.query<{ items: AdminCompanySummary[]; meta: AdminListMeta }, AdminListParams>({
      query: (params) => ({ url: "/admin/companies", params }),
      transformResponse: (resp: AdminListResponse<AdminCompanySummary>) => ({
        items: resp.data,
        meta: resp.meta,
      }),
      providesTags: ["Admin"],
    }),

    adminGetCompany: builder.query<AdminCompanyDetail, string>({
      query: (id) => `/admin/companies/${id}`,
      transformResponse: (resp: ApiSuccessResponse<AdminCompanyDetail>) => resp.data,
      providesTags: (_r, _e, id) => [{ type: "Admin", id }],
    }),

    adminDeleteCompany: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/companies/${id}`, method: "DELETE" }),
      invalidatesTags: ["Admin"],
    }),

    adminVacancies: builder.query<{ items: AdminVacancySummary[]; meta: AdminListMeta }, AdminVacancyListParams>({
      query: (params) => ({ url: "/admin/vacancies", params }),
      transformResponse: (resp: AdminListResponse<AdminVacancySummary>) => ({
        items: resp.data,
        meta: resp.meta,
      }),
      providesTags: ["Admin"],
    }),

    adminPublishVacancy: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/vacancies/${id}/publish`, method: "POST" }),
      invalidatesTags: ["Admin"],
    }),

    adminArchiveVacancy: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/vacancies/${id}/archive`, method: "POST" }),
      invalidatesTags: ["Admin"],
    }),

    adminUnpublishVacancy: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/vacancies/${id}/unpublish`, method: "POST" }),
      invalidatesTags: ["Admin"],
    }),

    adminDeleteVacancy: builder.mutation<void, string>({
      query: (id) => ({ url: `/admin/vacancies/${id}`, method: "DELETE" }),
      invalidatesTags: ["Admin"],
    }),

    adminApplications: builder.query<
      { items: AdminApplicationSummary[]; meta: AdminListMeta },
      AdminApplicationListParams
    >({
      query: (params) => ({ url: "/admin/applications", params }),
      transformResponse: (resp: AdminListResponse<AdminApplicationSummary>) => ({
        items: resp.data,
        meta: resp.meta,
      }),
      providesTags: ["Admin"],
    }),

    adminGetApplication: builder.query<AdminApplicationDetail, string>({
      query: (id) => `/admin/applications/${id}`,
      transformResponse: (resp: ApiSuccessResponse<AdminApplicationDetail>) => resp.data,
      providesTags: (_r, _e, id) => [{ type: "Admin", id }],
    }),

    adminAnalytics: builder.query<AdminAnalytics, void>({
      query: () => "/admin/analytics",
      transformResponse: (resp: ApiSuccessResponse<AdminAnalytics>) => resp.data,
      providesTags: ["Admin"],
    }),
  }),
  overrideExisting: false,
});

export const {
  useAdminMeQuery,
  useAdminOverviewQuery,
  useAdminUsersQuery,
  useAdminGetUserQuery,
  useAdminBlockUserMutation,
  useAdminUnblockUserMutation,
  useAdminDeleteUserMutation,
  useAdminCandidatesQuery,
  useAdminRecruitersQuery,
  useAdminCompaniesQuery,
  useAdminGetCompanyQuery,
  useAdminDeleteCompanyMutation,
  useAdminVacanciesQuery,
  useAdminPublishVacancyMutation,
  useAdminArchiveVacancyMutation,
  useAdminUnpublishVacancyMutation,
  useAdminDeleteVacancyMutation,
  useAdminApplicationsQuery,
  useAdminGetApplicationQuery,
  useAdminAnalyticsQuery,
} = adminApi;
