export type UserStatus = 'ACTIVE' | 'DELETED';
export type UserRole = 'ADMIN' | 'SUPERADMIN';

export interface User {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  status: UserStatus;
  created_at: string;
  updated_at: string;
}

export interface UserListResponse {
  items: User[];
  total: number;
  page: number;
  limit: number;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface AuditLogData {
  target_user_id?: string;
  target_email?: string;
  changes?: Record<string, unknown>;
  snapshot?: Record<string, unknown>;
}

export interface AuditLog {
  id: string;
  user_id: string;
  event: string;
  data: AuditLogData;
  created_at: string;
}

export interface LogListResponse {
  items: AuditLog[];
  total: number;
  page: number;
  limit: number;
}
