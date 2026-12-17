import type { ApiEnvelope } from "../domain/types";

const trimTrailingSlash = (value: string) => value.replace(/\/+$/, "");
const ensureLeadingSlash = (value: string) => (value.startsWith("/") ? value : `/${value}`);

const rawBase = import.meta.env.VITE_INTERNAL_API_BASE_URL ?? "";
const rawPrefix = import.meta.env.VITE_INTERNAL_API_PREFIX;

const INTERNAL_BASE = trimTrailingSlash(rawBase.trim());
const INTERNAL_PREFIX =
  rawPrefix === undefined
    ? "/internal/v1"
    : rawPrefix.trim() === ""
      ? ""
      : trimTrailingSlash(ensureLeadingSlash(rawPrefix.trim()));

export function buildInternalApiUrl(path: string): string {
  const normalizedPath = ensureLeadingSlash(path);
  return `${INTERNAL_BASE}${INTERNAL_PREFIX}${normalizedPath}`;
}

export async function request<T>(path: string, options: RequestInit = {}, token?: string): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(buildInternalApiUrl(path), { ...options, headers });
  const json = (await res.json()) as ApiEnvelope<T>;
  if (!res.ok || !json.success) {
    throw new Error(json.error?.message ?? `Permintaan gagal (${res.status})`);
  }
  return json.data as T;
}
