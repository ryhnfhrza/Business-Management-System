import { Link, useNavigate } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { AlertCircle, Moon, Store, Sun } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PasswordInput } from '@/components/ui/password-input';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { useAppStore } from '@/stores/app-store';
import { useRegister } from '../hooks/use-auth';

const registerSchema = z
  .object({
    name: z.string().min(2, 'Nama minimal 2 karakter'),
    email: z.string().email('Format email tidak valid'),
    password: z.string().min(8, 'Password minimal 8 karakter'),
    password_confirmation: z.string().min(8, 'Konfirmasi password minimal 8 karakter'),
    business_name: z.string().min(2, 'Nama bisnis minimal 2 karakter'),
    business_category: z.string().min(1, 'Kategori bisnis wajib dipilih'),
    phone: z.string().optional(),
    address: z.string().optional(),
  })
  .refine((data) => data.password === data.password_confirmation, {
    message: 'Konfirmasi password tidak cocok',
    path: ['password_confirmation'],
  });

type RegisterValues = z.infer<typeof registerSchema>;

export function RegisterPage() {
  const navigate = useNavigate();
  const registerMutation = useRegister();
  const { theme, toggleTheme } = useAppStore();
  const { locale, toggleLocale, t } = useT();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      business_category: 'Retail',
    },
  });

  const onSubmit = async (values: RegisterValues) => {
    try {
      await registerMutation.mutateAsync(values);
      navigate('/app/dashboard', { replace: true });
    } catch {
      // Handled via registerMutation.error
    }
  };

  return (
    <div className="min-h-screen flex flex-col items-center justify-center bg-background text-foreground p-4 sm:p-8 relative">
      <div className="absolute right-4 top-4 flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={toggleLocale}
          className="h-9 px-3 font-mono text-xs"
        >
          {locale.toUpperCase()}
        </Button>
        <Button
          variant="ghost"
          size="icon"
          onClick={toggleTheme}
          aria-label={theme === 'dark' ? 'Aktifkan Light Mode' : 'Aktifkan Dark Mode'}
          className="min-h-[44px] min-w-[44px]"
        >
          {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
        </Button>
      </div>

      <Card variant="elevated" className="w-full max-w-xl">
        <CardHeader className="space-y-1.5">
          <div className="flex items-center gap-2.5 mb-1">
            <div className="h-9 w-9 rounded-full bg-primary text-primary-foreground flex items-center justify-center">
              <Store className="h-4 w-4" aria-hidden="true" />
            </div>
            <span className="font-display font-medium tracking-tight">{t.appName}</span>
          </div>
          <CardTitle className="text-[28px] font-medium">{t.auth.registerTitle}</CardTitle>
          <CardDescription>
            {t.auth.registerDesc}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
            {registerMutation.isError && (
              <div
                role="alert"
                className="flex items-start gap-2 rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive"
              >
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" aria-hidden="true" />
                <span>{getApiErrorMessage(registerMutation.error)}</span>
              </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="name">Nama Lengkap</Label>
                <Input
                  id="name"
                  {...register('name')}
                  placeholder="Budi Santoso"
                  aria-invalid={Boolean(errors.name)}
                />
                {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="email">Email</Label>
                <Input
                  id="email"
                  type="email"
                  {...register('email')}
                  placeholder="budi@tokomaju.com"
                  aria-invalid={Boolean(errors.email)}
                />
                {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="password">Password</Label>
                <PasswordInput
                  id="password"
                  {...register('password')}
                  placeholder="Minimal 8 karakter"
                  aria-invalid={Boolean(errors.password)}
                />
                {errors.password && (
                  <p className="text-xs text-destructive">{errors.password.message}</p>
                )}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="password_confirmation">Konfirmasi Password</Label>
                <PasswordInput
                  id="password_confirmation"
                  {...register('password_confirmation')}
                  placeholder="Ulangi password"
                  aria-invalid={Boolean(errors.password_confirmation)}
                />
                {errors.password_confirmation && (
                  <p className="text-xs text-destructive">{errors.password_confirmation.message}</p>
                )}
              </div>
            </div>

            <div className="border-t pt-4 grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="business_name">Nama Bisnis</Label>
                <Input
                  id="business_name"
                  {...register('business_name')}
                  placeholder="Toko Maju Jaya"
                  aria-invalid={Boolean(errors.business_name)}
                />
                {errors.business_name && (
                  <p className="text-xs text-destructive">{errors.business_name.message}</p>
                )}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="business_category">Kategori Bisnis</Label>
                <select
                  id="business_category"
                  {...register('business_category')}
                  className="flex h-11 w-full rounded-md border border-border bg-card px-3 py-2 text-sm"
                >
                  <option value="Retail">Retail / Toko</option>
                  <option value="F&B">Makanan &amp; Minuman</option>
                  <option value="Service">Jasa</option>
                  <option value="Other">Lainnya</option>
                </select>
                {errors.business_category && (
                  <p className="text-xs text-destructive">{errors.business_category.message}</p>
                )}
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="phone">No. Telepon (Opsional)</Label>
                <Input id="phone" {...register('phone')} placeholder="08123456789" />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="address">Alamat (Opsional)</Label>
                <Input id="address" {...register('address')} placeholder="Jl. Merdeka No. 1" />
              </div>
            </div>

            <Button type="submit" className="w-full min-h-[44px]" disabled={registerMutation.isPending}>
              {registerMutation.isPending ? t.auth.registering : t.auth.registerBtn}
            </Button>

            <p className="text-center text-sm text-muted-foreground pt-1">
              {t.auth.haveAccount}{' '}
              <Link to="/login" className="font-medium text-foreground underline underline-offset-4 hover:opacity-75">
                {t.auth.loginLink}
              </Link>
            </p>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
