"use client";

import { useEffect, useState } from "react";

import { getApiBaseUrl } from "@/shared/config/env";

export function useProtectedFileUrl(fileId?: string): string | undefined {
  const [fileUrl, setFileUrl] = useState<{ fileId: string; url: string }>();

  useEffect(() => {
    if (!fileId) {
      return;
    }

    const currentFileId = fileId;
    let revokedUrl: string | undefined;
    let cancelled = false;

    async function load() {
      const token = window.localStorage.getItem("access_token");
      const response = await fetch(`${getApiBaseUrl()}/files/${currentFileId}/download`, {
        headers: token ? { Authorization: `Bearer ${token}` } : undefined
      });
      if (!response.ok) {
        return;
      }
      const blob = await response.blob();
      if (cancelled) {
        return;
      }
      revokedUrl = window.URL.createObjectURL(blob);
      setFileUrl({ fileId: currentFileId, url: revokedUrl });
    }

    load().catch(() => undefined);

    return () => {
      cancelled = true;
      if (revokedUrl) {
        window.URL.revokeObjectURL(revokedUrl);
      }
    };
  }, [fileId]);

  if (!fileId || !fileUrl || fileUrl.fileId !== fileId) {
    return undefined;
  }

  return fileUrl.url;
}
