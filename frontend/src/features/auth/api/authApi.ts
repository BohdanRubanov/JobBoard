import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse } from "@/shared/types/api";

import { mapAuthResult, mapLoginResult } from "../model/mappers";
import type {
  AuthResult,
  AuthResultDto,
  LoginResult,
  LoginResultDto,
  LoginRequest,
  RegisterRequest,
  VerifyTwoFactorRequest,
  VerifyEmailRequest
} from "../model/types";

type MessageResponse = {
  message: string;
};

export const authApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    register: builder.mutation<AuthResult, RegisterRequest>({
      query: (body) => ({
        url: "/auth/register",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<AuthResultDto>) => mapAuthResult(response.data),
      invalidatesTags: ["Auth", "User"]
    }),
    login: builder.mutation<LoginResult, LoginRequest>({
      query: (body) => ({
        url: "/auth/login",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<LoginResultDto>) => mapLoginResult(response.data),
      invalidatesTags: ["Auth", "User"]
    }),
    verifyTwoFactorLogin: builder.mutation<AuthResult, VerifyTwoFactorRequest>({
      query: (body) => ({
        url: "/auth/2fa/verify",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<AuthResultDto>) => mapAuthResult(response.data),
      invalidatesTags: ["Auth", "User"]
    }),
    verifyEmail: builder.mutation<MessageResponse, VerifyEmailRequest>({
      query: (body) => ({
        url: "/auth/verify-email",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: ["User"]
    }),
    resendEmailVerification: builder.mutation<MessageResponse, void>({
      query: () => ({
        url: "/auth/resend-verification",
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: ["User"]
    }),
    logout: builder.mutation<MessageResponse, void>({
      query: () => ({
        url: "/auth/logout",
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: ["Auth", "User", "Session"]
    })
  })
});

export const {
  useRegisterMutation,
  useLoginMutation,
  useVerifyTwoFactorLoginMutation,
  useVerifyEmailMutation,
  useResendEmailVerificationMutation,
  useLogoutMutation
} = authApi;
