import { useEffect } from 'react';
import { Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { AlertCircle, CheckCircle2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { useMe, useUpdateProfile } from '../hooks/use-auth';

const profileSchema = z.object({
  name: z.string().min(2, 'Nama minimal 2 karakter'),
  avatar_url: z.string().url('URL tidak valid').optional().or(z.literal('')),
});

type ProfileValues = z.infer<typeof profileSchema>;

export function ProfilePage() {
  const { tr } = useT();
  const { data: me } = useMe();
  const updateMutation = useUpdateProfile();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<ProfileValues>({
    resolver: zodResolver(profileSchema),
  });

  useEffect(() => {
    if (me?.user) {
      reset({
        name: me.user.name,
        avatar_url: me.user.avatar_url || '',
      });
    }
  }, [me, reset]);

  const onSubmit = async (values: ProfileValues) => {
    await updateMutation.mutateAsync({
      name: values.name,
      avatar_url: values.avatar_url || null,
    });
  };

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Profil Pengguna', 'User Profile')}</h1>
          <p className="text-sm text-muted-foreground">{tr('Kelola informasi akun Anda', 'Manage your account details')}</p>
        </div>
        <Button asChild variant="outline">
          <Link to="/change-password">{tr('Ganti Password', 'Change Password')}</Link>
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{tr('Informasi Dasar', 'Basic Information')}</CardTitle>
          <CardDescription>Email: {me?.user.email}</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            {updateMutation.isError && (
              <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                <span>{getApiErrorMessage(updateMutation.error)}</span>
              </div>
            )}

            {updateMutation.isSuccess && (
              <div className="flex items-start gap-2 rounded-md border border-emerald-500/50 bg-emerald-500/10 p-3 text-sm text-emerald-700">
                <CheckCircle2 className="h-4 w-4 mt-0.5 shrink-0" />
                <span>Profil berhasil diperbarui.</span>
              </div>
            )}

            <div className="space-y-1">
              <label htmlFor="name" className="text-sm font-medium">
                {tr('Nama Lengkap', 'Full Name')}
              </label>
              <input
                id="name"
                {...register('name')}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              />
              {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
            </div>

            <div className="space-y-1">
              <label htmlFor="avatar_url" className="text-sm font-medium">
                URL Foto Profil (Opsional)
              </label>
              <input
                id="avatar_url"
                {...register('avatar_url')}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="https://..."
              />
              {errors.avatar_url && (
                <p className="text-xs text-destructive">{errors.avatar_url.message}</p>
              )}
            </div>

            <Button type="submit" disabled={updateMutation.isPending}>
              {updateMutation.isPending ? 'Menyimpan...' : 'Simpan Perubahan'}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
