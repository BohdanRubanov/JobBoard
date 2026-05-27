import type { FetchBaseQueryError } from "@reduxjs/toolkit/query";
import type { SerializedError } from "@reduxjs/toolkit";

import type { ApiErrorResponse } from "@/shared/types/api";

function isFetchBaseQueryError(error: unknown): error is FetchBaseQueryError {
  return typeof error === "object" && error !== null && "status" in error;
}

function isSerializedError(error: unknown): error is SerializedError {
  return typeof error === "object" && error !== null && "message" in error;
}

function isApiErrorResponse(value: unknown): value is ApiErrorResponse {
  if (typeof value !== "object" || value === null || !("error" in value)) {
    return false;
  }

  const error = (value as { error?: unknown }).error;
  return typeof error === "object" && error !== null && "message" in error;
}

export function getApiErrorMessage(error: unknown): string {
  if (isFetchBaseQueryError(error)) {
    if (isApiErrorResponse(error.data)) {
      return error.data.error.message;
    }

    if (typeof error.data === "string") {
      return error.data;
    }

    return "Request failed. Please try again.";
  }

  if (isSerializedError(error) && error.message) {
    return error.message;
  }

  return "Something went wrong. Please try again.";
}

export function getApiErrorCode(error: unknown): string | null {
  if (!isFetchBaseQueryError(error) || !isApiErrorResponse(error.data)) {
    return null;
  }

  return error.data.error.code;
}

export function getPublicAuthFormErrorMessage(error: unknown): string {
  const message = getApiErrorMessage(error);
  const normalized = message.toLowerCase();

  if (
    getApiErrorCode(error) === "unauthorized" &&
    (normalized.includes("access token") || normalized.includes("session") || normalized.includes("authentication required"))
  ) {
    return "Request failed. Please try again.";
  }

  return message;
}

export function getApiErrorStatus(error: unknown): number | null {
  if (!isFetchBaseQueryError(error)) {
    return null;
  }

  return typeof error.status === "number" ? error.status : null;
}

export function getApiErrorDetails(error: unknown): Record<string, string> {
  if (!isFetchBaseQueryError(error) || !isApiErrorResponse(error.data)) {
    return {};
  }

  const details = error.data.error.details;
  if (!details) {
    return {};
  }

  return Object.fromEntries(
    Object.entries(details).map(([field, value]) => [field, String(value)])
  );
}
