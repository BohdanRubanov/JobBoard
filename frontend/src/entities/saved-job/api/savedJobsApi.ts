import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse, PaginationMeta } from "@/shared/types/api";

export type SavedJobVacancy = {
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

export type SavedJob = {
  vacancy_id: string;
  saved_at: string;
  vacancy: SavedJobVacancy;
};

export type SavedJobsQuery = {
  limit?: number;
  offset?: number;
};

type BackendListMeta = {
  limit?: number;
  offset?: number;
  returned?: number;
  next_offset?: number;
};

export type SavedJobsListResult = {
  items: SavedJob[];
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

type MessageResponse = { message: string };

export const savedJobsApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    getSavedJobs: builder.query<SavedJobsListResult, SavedJobsQuery | void>({
      query: (params) => ({
        url: "/saved-jobs/",
        params: params ? Object.fromEntries(Object.entries(params).filter(([, v]) => v !== undefined)) : {}
      }),
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<SavedJob[], BackendListMeta>) => ({
        items: response.data,
        meta: mapMeta((response as { meta?: BackendListMeta }).meta, response.data.length)
      }),
      providesTags: (result) =>
        result
          ? [
              ...result.items.map((sj) => ({ type: "SavedJob" as const, id: sj.vacancy_id })),
              { type: "SavedJob", id: "LIST" }
            ]
          : [{ type: "SavedJob", id: "LIST" }]
    }),

    saveJob: builder.mutation<SavedJob, string>({
      query: (vacancyId) => ({
        url: "/saved-jobs/",
        method: "POST",
        body: { vacancy_id: vacancyId }
      }),
      transformResponse: (response: ApiSuccessResponse<SavedJob>) => response.data,
      invalidatesTags: [{ type: "SavedJob", id: "LIST" }]
    }),

    unsaveJob: builder.mutation<MessageResponse, string>({
      query: (vacancyId) => ({
        url: `/saved-jobs/${vacancyId}`,
        method: "DELETE"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: (_result, _error, vacancyId) => [
        { type: "SavedJob", id: vacancyId },
        { type: "SavedJob", id: "LIST" }
      ]
    })
  })
});

export const {
  useGetSavedJobsQuery,
  useSaveJobMutation,
  useUnsaveJobMutation
} = savedJobsApi;
