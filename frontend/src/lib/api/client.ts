import type {
  AuthResponse,
  BirthDetail,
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
import { photoThumbnailQueue } from "../photoQueue";

const API_BASE = "/api/v1";

let accessToken: string | null = null;
let refreshPromise: Promise<AuthResponse | null> | null = null;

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

async function request<T>(path: string, init: RequestInit = {}, allowRefresh = true): Promise<T> {
  const headers = new Headers(init.headers);
  if (accessToken) headers.set("Authorization", `Bearer ${accessToken}`);
  if (init.body && !(init.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers,
    credentials: "include",
  });

  if (response.status === 401 && allowRefresh && !path.startsWith("/auth/login") && !path.startsWith("/auth/refresh")) {
    const refreshed = await refreshSession();
    if (refreshed) return request<T>(path, init, false);
  }
  if (!response.ok) throw await parseError(response);
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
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
  status?: string;
  sex?: string;
  q?: string;
  sort?: string;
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
  sex: string;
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
  input: { status: string; changed_date: string; notes?: string; force?: boolean },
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

export function setCurrentPhoto(sheepId: string, photoId: string): Promise<void> {
  return request<void>(`/sheep/${sheepId}/photos/${photoId}/current`, { method: "POST" });
}

export function deletePhoto(sheepId: string, photoId: string): Promise<void> {
  return request<void>(`/sheep/${sheepId}/photos/${photoId}`, { method: "DELETE" });
}

export interface PhotoFetch {
  url: string;
}

/** Fetches a private photo with the access token and returns an object URL. */
async function fetchPhotoFile(id: string, variant: "full" | "thumbnail"): Promise<PhotoFetch> {
  const path = variant === "thumbnail" ? `/photos/${id}/thumbnail` : `/photos/${id}`;
  const response = await fetch(`${API_BASE}${path}`, {
    headers: authHeaders(),
    credentials: "include",
  });
  if (!response.ok) throw await parseError(response);
  return { url: URL.createObjectURL(await response.blob()) };
}

export function fetchPhoto(id: string): Promise<PhotoFetch> {
  return fetchPhotoFile(id, "full");
}

/** Fetches a thumbnail through the shared concurrency-limited queue. */
export function fetchPhotoThumbnail(id: string): Promise<PhotoFetch> {
  return photoThumbnailQueue.run(() => fetchPhotoFile(id, "thumbnail"));
}

export interface BreedingQuery {
  status?: string;
  sheep_id?: string;
  scope?: string;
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
  sex: string;
  outcome: string;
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
