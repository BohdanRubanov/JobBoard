import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse } from "@/shared/types/api";

import {
  mapRecruiterProfile,
  type RecruiterProfile,
  type RecruiterProfileDto,
  type UpdateRecruiterProfileRequest
} from "../model/types";

export const recruiterProfileApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    getRecruiterProfile: builder.query<RecruiterProfile, void>({
      query: () => "/recruiter-profile/me",
      keepUnusedDataFor: 300,
      transformResponse: (response: ApiSuccessResponse<RecruiterProfileDto>) => mapRecruiterProfile(response.data),
      providesTags: ["RecruiterProfile"]
    }),
    updateRecruiterProfile: builder.mutation<RecruiterProfile, UpdateRecruiterProfileRequest>({
      query: (body) => ({
        url: "/recruiter-profile/me",
        method: "PUT",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<RecruiterProfileDto>) => mapRecruiterProfile(response.data),
      invalidatesTags: ["RecruiterProfile", "User"]
    })
  })
});

export const { useGetRecruiterProfileQuery, useUpdateRecruiterProfileMutation } = recruiterProfileApi;
