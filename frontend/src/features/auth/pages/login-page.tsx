import { useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { AlertCircle, Moon, Store, Sun } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PasswordInput } from '@/components/ui/password-input';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { useAppStore } from '@/stores/app-store';
import { useLogin, useMe } from '../hooks/use-auth';

const loginSchema = z.object({
  email: z.string().email('Format email tidak valid'),
  password: z.string().min(1, 'Password wajib diisi'),
});

type LoginValues = z.infer<typeof loginSchema>;

export function LoginPage() {
  const navigate = useNavigate();
  const { data: me } = useMe();
  const loginMutation = useLogin();
  const { theme, toggleTheme } = useAppStore();
  const { locale, toggleLocale, t } = useT();

  useEffect(() => {
    if (me?.user) {
      if (me.user.must_change_password) {
        navigate('/change-password', { replace: true });
      } else if (me.active_role === 'CASHIER') {
        navigate('/app/pos', { replace: true });
      } else {
        navigate('/app/dashboard', { replace: true });
      }
    }
  }, [me, navigate]);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (values: LoginValues) => {
    try {
      const res = await loginMutation.mutateAsync(values);
      if (res.user.must_change_password) {
        navigate('/change-password', { replace: true });
      } else {
        navigate('/app/dashboard', { replace: true });
      }
    } catch {
      // Handled via loginMutation.error
    }
  };

  return (
    <div className="min-h-screen grid lg:grid-cols-2 bg-background text-foreground">
      {/* Cinematic Night Track (DESIGN.md) */}
      <div className="hidden lg:flex flex-col justify-between bg-black text-white p-12 border-r border-zinc-900">
        <div className="flex items-center gap-3">
          <div className="h-10 w-10 rounded-full bg-white text-black flex items-center justify-center">
            <Store className="h-5 w-5" aria-hidden="true" />
          </div>
          <span className="font-display text-lg font-medium tracking-wide">{t.appName}</span>
        </div>

        <div className="max-w-lg space-y-6">
          <Badge variant="mint" className="uppercase tracking-[0.06em]">
            Commerce &amp; Ledger
          </Badge>
          <h1 className="font-display text-5xl font-light tracking-tight leading-[1.08]">
            {t.auth.heroHeadline}
          </h1>
          <p className="text-base text-zinc-400 leading-relaxed max-w-md">
            {t.auth.heroSub}
          </p>
        </div>

        <p className="text-xs text-zinc-500 tracking-wide">
          {t.auth.heroFooter}
        </p>
      </div>

      {/* Transactional Light/Cream Track */}
      <div className="relative flex flex-col items-center justify-center p-5 sm:p-8">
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
          >
            {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </Button>
        </div>

        <Card variant="elevated" className="w-full max-w-md">
          <CardHeader className="space-y-2">
            <div className="flex items-center gap-2.5 mb-2 lg:hidden">
              <div className="h-9 w-9 rounded-full bg-primary text-primary-foreground flex items-center justify-center">
                <Store className="h-4 w-4" aria-hidden="true" />
              </div>
              <span className="font-display font-medium">{t.appName}</span>
            </div>
            <CardTitle className="text-[28px] font-medium tracking-[0.015em]">{t.auth.loginTitle}</CardTitle>
            <CardDescription>{t.auth.loginDesc}</CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
              {loginMutation.isError && (
                <div
                  role="alert"
                  className="flex items-start gap-2 rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive"
                >
                  <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" aria-hidden="true" />
                  <span>{getApiErrorMessage(loginMutation.error)}</span>
                </div>
              )}

              <div className="space-y-1.5">
                <Label htmlFor="email">Email</Label>
                <Input
                  id="email"
                  type="email"
                  autoComplete="email"
                  {...register('email')}
                  placeholder="owner@tokosaya.com"
                  aria-invalid={Boolean(errors.email)}
                />
                {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="password">Password</Label>
                <PasswordInput
                  id="password"
                  autoComplete="current-password"
                  {...register('password')}
                  placeholder="••••••••"
                  aria-invalid={Boolean(errors.password)}
                />
                {errors.password && (
                  <p className="text-xs text-destructive">{errors.password.message}</p>
                )}
              </div>

              <Button type="submit" className="w-full" disabled={loginMutation.isPending}>
                {loginMutation.isPending ? t.auth.loggingIn : t.auth.loginBtn}
              </Button>

              <p className="text-center text-sm text-muted-foreground pt-2">
                {t.auth.noAccount}{' '}
                <Link to="/register" className="font-medium text-foreground underline underline-offset-4 hover:opacity-75">
                  {t.auth.registerLink}
                </Link>
              </p>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
