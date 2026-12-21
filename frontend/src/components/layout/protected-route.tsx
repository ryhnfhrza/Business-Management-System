import { Navigate, Outlet } from 'react-router-dom';
import { ShieldAlert } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { useMe } from '@/features/auth/hooks/use-auth';

interface ProtectedRouteProps {
  requiredPermission?: string;
}

export function ProtectedRoute({ requiredPermission }: ProtectedRouteProps) {
  const { data: me, isLoading, isError } = useMe();

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center text-sm text-muted-foreground">
        Memuat sesi...
      </div>
    );
  }

  if (isError || !me?.user) {
    return <Navigate to="/login" replace />;
  }

  if (me.user.must_change_password) {
    return <Navigate to="/change-password" replace />;
  }

  if (requiredPermission && !me.active_permissions?.includes(requiredPermission)) {
    return (
      <div className="max-w-lg mx-auto mt-12">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-destructive">
              <ShieldAlert className="h-5 w-5" />
              <span>Akses Ditolak</span>
            </CardTitle>
          </CardHeader>
          <CardContent className="text-sm text-muted-foreground">
            Anda tidak memiliki izin ({requiredPermission}) untuk mengakses halaman ini.
          </CardContent>
        </Card>
      </div>
    );
  }

  return <Outlet />;
}
