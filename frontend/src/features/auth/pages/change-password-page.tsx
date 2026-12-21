import { useNavigate } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { AlertCircle, CheckCircle2, KeyRound } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { PasswordInput } from '@/components/ui/password-input';
import { getApiErrorMessage } from '@/lib/api-client';
import { useChangePassword, useLogout, useMe } from '../hooks/use-auth';

const changePwdSchema = z
  .object({
    old_password: z.string().min(1, 'Password saat ini wajib diisi'),
    new_password: z.string().min(8, 'Password baru minimal 8 karakter'),
    new_password_confirmation: z.string().min(8, 'Konfirmasi password minimal 8 karakter'),
  })
  .refine((data) => data.new_password === data.new_password_confirmation, {
    message: 'Konfirmasi password baru tidak cocok',
    path: ['new_password_confirmation'],
  });

type ChangePwdValues = z.infer<typeof changePwdSchema>;

export function ChangePasswordPage() {
  const navigate = useNavigate();
  const { data: me } = useMe();
  const changePwdMutation = useChangePassword();
  const logoutMutation = useLogout();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<ChangePwdValues>({
    resolver: zodResolver(changePwdSchema),
  });

  const onSubmit = async (values: ChangePwdValues) => {
    try {
      await changePwdMutation.mutateAsync(values);
      reset();
      if (me?.active_role === 'CASHIER') {
        navigate('/app/pos', { replace: true });
      } else {
        navigate('/app/dashboard', { replace: true });
      }
    } catch {
      // Handled by changePwdMutation.error
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-background text-foreground p-4">
      <Card className="w-full max-w-md">
        <CardHeader>
          <div className="flex items-center gap-2.5">
            <div className="h-9 w-9 rounded-lg bg-primary/10 text-primary flex items-center justify-center">
              <KeyRound className="h-5 w-5" aria-hidden="true" />
            </div>
            <CardTitle>Ganti Password</CardTitle>
          </div>
          <CardDescription>
            {me?.user.must_change_password
              ? 'Untuk keamanan, Anda wajib mengganti password sementara sebelum menggunakan aplikasi.'
              : 'Perbarui password akun Anda secara berkala.'}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
            {changePwdMutation.isError && (
              <div
                role="alert"
                className="flex items-start gap-2 rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive"
              >
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" aria-hidden="true" />
                <span>{getApiErrorMessage(changePwdMutation.error)}</span>
              </div>
            )}

            {changePwdMutation.isSuccess && (
              <div
                role="status"
                className="flex items-start gap-2 rounded-lg border border-emerald-500/40 bg-emerald-500/10 p-3 text-sm text-emerald-700 dark:text-emerald-300"
              >
                <CheckCircle2 className="h-4 w-4 mt-0.5 shrink-0" aria-hidden="true" />
                <span>Password berhasil diperbarui.</span>
              </div>
            )}

            <div className="space-y-1.5">
              <Label htmlFor="old_password">Password Saat Ini</Label>
              <PasswordInput
                id="old_password"
                {...register('old_password')}
                aria-invalid={Boolean(errors.old_password)}
              />
              {errors.old_password && (
                <p className="text-xs text-destructive">{errors.old_password.message}</p>
              )}
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="new_password">Password Baru</Label>
              <PasswordInput
                id="new_password"
                {...register('new_password')}
                aria-invalid={Boolean(errors.new_password)}
              />
              {errors.new_password && (
                <p className="text-xs text-destructive">{errors.new_password.message}</p>
              )}
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="new_password_confirmation">Konfirmasi Password Baru</Label>
              <PasswordInput
                id="new_password_confirmation"
                {...register('new_password_confirmation')}
                aria-invalid={Boolean(errors.new_password_confirmation)}
              />
              {errors.new_password_confirmation && (
                <p className="text-xs text-destructive">
                  {errors.new_password_confirmation.message}
                </p>
              )}
            </div>

            <div className="flex gap-2 pt-1">
              <Button type="submit" className="flex-1 min-h-[44px]" disabled={changePwdMutation.isPending}>
                {changePwdMutation.isPending ? 'Menyimpan...' : 'Simpan Password'}
              </Button>
              {!me?.user.must_change_password ? (
                <Button type="button" variant="outline" className="min-h-[44px]" onClick={() => navigate(-1)}>
                  Batal
                </Button>
              ) : (
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-[44px]"
                  onClick={async () => {
                    await logoutMutation.mutateAsync();
                    navigate('/login', { replace: true });
                  }}
                >
                  Keluar
                </Button>
              )}
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
