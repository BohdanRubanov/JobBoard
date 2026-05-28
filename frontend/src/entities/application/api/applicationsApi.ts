import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse, PaginationMeta } from "@/shared/types/api";

export type ApplicationVacancySummary = {
  id: string;
  title: string;
  slug: string;
  department: string;
  employment_type: string;
  workplace_type: string;
  seniority_level: string;
  city: string;
  country: string;
  salary_min?: number;
  salary_max?: number;
  salary_currency: string;
  status?: string;
  created_at: string;
  published_at?: string;
  updated_at: string;
  company: {
    id: string;
    name: string;
    slug: string;
    city: string;
    country: string;
    logo_url?: string;
  };
};

export type ApplicationSummary = {
  id: string;
  vacancy_id: string;
  resume_file_id?: string;
  cover_letter?: string;
  stage: string;
  status: string;
  applied_at: string;
  reviewed_at?: string;
  updated_at: string;
  vacancy: ApplicationVacancySummary;
};

export type ApplicationDetail = {
  id: string;
  vacancy_id: string;
  candidate_user_id: string;
  resume_file_id?: string;
  cover_letter?: string;
  stage: string;
  status: string;
  applied_at: string;
  reviewed_at?: string;
  updated_at: string;
  vacancy: ApplicationVacancySummary;
  candidate: {
    user_id: string;
    email?: string;
    first_name: string;
    last_name: string;
    current_title: string;
    phone?: string;
    city: string;
    country: string;
    skills?: Array<{ id: string; name: string; created_at: string }>;
  };
  resume_file?: {
    id: string;
    original_name: string;
    mime_type: string;
    size_bytes: number;
    purpose: string;
    created_at: string;
  };
  interviews?: Interview[];
};

export type Interview = {
  id: string;
  application_id: string;
  vacancy_id: string;
  candidate_user_id: string;
  recruiter_user_id: string;
  company_id: string;
  scheduled_at: string;
  duration_minutes: number;
  location: string;
  meeting_url: string;
  notes: string;
  status: string;
  created_at: string;
  updated_at: string;
  cancelled_at?: string;
};

export type ScheduleInterviewRequest = {
  scheduled_at: string;
  duration_minutes: number;
  location?: string;
  meeting_url?: string;
  notes?: string;
};

export type UpdateInterviewRequest = Partial<ScheduleInterviewRequest> & {
  status?: string;
};

export type ApplicantSummary = {
  id: string;
  vacancy_id: string;
  candidate_user_id: string;
  resume_file_id?: string;
  has_resume: boolean;
  match_score?: number;
  stage: string;
  status: string;
  applied_at: string;
  reviewed_at?: string;
  updated_at: string;
  candidate: {
    user_id: string;
    first_name: string;
    last_name: string;
    current_title: string;
    city: string;
    country: string;
  };
};

export type ApplyRequest = {
  resume_file_id?: string;
  cover_letter?: string;
};

export type ApplicationsQuery = {
  status?: string;
  stage?: string;
  limit?: number;
  offset?: number;
};

export type ApplicantsQuery = {
  q?: string;
  stage?: string;
  status?: string;
  sort?: string;
  limit?: number;
  offset?: number;
};

type BackendListMeta = {
  limit?: number;
  offset?: number;
  returned?: number;
  next_offset?: number;
};

type ApplicationsListResult = {
  items: ApplicationSummary[];
  meta: PaginationMeta;
};

type ApplicantsListResult = {
  items: ApplicantSummary[];
  meta: PaginationMeta;
};

function mapMeta(meta: BackendListMeta | undefined, itemCount: number): PaginationMeta {
  return {
    limit: meta?.limit ?? itemCount,
    offset: meta?.offset ?? 0,
    returned: meta?.returned ?? itemCount,
    nextOffset: meta?.next_offset
  };
}

function compactQuery<T extends object>(query?: T | void): Record<string, string | number> {
  if (!query) return {};
  return Object.fromEntries(
    Object.entries(query).filter((entry): entry is [string, string | number] => {
      const value = entry[1];
      return (typeof value === "string" && value !== "") || typeof value === "number";
    })
  ) as Record<string, string | number>;
}

export const applicationsApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    applyToVacancy: builder.mutation<ApplicationSummary, { vacancyId: string; body: ApplyRequest }>({
      query: ({ vacancyId, body }) => ({
        url: `/vacancies/${vacancyId}/applications`,
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<ApplicationSummary>) => response.data,
      invalidatesTags: [{ type: "Application", id: "LIST" }]
    }),

    getMyApplications: builder.query<ApplicationsListResult, ApplicationsQuery | void>({
      query: (params) => ({
        url: "/applications/me",
        params: compactQuery(params)
      }),
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<ApplicationSummary[], BackendListMeta>) => ({
        items: response.data,
        meta: mapMeta((response as { meta?: BackendListMeta }).meta, response.data.length)
      }),
      providesTags: (result) =>
        result
          ? [
              ...result.items.map((app) => ({ type: "Application" as const, id: app.id })),
              { type: "Application", id: "LIST" }
            ]
          : [{ type: "Application", id: "LIST" }]
    }),

    getMyApplicationById: builder.query<ApplicationDetail, string>({
      query: (id) => `/applications/${id}`,
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<ApplicationDetail>) => response.data,
      providesTags: (_result, _error, id) => [{ type: "Application", id }]
    }),

    withdrawApplication: builder.mutation<ApplicationDetail, string>({
      query: (id) => ({
        url: `/applications/${id}/withdraw`,
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<ApplicationDetail>) => response.data,
      invalidatesTags: (_result, _error, id) => [
        { type: "Application", id },
        { type: "Application", id: "LIST" }
      ]
    }),

    listApplicants: builder.query<ApplicantsListResult, { vacancyId: string; query?: ApplicantsQuery }>({
      query: ({ vacancyId, query }) => ({
        url: `/vacancies/${vacancyId}/applicants`,
        params: compactQuery(query)
      }),
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<ApplicantSummary[], BackendListMeta>) => ({
        items: response.data,
        meta: mapMeta((response as { meta?: BackendListMeta }).meta, response.data.length)
      }),
      providesTags: (_result, _error, arg) => [{ type: "Application", id: `APPLICANTS_${arg.vacancyId}` }]
    }),

    getRecruiterApplication: builder.query<ApplicationDetail, string>({
      query: (id) => `/recruiter/applications/${id}`,
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<ApplicationDetail>) => response.data,
      providesTags: (_result, _error, id) => [{ type: "Application", id }]
    }),

    changeApplicationStage: builder.mutation<ApplicationDetail, { id: string; stage: string }>({
      query: ({ id, stage }) => ({
        url: `/applications/${id}/stage`,
        method: "PATCH",
        body: { stage }
      }),
      transformResponse: (response: ApiSuccessResponse<ApplicationDetail>) => response.data,
      invalidatesTags: (_result, _error, arg) => [
        { type: "Application", id: arg.id },
        { type: "Application", id: "LIST" }
      ]
    }),

    rejectApplication: builder.mutation<ApplicationDetail, { id: string; reason?: string }>({
      query: ({ id, reason }) => ({
        url: `/applications/${id}/reject`,
        method: "POST",
        body: { reason: reason ?? "" }
      }),
      transformResponse: (response: ApiSuccessResponse<ApplicationDetail>) => response.data,
      invalidatesTags: (_result, _error, arg) => [
        { type: "Application", id: arg.id },
        { type: "Application", id: "LIST" }
      ]
    }),

    scheduleInterview: builder.mutation<Interview, { applicationId: string; body: ScheduleInterviewRequest }>({
      query: ({ applicationId, body }) => ({
        url: `/applications/${applicationId}/interviews`,
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<Interview>) => response.data,
      invalidatesTags: (_result, _error, arg) => [
        { type: "Application", id: arg.applicationId },
        { type: "Application", id: "LIST" }
      ]
    }),

    listInterviews: builder.query<Interview[], string>({
      query: (applicationId) => `/applications/${applicationId}/interviews`,
      transformResponse: (response: ApiSuccessResponse<Interview[]>) => response.data,
      providesTags: (_result, _error, id) => [{ type: "Application", id }]
    }),

    updateInterview: builder.mutation<Interview, { id: string; body: UpdateInterviewRequest; applicationId?: string }>({
      query: ({ id, body }) => ({
        url: `/interviews/${id}`,
        method: "PATCH",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<Interview>) => response.data,
      invalidatesTags: (_result, _error, arg) => [
        { type: "Application", id: arg.applicationId ?? "LIST" },
        { type: "Application", id: "LIST" }
      ]
    }),

    cancelInterview: builder.mutation<Interview, { id: string; applicationId?: string }>({
      query: ({ id }) => ({
        url: `/interviews/${id}/cancel`,
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<Interview>) => response.data,
      invalidatesTags: (_result, _error, arg) => [
        { type: "Application", id: arg.applicationId ?? "LIST" },
        { type: "Application", id: "LIST" }
      ]
    })
  })
});

export const {
  useApplyToVacancyMutation,
  useGetMyApplicationsQuery,
  useGetMyApplicationByIdQuery,
  useWithdrawApplicationMutation,
  useListApplicantsQuery,
  useGetRecruiterApplicationQuery,
  useChangeApplicationStageMutation,
  useRejectApplicationMutation,
  useScheduleInterviewMutation,
  useListInterviewsQuery,
  useUpdateInterviewMutation,
  useCancelInterviewMutation
} = applicationsApi;
