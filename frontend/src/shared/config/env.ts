const DEFAULT_API_BASE_URL = "http://localhost:8080/api/v1";

export function getApiBaseUrl(): string {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL?.trim();

  return (apiUrl || DEFAULT_API_BASE_URL).replace(/\/+$/, "");
}

export function getGoogleClientId(): string {
  return process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID?.trim() ?? "";
}
