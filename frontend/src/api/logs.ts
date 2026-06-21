import { apiClient } from './client';
import type { AuditLog, LogListResponse } from '../types';

export interface ListLogsParams {
  page?: number;
  limit?: number;
  event?: string;
  search?: string;
}

export async function listLogs(params: ListLogsParams = {}): Promise<LogListResponse> {
  const { data } = await apiClient.get<LogListResponse>('/logs', {
    params: {
      page: params.page ?? 1,
      limit: params.limit ?? 20,
      ...(params.event ? { event: params.event } : {}),
      ...(params.search ? { search: params.search } : {}),
    },
  });
  return data;
}

export async function getLog(id: string): Promise<AuditLog> {
  const { data } = await apiClient.get<AuditLog>(`/logs/${id}`);
  return data;
}
