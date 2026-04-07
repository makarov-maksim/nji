const API_BASE = '/api';

class ApiError extends Error {
  status: number;
  body: unknown;

  constructor(status: number, body: unknown) {
    super(`API error ${status}`);
    this.status = status;
    this.body = body;
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const url = `${API_BASE}${path}`;
  const headers: Record<string, string> = {
    ...(options.headers as Record<string, string>),
  };

  if (options.body && !(options.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json';
  }

  const res = await fetch(url, { ...options, headers, credentials: 'include' });

  if (!res.ok) {
    let body: unknown;
    try {
      body = await res.json();
    } catch {
      body = await res.text();
    }
    throw new ApiError(res.status, body);
  }

  if (res.status === 204) {
    return undefined as T;
  }

  const json = await res.json();
  // API wraps responses in {"data": ...} or {"data": ..., "meta": ...}
  if (json && typeof json === 'object' && 'data' in json) {
    // For list endpoints, attach meta to the result
    if ('meta' in json && Array.isArray(json.data)) {
      const result = json.data as T;
      (result as Record<string, unknown>)['_meta'] = json.meta;
      return result;
    }
    return json.data as T;
  }
  return json;
}

// Auth
export function login(email: string, password: string) {
  return request<{ token: string }>('/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

export function logout() {
  return request<void>('/v1/auth/logout', { method: 'POST' });
}

export function getMe() {
  return request<{ id: string; email: string; role: string }>('/v1/auth/me');
}

// Projects
export interface Project {
  id: string;
  name: string;
  display_name: string;
  status: string;
  git_url?: string;
  git_branch: string;
  node_version: string;
  port: number;
  build_command: string;
  last_deployed_at?: string;
  created_at: string;
  updated_at: string;
}

export function listProjects() {
  return request<Project[]>('/v1/projects');
}

export function createProject(data: Partial<Project>) {
  return request<Project>('/v1/projects', {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

export function getProject(id: string) {
  return request<Project>(`/v1/projects/${id}`);
}

export function updateProject(id: string, data: Partial<Project>) {
  return request<Project>(`/v1/projects/${id}`, {
    method: 'PUT',
    body: JSON.stringify(data),
  });
}

export function deleteProject(id: string) {
  return request<void>(`/v1/projects/${id}`, { method: 'DELETE' });
}

// Deployments
export interface Deployment {
  id: string;
  project_id: string;
  status: string;
  source: string;
  git_commit?: string;
  created_at: string;
  finished_at?: string;
  duration?: number;
}

export function listDeployments(projectID: string) {
  return request<Deployment[]>(`/v1/projects/${projectID}/deployments`);
}

export function triggerDeploy(projectID: string, data: { source?: string; git_ref?: string; image?: string }) {
  return request<Deployment>(`/v1/projects/${projectID}/deploy`, {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

export function uploadDeploy(projectID: string, file: File) {
  const formData = new FormData();
  formData.append('file', file);
  return request<Deployment>(`/v1/projects/${projectID}/deploy/upload`, {
    method: 'POST',
    body: formData,
  });
}

export function rollback(projectID: string, deploymentID: string) {
  return request<Deployment>(`/v1/projects/${projectID}/deployments/${deploymentID}/rollback`, {
    method: 'POST',
  });
}

// Environment Variables
export interface EnvVar {
  key: string;
  is_build_arg: boolean;
}

export function listEnvVars(projectID: string) {
  return request<EnvVar[]>(`/v1/projects/${projectID}/env`);
}

export function setEnvVars(projectID: string, vars: { key: string; value: string; is_build_arg: boolean }[]) {
  return request<void>(`/v1/projects/${projectID}/env`, {
    method: 'PUT',
    body: JSON.stringify({ env_vars: vars }),
  });
}

export function deleteEnvVar(projectID: string, key: string) {
  return request<void>(`/v1/projects/${projectID}/env/${key}`, { method: 'DELETE' });
}

// Domains
export interface Domain {
  id: string;
  domain: string;
  is_primary: boolean;
  ssl_status: string;
  created_at: string;
}

export function listDomains(projectID: string) {
  return request<Domain[]>(`/v1/projects/${projectID}/domains`);
}

export function addDomain(projectID: string, data: { domain: string; is_primary: boolean }) {
  return request<Domain>(`/v1/projects/${projectID}/domains`, {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

export function removeDomain(projectID: string, id: string) {
  return request<void>(`/v1/projects/${projectID}/domains/${id}`, { method: 'DELETE' });
}

// Metrics
export interface Metrics {
  cpu_percent: number;
  memory_usage: number;
  memory_limit: number;
  network_rx: number;
  network_tx: number;
}

export interface MetricsResponse {
  container_id: string;
  metrics: Metrics | null;
  history: unknown[];
}

export function getMetrics(projectID: string) {
  return request<MetricsResponse>(`/v1/projects/${projectID}/metrics`);
}

// Health
export interface HealthStatus {
  status: string;
  checks: Record<string, { status: string; message?: string }>;
}

export function getHealth(projectID: string) {
  return request<HealthStatus>(`/v1/projects/${projectID}/health`);
}

// API Keys
export interface ApiKey {
  id: string;
  name: string;
  prefix: string;
  created_at: string;
}

export function listApiKeys() {
  return request<ApiKey[]>('/v1/api-keys');
}

export function createApiKey(name: string) {
  return request<ApiKey & { key: string }>('/v1/api-keys', {
    method: 'POST',
    body: JSON.stringify({ name }),
  });
}

export function deleteApiKey(id: string) {
  return request<void>(`/v1/api-keys/${id}`, { method: 'DELETE' });
}

// Users
export interface User {
  id: string;
  email: string;
  role: string;
  created_at: string;
  updated_at: string;
}

export function listUsers() {
  return request<User[]>('/v1/users');
}

export function createUser(email: string, password: string, role?: string) {
  return request<User>('/v1/users', {
    method: 'POST',
    body: JSON.stringify({ email, password, role: role || 'admin' }),
  });
}

export function changePassword(userID: string, password: string) {
  return request<void>(`/v1/users/${userID}/password`, {
    method: 'PUT',
    body: JSON.stringify({ password }),
  });
}

export function deleteUser(userID: string) {
  return request<void>(`/v1/users/${userID}`, { method: 'DELETE' });
}

// Leads
export interface Lead {
  id: string;
  project_id: string;
  name: string;
  phone: string;
  custom_fields?: Record<string, unknown>;
  utm_source?: string;
  utm_medium?: string;
  utm_campaign?: string;
  utm_term?: string;
  utm_content?: string;
  created_at: string;
}

export function listLeads(projectID: string, params?: {
  date_from?: string;
  date_to?: string;
  page?: number;
  per_page?: number;
}) {
  const query = new URLSearchParams();
  if (params?.date_from) query.set('date_from', params.date_from);
  if (params?.date_to) query.set('date_to', params.date_to);
  if (params?.page) query.set('page', String(params.page));
  if (params?.per_page) query.set('per_page', String(params.per_page));
  const qs = query.toString();
  return request<Lead[]>(`/v1/projects/${projectID}/leads${qs ? '?' + qs : ''}`);
}

export function getLead(projectID: string, leadID: string) {
  return request<Lead>(`/v1/projects/${projectID}/leads/${leadID}`);
}

export function deleteLead(projectID: string, leadID: string) {
  return request<void>(`/v1/projects/${projectID}/leads/${leadID}`, { method: 'DELETE' });
}

export function getLeadCount(projectID: string) {
  return request<{ count: number }>(`/v1/projects/${projectID}/leads/count`);
}

export function exportLeadsURL(projectID: string, dateFrom?: string, dateTo?: string) {
  const query = new URLSearchParams();
  if (dateFrom) query.set('date_from', dateFrom);
  if (dateTo) query.set('date_to', dateTo);
  const qs = query.toString();
  return `/api/v1/projects/${projectID}/leads/export${qs ? '?' + qs : ''}`;
}

// Analytics
export interface AnalyticsOverview {
  total_sessions: number;
  total_pageviews: number;
  avg_duration_seconds: number;
  avg_scroll_depth: number;
  bounce_rate: number;
  conversion_rate: number;
}

export interface AnalyticsSession {
  id: string;
  session_id: string;
  visitor_id: string;
  page_url: string;
  page_title: string;
  device_type: string;
  browser: string;
  os: string;
  duration_seconds: number;
  max_scroll_depth: number;
  is_bounce: boolean;
  has_conversion: boolean;
  utm_source?: string;
  started_at: string;
}

export interface AnalyticsEvent {
  id: number;
  event_type: string;
  timestamp: string;
  element_selector: string;
  element_text: string;
  section_name: string;
  event_data: Record<string, unknown>;
}

export interface SectionAnalytics {
  name: string;
  selector: string;
  view_rate: number;
  avg_view_duration: number;
  click_rate: number;
  top_clicks: { selector: string; text: string; count: number }[];
}

export function getAnalyticsOverview(projectID: string, dateFrom?: string, dateTo?: string) {
  const q = new URLSearchParams();
  if (dateFrom) q.set('date_from', dateFrom);
  if (dateTo) q.set('date_to', dateTo);
  const qs = q.toString();
  return request<AnalyticsOverview>(`/v1/projects/${projectID}/analytics/overview${qs ? '?' + qs : ''}`);
}

export function listAnalyticsSessions(projectID: string, params?: {
  date_from?: string;
  date_to?: string;
  is_bounce?: boolean;
  has_conversion?: boolean;
  page?: number;
  per_page?: number;
}) {
  const q = new URLSearchParams();
  if (params?.date_from) q.set('date_from', params.date_from);
  if (params?.date_to) q.set('date_to', params.date_to);
  if (params?.is_bounce !== undefined) q.set('is_bounce', String(params.is_bounce));
  if (params?.has_conversion !== undefined) q.set('has_conversion', String(params.has_conversion));
  if (params?.page) q.set('page', String(params.page));
  if (params?.per_page) q.set('per_page', String(params.per_page));
  const qs = q.toString();
  return request<AnalyticsSession[]>(`/v1/projects/${projectID}/analytics/sessions${qs ? '?' + qs : ''}`);
}

export function getAnalyticsSession(projectID: string, sessionID: string) {
  return request<{ session: AnalyticsSession; events: AnalyticsEvent[] }>(
    `/v1/projects/${projectID}/analytics/sessions/${sessionID}`,
  );
}

export function getAnalyticsSections(projectID: string, dateFrom?: string, dateTo?: string) {
  const q = new URLSearchParams();
  if (dateFrom) q.set('date_from', dateFrom);
  if (dateTo) q.set('date_to', dateTo);
  const qs = q.toString();
  return request<SectionAnalytics[]>(`/v1/projects/${projectID}/analytics/sections${qs ? '?' + qs : ''}`);
}

export function getAnalyticsExportURL(projectID: string, dateFrom?: string, dateTo?: string) {
  const q = new URLSearchParams();
  if (dateFrom) q.set('date_from', dateFrom);
  if (dateTo) q.set('date_to', dateTo);
  const qs = q.toString();
  return `/api/v1/projects/${projectID}/analytics/export${qs ? '?' + qs : ''}`;
}
