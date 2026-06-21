import { apiClient } from './client';
import type { User, UserListResponse } from '../types';

export interface ListUsersParams {
  page?: number;
  limit?: number;
  search?: string;
}

export async function listUsers(params: ListUsersParams = {}): Promise<UserListResponse> {
  const { data } = await apiClient.get<UserListResponse>('/users', {
    params: {
      page: params.page ?? 1,
      limit: params.limit ?? 20,
      ...(params.search ? { search: params.search } : {}),
    },
  });
  return data;
}

export async function getUser(id: string): Promise<User> {
  const { data } = await apiClient.get<User>(`/users/${id}`);
  return data;
}

export async function createUser(payload: {
  name: string;
  email: string;
  password: string;
}): Promise<User> {
  const { data } = await apiClient.post<User>('/users', payload);
  return data;
}

export async function updateUser(
  id: string,
  payload: { name: string; email: string; password?: string; role?: 'ADMIN' | 'SUPERADMIN' },
): Promise<User> {
  const { data } = await apiClient.put<User>(`/users/${id}`, payload);
  return data;
}

export async function deleteUser(id: string): Promise<void> {
  await apiClient.delete(`/users/${id}`);
}
