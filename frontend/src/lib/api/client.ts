import type {
  AuthResponse,
  BirthDetail,
  BreedingStatus,
  LambOutcome,
  Sex,
  SheepStatus,
  BirthSummary,
  BreedingDetail,
  BreedingSummary,
  CalendarMonth,
  DashboardSummary,
  Page,
  Photo,
  Session,
  Settings,
  Sheep,
  SheepDetail,
  User,
} from "./types";

const API_BASE = "/api/v1";

const MUTATING_METHODS = new Set(["POST", "PUT", "PATCH", "DELETE"]);

/**
 * How long an identical submission reuses the same idempotency key. The key is
 * kept in memory rather than tied to one call, so a user who retries after a
 * network error or a lost response gets the original result instead of a
 * duplicate record. A changed payload produces a different signature, and so
 * a new key.
 */
const IDEMPOTENCY_WINDOW_MS = 5 * 60 * 1000;

const pendingIdempotencyKeys = new Map<string, { key: string; createdAt: number }>();

let accessToken: string | null = null;
let refreshPromise: Promise<AuthResponse | null> | null = null;

export const UNAUTHORIZED_EVENT = "sheep-manager:unauthorized";

function notifyUnauthorized(): void {
  accessToken = null;
  window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));
}

export function getAccessToken(): string | null {
  return accessToken;
}

export function setAccessToken(token: string | null): void {
  accessToken = token;
}

export class ApiError extends Error {
  status: number;
  code: string;
  fields?: Record<string, string>;
  details?: unknown;

  constructor(status: number, code: string, message: string, fields?: Record<string, string>, details?: unknown) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.fields = fields;
    this.details = details;
  }
}

function authHeaders(): Record<string, string> {
  return accessToken ? { Authorization: `Bearer ${accessToken}` } : {};
}

function newIdempotencyKey(): string {
  const webCrypto = globalThis.crypto;
  if (webCrypto?.randomUUID) return webCrypto.randomUUID();
  const bytes = new Uint8Array(16);
  if (webCrypto) {
    webCrypto.getRandomValues(bytes);
  } else {
    for (let i = 0; i < bytes.length; i += 1) bytes[i] = Math.floor(Math.random() * 256);
  }
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
}

function requestSignature(method: string, path: string, body: BodyInit | null | undefined): string {
  if (typeof body === "string") return `${method} ${path} ${body}`;
  if (body instanceof FormData) {
    const parts: string[] = [];
    body.forEach((value, name) => {
      if (typeof value === "string") {
        parts.push(`${name}=${value}`);
      } else {
        parts.push(`${name}=${value.name}:${value.size}:${value.lastModified}`);
      }
    });
    return `${method} ${path} ${parts.join("&")}`;
  }
  return `${method} ${path}`;
}

function idempotencyKeyFor(method: string, path: string, body: BodyInit | null | undefined): string {
  const signature = requestSignature(method, path, body);
  const now = Date.now();
  for (const [cached, entry] of pendingIdempotencyKeys) {
    if (now - entry.createdAt > IDEMPOTENCY_WINDOW_MS) pendingIdempotencyKeys.delete(cached);
  }
  const existing = pendingIdempotencyKeys.get(signature);
  if (existing) return existing.key;
  const key = newIdempotencyKey();
  pendingIdempotencyKeys.set(signature, { key, createdAt: now });
  return key;
}

function releaseIdempotencyKey(method: string, path: string, body: BodyInit | null | undefined): void {
  pendingIdempotencyKeys.delete(requestSignature(method, path, body));
}

async function parseError(response: Response): Promise<ApiError> {
  try {
    const body = await response.json();
    const error = body?.error ?? {};
    return new ApiError(
      response.status,
      error.code ?? "error",
      error.message ?? "请求失败",
      error.fields,
      error.details,
    );
  } catch {
    return new ApiError(response.status, "error", `请求失败 (${response.status})`);
  }
}

async function doRefresh(): Promise<AuthResponse | null> {
  try {
    const response = await fetch(`${API_BASE}/auth/refresh`, {
      method: "POST",
      credentials: "include",
    });
    if (!response.ok) return null;
    const body = (await response.json()) as AuthResponse;
    accessToken = body.access_token;
    return body;
  } catch {
    return null;
  }
}

/** Refreshes the access token once, sharing the in-flight request. */
export function refreshSession(): Promise<AuthResponse | null> {
  if (!refreshPromise) {
    refreshPromise = doRefresh().finally(() => {
      refreshPromise = null;
    });
  }
  return refreshPromise;
}

async function request<T>(
  path: string,
  init: RequestInit = {},
  allowRefresh = true,
  idempotencyKey?: string,
): Promise<T> {
  const method = (init.method ?? "GET").toUpperCase();
  const headers = new Headers(init.headers);
  if (accessToken) headers.set("Authorization", `Bearer ${accessToken}`);
  if (init.body && !(init.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }
  let key = idempotencyKey;
  const generatedKey = !key && MUTATING_METHODS.has(method) && !path.startsWith("/auth/");
  if (!key && generatedKey) key = idempotencyKeyFor(method, path, init.body ?? null);
  if (key) headers.set("Idempotency-Key", key);
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers,
    credentials: "include",
  });

  if (response.status === 401 && allowRefresh && !path.startsWith("/auth/login") && !path.startsWith("/auth/refresh")) {
    const refreshed = await refreshSession();
    if (refreshed) {
      const result = await request<T>(path, init, false, key);
      if (generatedKey) releaseIdempotencyKey(method, path, init.body ?? null);
      return result;
    }
    notifyUnauthorized();
  }
  if (!response.ok) {
    if (generatedKey) releaseIdempotencyKey(method, path, init.body ?? null);
    throw await parseError(response);
  }
  if (response.status === 204) {
    if (generatedKey) releaseIdempotencyKey(method, path, init.body ?? null);
    return undefined as T;
  }
  const result = (await response.json()) as T;
  if (generatedKey) releaseIdempotencyKey(method, path, init.body ?? null);
  return result;
}

function jsonBody(value: unknown): RequestInit {
  return { body: JSON.stringify(value) };
}

function query(params: Record<string, string | number | undefined | null>): string {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== "") search.set(key, String(value));
  });
  const encoded = search.toString();
  return encoded ? `?${encoded}` : "";
}

export async function login(username: string, password: string): Promise<AuthResponse> {
  const body = await request<AuthResponse>(
    "/auth/login",
    {
      method: "POST",
      ...jsonBody({ username, password, device_name: navigator.userAgent }),
    },
    false,
  );
  accessToken = body.access_token;
  return body;
}

export interface SetupStatus {
  required: boolean;
}

/** Reports whether the first-run administrator still needs to be created. */
export function setupStatus(): Promise<SetupStatus> {
  return request<SetupStatus>("/auth/setup", {}, false);
}

/** Creates the first administrator and signs it in. */
export async function setup(username: string, password: string): Promise<AuthResponse> {
  const body = await request<AuthResponse>(
    "/auth/setup",
    {
      method: "POST",
      ...jsonBody({ username, password, device_name: navigator.userAgent }),
    },
    false,
  );
  accessToken = body.access_token;
  return body;
}

export async function logout(): Promise<void> {
  try {
    await request<void>("/auth/logout", { method: "POST" }, false);
  } finally {
    accessToken = null;
  }
}

export function me(): Promise<User> {
  return request<User>("/auth/me");
}

export function listSessions(): Promise<{ items: Session[] }> {
  return request<{ items: Session[] }>("/auth/sessions");
}

export function revokeSession(id: string): Promise<void> {
  return request<void>(`/auth/sessions/${id}`, { method: "DELETE" });
}

export function dashboardSummary(): Promise<DashboardSummary> {
  return request<DashboardSummary>("/dashboard/summary");
}

export interface SheepQuery {
  status?: SheepStatus | "";
  sex?: Sex | "";
  q?: string;
  sort?: "code_asc" | "birth_asc" | "";
  limit?: number;
  offset?: number;
}

export function listSheep(params: SheepQuery = {}): Promise<Page<Sheep>> {
  return request<Page<Sheep>>(`/sheep${query({ ...params })}`);
}

export function getSheep(id: string): Promise<SheepDetail> {
  return request<SheepDetail>(`/sheep/${id}`);
}

export interface SheepInput {
  name?: string;
  sex: Sex;
  birth_date?: string | null;
  notes?: string;
}

export function createSheep(input: SheepInput): Promise<SheepDetail> {
  return request<SheepDetail>("/sheep", { method: "POST", ...jsonBody(input) });
}

export function updateSheep(id: string, input: SheepInput): Promise<SheepDetail> {
  return request<SheepDetail>(`/sheep/${id}`, { method: "PATCH", ...jsonBody(input) });
}

export function changeSheepStatus(
  id: string,
  input: { status: Exclude<SheepStatus, "active">; changed_date: string; notes?: string; force?: boolean },
): Promise<SheepDetail> {
  return request<SheepDetail>(`/sheep/${id}/status`, { method: "POST", ...jsonBody(input) });
}

export function listSheepPhotos(id: string): Promise<{ items: Photo[] }> {
  return request<{ items: Photo[] }>(`/sheep/${id}/photos`);
}

export function uploadPhoto(id: string, file: File): Promise<Photo> {
  const form = new FormData();
  form.append("photo", file);
  return request<Photo>(`/sheep/${id}/photos`, { method: "POST", body: form });
}

/**
 * Reports the photo already stored for this upload, if any. A slow upload can
 * lose its response after the backend committed the photo (the server drops the
 * connection, or the phone leaves the network), so the UI must check the stored
 * photos before telling the user the upload failed.
 */
export async function findUploadedPhoto(id: string, file: File, knownPhotoIds: string[] = []): Promise<Photo | null> {
  try {
    const { items } = await listSheepPhotos(id);
    const known = new Set(knownPhotoIds);
    const landed = items.filter((photo) => !known.has(photo.id));
    return landed.find((photo) => photo.original_name === file.name) ?? (knownPhotoIds.length === 0 ? landed[0] : undefined) ?? null;
  } catch {
    return null;
  }
}

export function setCurrentPhoto(sheepId: string, photoId: string): Promise<void> {
  return request<void>(`/sheep/${sheepId}/photos/${photoId}/current`, { method: "POST" });
}

export function deletePhoto(sheepId: string, photoId: string): Promise<void> {
  return request<void>(`/sheep/${sheepId}/photos/${photoId}`, { method: "DELETE" });
}

/** Fetches a private photo with the access token and returns its binary data. */
async function fetchPhotoFile(id: string, variant: "full" | "thumbnail"): Promise<Blob> {
  const path = variant === "thumbnail" ? `/photos/${id}/thumbnail` : `/photos/${id}`;
  let response = await fetch(`${API_BASE}${path}`, {
    headers: authHeaders(),
    credentials: "include",
  });
  if (response.status === 401) {
    const refreshed = await refreshSession();
    if (!refreshed) {
      notifyUnauthorized();
      throw new ApiError(401, "unauthorized", "登录状态已过期，请重新登录");
    }
    response = await fetch(`${API_BASE}${path}`, {
      headers: authHeaders(),
      credentials: "include",
    });
  }
  if (!response.ok) throw await parseError(response);
  return response.blob();
}

export function fetchPhoto(id: string): Promise<Blob> {
  return fetchPhotoFile(id, "full");
}

export function fetchPhotoThumbnail(id: string): Promise<Blob> {
  return fetchPhotoFile(id, "thumbnail");
}

export interface BreedingQuery {
  status?: BreedingStatus | "";
  sheep_id?: string;
  scope?: "active" | "all" | "";
  limit?: number;
  offset?: number;
}

export function listBreeding(params: BreedingQuery = {}): Promise<Page<BreedingSummary>> {
  return request<Page<BreedingSummary>>(`/breeding${query({ ...params })}`);
}

export function getBreeding(id: string): Promise<BreedingDetail> {
  return request<BreedingDetail>(`/breeding/${id}`);
}

export function createBreeding(input: {
  sheep_id: string;
  mating_date: string;
  gestation_days?: number;
  notes?: string;
}): Promise<{ record: BreedingDetail; warnings: string[] }> {
  return request<{ record: BreedingDetail; warnings: string[] }>("/breeding", {
    method: "POST",
    ...jsonBody(input),
  });
}

export function confirmBreeding(id: string): Promise<BreedingDetail> {
  return request<BreedingDetail>(`/breeding/${id}/confirm`, { method: "POST" });
}

export function markNotPregnant(id: string): Promise<BreedingDetail> {
  return request<BreedingDetail>(`/breeding/${id}/not-pregnant`, { method: "POST" });
}

export function cancelBreeding(id: string): Promise<BreedingDetail> {
  return request<BreedingDetail>(`/breeding/${id}/cancel`, { method: "POST" });
}

export function adjustDueDate(id: string, dueDate: string, reason: string): Promise<BreedingDetail> {
  return request<BreedingDetail>(`/breeding/${id}/due-date`, {
    method: "PATCH",
    ...jsonBody({ due_date: dueDate, reason }),
  });
}

export interface BirthQuery {
  sheep_id?: string;
  from?: string;
  to?: string;
  limit?: number;
  offset?: number;
}

export function listBirths(params: BirthQuery = {}): Promise<Page<BirthSummary>> {
  return request<Page<BirthSummary>>(`/births${query({ ...params })}`);
}

export function getBirth(id: string): Promise<BirthDetail> {
  return request<BirthDetail>(`/births/${id}`);
}

export interface LambInput {
  sex: Sex;
  outcome: LambOutcome;
  create_profile: boolean;
  name?: string;
  notes?: string;
}

export function createBirth(input: {
  breeding_record_id: string;
  actual_birth_date: string;
  notes?: string;
  lambs: LambInput[];
}): Promise<BirthDetail> {
  return request<BirthDetail>("/births", { method: "POST", ...jsonBody(input) });
}

export function createLambProfile(
  birthId: string,
  lambId: string,
  input: { name?: string; notes?: string },
): Promise<BirthDetail> {
  return request<BirthDetail>(`/births/${birthId}/lambs/${lambId}/profile`, {
    method: "POST",
    ...jsonBody(input),
  });
}

export function calendarMonth(month: string): Promise<CalendarMonth> {
  return request<CalendarMonth>(`/calendar${query({ month })}`);
}

export function getSettings(): Promise<Settings> {
  return request<Settings>("/settings");
}

export function updateSettings(settings: Settings): Promise<Settings> {
  return request<Settings>("/settings", { method: "PUT", ...jsonBody(settings) });
}
