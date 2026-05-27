import {
  createApi,
  fetchBaseQuery,
  type BaseQueryFn,
  type FetchArgs,
  type FetchBaseQueryError
} from "@reduxjs/toolkit/query/react";

import { getApiBaseUrl } from "@/shared/config/env";
import type { ApiSuccessResponse } from "@/shared/types/api";

type AuthAwareState = {
  auth?: {
    accessToken?: string | null;
    refreshToken?: string | null;
  };
};

type RefreshTokenDto = {
  access_token: string;
  refresh_token: string;
  session_id: string;
  access_token_expires_at: number;
  refresh_token_expires_at: number;
};

type RefreshResponseDto = {
  tokens: RefreshTokenDto;
};

type ApiErrorResponse = {
  error: {
    code: string;
    message: string;
    details?: Record<string, string | number | boolean | null>;
  };
};

const PUBLIC_ENDPOINTS = new Set([
  "register",
  "login",
  "googleAuth",
  "verifyTwoFactorLogin",
  "forgotPassword",
  "resetPassword",
  "verifyEmail",
  "listVacancies",
  "getVacancy",
  "getHomeStats",
  "listCategoryStats",
  "listCompanies",
  "getPublicCompany",
  "listSalaryInsights"
]);
const CLEAR_CREDENTIALS_ACTION = "auth/clearCredentials";
const SET_CREDENTIALS_ACTION = "auth/setCredentials";

let refreshPromise: Promise<boolean> | null = null;

function decodeBase64Url(value: string): string {
  const normalized = value.replace(/-/g, "+").replace(/_/g, "/");
  const padded = normalized.padEnd(Math.ceil(normalized.length / 4) * 4, "=");

  if (typeof atob === "function") {
    return atob(padded);
  }

  return Buffer.from(padded, "base64").toString("utf8");
}

function isExpiredJwt(token: string): boolean {
  const parts = token.split(".");
  if (parts.length !== 3) {
    return true;
  }

  try {
    const payload = JSON.parse(decodeBase64Url(parts[1])) as { exp?: unknown };
    if (typeof payload.exp !== "number") {
      return true;
    }

    return payload.exp <= Math.floor(Date.now() / 1000);
  } catch {
    return true;
  }
}

function normalizeAccessToken(value: string | null | undefined): string | null {
  const token = value?.trim();
  if (!token || token === "undefined" || token === "null" || isExpiredJwt(token)) {
    return null;
  }

  return token;
}

function isApiErrorResponse(value: unknown): value is ApiErrorResponse {
  if (typeof value !== "object" || value === null || !("error" in value)) {
    return false;
  }

  const error = (value as { error?: unknown }).error;
  return typeof error === "object" && error !== null && "code" in error && "message" in error;
}

function isAuthFailure(error: FetchBaseQueryError | undefined): boolean {
  if (!error) {
    return false;
  }

  if (error.status === 401) {
    return true;
  }

  if (!isApiErrorResponse(error.data)) {
    return false;
  }

  const message = error.data.error.message.toLowerCase();
  return message.includes("invalid access token") || message.includes("session is invalid");
}

function clearStoredAuth() {
  if (typeof window === "undefined") {
    return;
  }

  window.localStorage.removeItem("access_token");
  window.localStorage.removeItem("refresh_token");
  window.localStorage.removeItem("session_id");
  window.localStorage.removeItem("current_user");
}

function getStoredRefreshToken(state: AuthAwareState): string | null {
  const fromState = state.auth?.refreshToken;
  if (fromState && fromState !== "undefined" && fromState !== "null") {
    return fromState;
  }

  if (typeof window === "undefined") {
    return null;
  }
  const fromStorage = window.localStorage.getItem("refresh_token");
  return fromStorage && fromStorage !== "undefined" && fromStorage !== "null" ? fromStorage : null;
}

const rawBaseQuery = fetchBaseQuery({
  baseUrl: getApiBaseUrl(),
  prepareHeaders: (headers, { endpoint, getState }) => {
    const state = getState() as AuthAwareState;
    const token = normalizeAccessToken(
      state.auth?.accessToken ??
        (typeof window !== "undefined" ? window.localStorage.getItem("access_token") : null)
    );

    if (!PUBLIC_ENDPOINTS.has(endpoint) && token) {
      headers.set("authorization", `Bearer ${token}`);
    } else {
      headers.delete("authorization");
    }

    headers.set("accept", "application/json");
    return headers;
  }
});

const baseQueryWithAuthHandling: BaseQueryFn<string | FetchArgs, unknown, FetchBaseQueryError> = async (
  args,
  api,
  extraOptions
) => {
  if (refreshPromise) {
    await refreshPromise;
  }

  let result = await rawBaseQuery(args, api, extraOptions);

  if (!isAuthFailure(result.error)) {
    return result;
  }

  const state = api.getState() as AuthAwareState;
  const refreshToken = getStoredRefreshToken(state);

  if (!refreshToken) {
    clearStoredAuth();
    api.dispatch({ type: CLEAR_CREDENTIALS_ACTION });
    return result;
  }

  if (refreshPromise) {
    const refreshed = await refreshPromise;
    if (refreshed) {
      result = await rawBaseQuery(args, api, extraOptions);
    } else {
      clearStoredAuth();
      api.dispatch({ type: CLEAR_CREDENTIALS_ACTION });
    }
    return result;
  }

  refreshPromise = Promise.resolve(
    rawBaseQuery(
      {
        url: "/auth/refresh",
        method: "POST",
        body: { refresh_token: refreshToken }
      },
      api,
      extraOptions
    )
  ).then((refreshResult) => {
    if (!refreshResult.data) {
      clearStoredAuth();
      api.dispatch({ type: CLEAR_CREDENTIALS_ACTION });
      return false;
    }

    const responseData = refreshResult.data as ApiSuccessResponse<RefreshResponseDto>;
    const tokens = responseData.data.tokens;

    if (!tokens?.access_token || !tokens.refresh_token || !tokens.session_id) {
      clearStoredAuth();
      api.dispatch({ type: CLEAR_CREDENTIALS_ACTION });
      return false;
    }

    if (typeof window !== "undefined") {
      window.localStorage.setItem("access_token", tokens.access_token);
      window.localStorage.setItem("refresh_token", tokens.refresh_token);
      window.localStorage.setItem("session_id", tokens.session_id);
    }

    api.dispatch({
      type: SET_CREDENTIALS_ACTION,
      payload: {
        accessToken: tokens.access_token,
        refreshToken: tokens.refresh_token,
        sessionId: tokens.session_id,
        accessTokenExpiresAt: tokens.access_token_expires_at,
        refreshTokenExpiresAt: tokens.refresh_token_expires_at
      }
    });

    return true;
  }).finally(() => {
    refreshPromise = null;
  });

  const refreshed = await refreshPromise;
  if (refreshed) {
    result = await rawBaseQuery(args, api, extraOptions);
  }

  return result;
};

export const baseApi = createApi({
  reducerPath: "api",
  baseQuery: baseQueryWithAuthHandling,
  keepUnusedDataFor: 300,
  refetchOnMountOrArgChange: false,
  refetchOnFocus: false,
  refetchOnReconnect: false,
  tagTypes: [
    "Auth",
    "User",
    "Vacancy",
    "CandidateProfile",
    "RecruiterProfile",
    "Company",
    "Application",
    "SavedJob",
    "Notification",
    "Session",
    "TwoFactor",
    "Admin"
  ],
  endpoints: () => ({})
});
