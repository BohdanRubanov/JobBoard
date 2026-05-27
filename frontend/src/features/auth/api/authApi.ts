import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse } from "@/shared/types/api";

import { mapAuthResult, mapLoginResult } from "../model/mappers";
import type {
  AuthResult,
  AuthResultDto,
  ForgotPasswordRequest,
  GoogleAuthRequest,
  LoginResult,
  LoginResultDto,
  LoginRequest,
  RegisterRequest,
  ResetPasswordRequest,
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
    googleAuth: builder.mutation<AuthResult, GoogleAuthRequest>({
      query: (body) => ({
        url: "/auth/google",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<AuthResultDto>) => mapAuthResult(response.data),
      invalidatesTags: ["Auth", "User", "CandidateProfile", "RecruiterProfile"]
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
    forgotPassword: builder.mutation<MessageResponse, ForgotPasswordRequest>({
      query: (body) => ({
        url: "/auth/forgot-password",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data
    }),
    resetPassword: builder.mutation<MessageResponse, ResetPasswordRequest>({
      query: (body) => ({
        url: "/auth/reset-password",
        method: "POST",
        body
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data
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
  useGoogleAuthMutation,
  useVerifyTwoFactorLoginMutation,
  useForgotPasswordMutation,
  useResetPasswordMutation,
  useVerifyEmailMutation,
  useLogoutMutation
} = authApi;
