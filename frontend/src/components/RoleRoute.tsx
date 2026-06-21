import { Navigate, Outlet } from 'react-router-dom';
import { useAuth } from '../hooks/useAuth';
import type { UserRole } from '../types';

interface RoleRouteProps {
  allowed: UserRole[];
  redirectTo?: string;
}

export function RoleRoute({ allowed, redirectTo = '/users' }: RoleRouteProps) {
  const { user } = useAuth();

  if (!user || !allowed.includes(user.role)) {
    return <Navigate to={redirectTo} replace />;
  }

  return <Outlet />;
}
