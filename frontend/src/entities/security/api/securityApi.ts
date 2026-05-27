import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse } from "@/shared/types/api";

export type Session = {
  id: string;
  user_agent: string;
  ip_address: string;
  expires_at: string;
  last_used_at?: string;
  created_at: string;
  is_current: boolean;
};

export type ChangePasswordRequest = {
  current_password: string;
  new_password: string;
};

type MessageResponse = { message: string };

export type TwoFactorStatus = {
  enabled: boolean;
  enabled_at?: string;
};

export type TwoFactorSetup = {
  otpauth_url: string;
  secret: string;
  issuer: string;
  account: string;
};

export const securityApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    getSessions: builder.query<Session[], void>({
      query: () => "/security/sessions",
      keepUnusedDataFor: 60,
      transformResponse: (response: ApiSuccessResponse<Session[]>) => response.data,
      providesTags: [{ type: "Session", id: "LIST" }]
    }),

    revokeSession: builder.mutation<MessageResponse, string>({
      query: (id) => ({
        url: `/security/sessions/${id}`,
        method: "DELETE"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: [{ type: "Session", id: "LIST" }]
    }),

    revokeOtherSessions: builder.mutation<MessageResponse, void>({
      query: () => ({
        url: "/security/sessions/revoke-others",
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: [{ type: "Session", id: "LIST" }]
    }),

    changePassword: builder.mutation<MessageResponse, ChangePasswordRequest>({
      query: (body) => ({
        url: "/security/change-password",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data
    }),

    getTwoFactorStatus: builder.query<TwoFactorStatus, void>({
      query: () => "/security/2fa/status",
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<TwoFactorStatus>) => response.data,
      providesTags: ["TwoFactor"]
    }),

    setupTwoFactor: builder.mutation<TwoFactorSetup, void>({
      query: () => ({
        url: "/security/2fa/setup",
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<TwoFactorSetup>) => response.data,
      invalidatesTags: ["TwoFactor"]
    }),

    enableTwoFactor: builder.mutation<TwoFactorStatus, { code: string }>({
      query: (body) => ({
        url: "/security/2fa/enable",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<TwoFactorStatus>) => response.data,
      invalidatesTags: ["TwoFactor"]
    }),

    disableTwoFactor: builder.mutation<MessageResponse, { code: string }>({
      query: (body) => ({
        url: "/security/2fa/disable",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: ["TwoFactor"]
    })
  })
});

export const {
  useGetSessionsQuery,
  useRevokeSessionMutation,
  useRevokeOtherSessionsMutation,
  useChangePasswordMutation,
  useGetTwoFactorStatusQuery,
  useSetupTwoFactorMutation,
  useEnableTwoFactorMutation,
  useDisableTwoFactorMutation
} = securityApi;
