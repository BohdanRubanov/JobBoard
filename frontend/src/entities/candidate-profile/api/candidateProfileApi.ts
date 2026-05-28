import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse } from "@/shared/types/api";

import {
  mapCandidateEducation,
  mapCandidateExperience,
  mapCandidateProfile,
  mapCandidateSkill,
  mapFileAsset,
  type CandidateEducation,
  type CandidateEducationDto,
  type CandidateEducationRequest,
  type CandidateExperience,
  type CandidateExperienceDto,
  type CandidateExperienceRequest,
  type CandidateProfile,
  type CandidateProfileDto,
  type CandidateSkill,
  type CandidateSkillDto,
  type CandidateSkillRequest,
  type FileAsset,
  type FileAssetDto,
  type UpdateCandidateProfileRequest
} from "../model/types";

export const candidateProfileApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    getCandidateProfile: builder.query<CandidateProfile, void>({
      query: () => "/candidate-profile/me",
      keepUnusedDataFor: 300,
      transformResponse: (response: ApiSuccessResponse<CandidateProfileDto>) => mapCandidateProfile(response.data),
      providesTags: ["CandidateProfile"]
    }),
    updateCandidateProfile: builder.mutation<CandidateProfile, UpdateCandidateProfileRequest>({
      query: (body) => ({
        url: "/candidate-profile/me",
        method: "PUT",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<CandidateProfileDto>) => mapCandidateProfile(response.data),
      invalidatesTags: ["CandidateProfile", "User"]
    }),
    uploadResume: builder.mutation<FileAsset, File>({
      query: (file) => {
        const body = new FormData();
        body.append("file", file);
        return {
          url: "/files/upload",
          method: "POST",
          body
        };
      },
      transformResponse: (response: ApiSuccessResponse<FileAssetDto>) => mapFileAsset(response.data),
      invalidatesTags: ["CandidateProfile"]
    }),
    uploadAvatar: builder.mutation<FileAsset, File>({
      query: (file) => {
        const body = new FormData();
        body.append("file", file);
        return {
          url: "/profile/avatar",
          method: "POST",
          body
        };
      },
      transformResponse: (response: ApiSuccessResponse<FileAssetDto>) => mapFileAsset(response.data),
      invalidatesTags: ["CandidateProfile", "RecruiterProfile", "User"]
    }),
    deleteAvatar: builder.mutation<void, void>({
      query: () => ({
        url: "/profile/avatar",
        method: "DELETE"
      }),
      invalidatesTags: ["CandidateProfile", "RecruiterProfile", "User"]
    }),
    getCandidateSkills: builder.query<CandidateSkill[], void>({
      query: () => "/candidate-profile/me/skills",
      keepUnusedDataFor: 300,
      transformResponse: (response: ApiSuccessResponse<CandidateSkillDto[]>) => response.data.map(mapCandidateSkill),
      providesTags: ["CandidateProfile"]
    }),
    createCandidateSkill: builder.mutation<CandidateSkill, CandidateSkillRequest>({
      query: (body) => ({
        url: "/candidate-profile/me/skills",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<CandidateSkillDto>) => mapCandidateSkill(response.data),
      invalidatesTags: ["CandidateProfile"]
    }),
    deleteCandidateSkill: builder.mutation<void, string>({
      query: (id) => ({
        url: `/candidate-profile/me/skills/${id}`,
        method: "DELETE"
      }),
      invalidatesTags: ["CandidateProfile"]
    }),
    getCandidateExperience: builder.query<CandidateExperience[], void>({
      query: () => "/candidate-profile/me/experience",
      keepUnusedDataFor: 300,
      transformResponse: (response: ApiSuccessResponse<CandidateExperienceDto[]>) => response.data.map(mapCandidateExperience),
      providesTags: ["CandidateProfile"]
    }),
    createCandidateExperience: builder.mutation<CandidateExperience, CandidateExperienceRequest>({
      query: (body) => ({
        url: "/candidate-profile/me/experience",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<CandidateExperienceDto>) => mapCandidateExperience(response.data),
      invalidatesTags: ["CandidateProfile"]
    }),
    updateCandidateExperience: builder.mutation<CandidateExperience, { id: string; body: CandidateExperienceRequest }>({
      query: ({ id, body }) => ({
        url: `/candidate-profile/me/experience/${id}`,
        method: "PATCH",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<CandidateExperienceDto>) => mapCandidateExperience(response.data),
      invalidatesTags: ["CandidateProfile"]
    }),
    deleteCandidateExperience: builder.mutation<void, string>({
      query: (id) => ({
        url: `/candidate-profile/me/experience/${id}`,
        method: "DELETE"
      }),
      invalidatesTags: ["CandidateProfile"]
    }),
    getCandidateEducation: builder.query<CandidateEducation[], void>({
      query: () => "/candidate-profile/me/education",
      keepUnusedDataFor: 300,
      transformResponse: (response: ApiSuccessResponse<CandidateEducationDto[]>) => response.data.map(mapCandidateEducation),
      providesTags: ["CandidateProfile"]
    }),
    createCandidateEducation: builder.mutation<CandidateEducation, CandidateEducationRequest>({
      query: (body) => ({
        url: "/candidate-profile/me/education",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<CandidateEducationDto>) => mapCandidateEducation(response.data),
      invalidatesTags: ["CandidateProfile"]
    }),
    updateCandidateEducation: builder.mutation<CandidateEducation, { id: string; body: CandidateEducationRequest }>({
      query: ({ id, body }) => ({
        url: `/candidate-profile/me/education/${id}`,
        method: "PATCH",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<CandidateEducationDto>) => mapCandidateEducation(response.data),
      invalidatesTags: ["CandidateProfile"]
    }),
    deleteCandidateEducation: builder.mutation<void, string>({
      query: (id) => ({
        url: `/candidate-profile/me/education/${id}`,
        method: "DELETE"
      }),
      invalidatesTags: ["CandidateProfile"]
    })
  })
});

export const {
  useGetCandidateProfileQuery,
  useUpdateCandidateProfileMutation,
  useUploadResumeMutation,
  useUploadAvatarMutation,
  useDeleteAvatarMutation,
  useGetCandidateSkillsQuery,
  useCreateCandidateSkillMutation,
  useDeleteCandidateSkillMutation,
  useGetCandidateExperienceQuery,
  useCreateCandidateExperienceMutation,
  useUpdateCandidateExperienceMutation,
  useDeleteCandidateExperienceMutation,
  useGetCandidateEducationQuery,
  useCreateCandidateEducationMutation,
  useUpdateCandidateEducationMutation,
  useDeleteCandidateEducationMutation
} = candidateProfileApi;
