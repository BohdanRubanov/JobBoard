const DEFAULT_API_BASE_URL = "http://localhost:8080/api/v1";

export function getApiBaseUrl(): string {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL?.trim();

  return (apiUrl || DEFAULT_API_BASE_URL).replace(/\/+$/, "");
}

export function getBackendOrigin(): string {
  return getApiBaseUrl().replace(/\/api\/v\d+\/?$/, "");
}

export function resolveBackendAssetUrl(url: string | null | undefined): string | undefined {
  if (!url) return undefined;
  if (url.startsWith("http://") || url.startsWith("https://")) return url;
  if (url.startsWith("blob:") || url.startsWith("data:")) return url;
  if (url.startsWith("/")) return getBackendOrigin() + url;
  return url;
}
