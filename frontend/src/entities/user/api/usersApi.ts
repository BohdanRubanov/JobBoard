import { mapUser, type User, type UserDto } from "@/entities/user/model/types";
import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse } from "@/shared/types/api";

export const usersApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    getCurrentUser: builder.query<User, void>({
      query: () => "/users/me",
      keepUnusedDataFor: 300,
      transformResponse: (response: ApiSuccessResponse<UserDto>) => mapUser(response.data),
      providesTags: ["User"]
    })
  })
});

export const { useGetCurrentUserQuery, useLazyGetCurrentUserQuery } = usersApi;
