import { create } from 'zustand';

export type ThemeMode = 'light' | 'dark';
export type LocaleMode = 'id' | 'en';

const THEME_STORAGE_KEY = 'kasir-theme';
const LOCALE_STORAGE_KEY = 'bms-locale';

function getInitialTheme(): ThemeMode {
  if (typeof window === 'undefined') return 'light';
  const stored = window.localStorage.getItem(THEME_STORAGE_KEY);
  if (stored === 'dark' || stored === 'light') {
    return stored;
  }
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function getInitialLocale(): LocaleMode {
  if (typeof window === 'undefined') return 'id';
  const stored = window.localStorage.getItem(LOCALE_STORAGE_KEY);
  if (stored === 'en' || stored === 'id') {
    return stored;
  }
  return 'id';
}

export function applyThemeToDocument(theme: ThemeMode) {
  if (typeof document === 'undefined') return;
  document.documentElement.classList.toggle('dark', theme === 'dark');
  if (typeof window !== 'undefined') {
    window.localStorage.setItem(THEME_STORAGE_KEY, theme);
  }
}

export function applyLocaleToDocument(locale: LocaleMode) {
  if (typeof document === 'undefined') return;
  document.documentElement.lang = locale;
  if (typeof window !== 'undefined') {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  }
}

const initialTheme = getInitialTheme();
applyThemeToDocument(initialTheme);
const initialLocale = getInitialLocale();
applyLocaleToDocument(initialLocale);

interface AppState {
  sidebarOpen: boolean;
  theme: ThemeMode;
  locale: LocaleMode;
  toggleSidebar: () => void;
  setSidebarOpen: (open: boolean) => void;
  toggleTheme: () => void;
  setTheme: (theme: ThemeMode) => void;
  toggleLocale: () => void;
  setLocale: (locale: LocaleMode) => void;
}

export const useAppStore = create<AppState>((set) => ({
  sidebarOpen: true,
  theme: initialTheme,
  locale: initialLocale,
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  setSidebarOpen: (open) => set({ sidebarOpen: open }),
  toggleTheme: () =>
    set((state) => {
      const next: ThemeMode = state.theme === 'dark' ? 'light' : 'dark';
      applyThemeToDocument(next);
      return { theme: next };
    }),
  setTheme: (theme) => {
    applyThemeToDocument(theme);
    set({ theme });
  },
  toggleLocale: () =>
    set((state) => {
      const next: LocaleMode = state.locale === 'id' ? 'en' : 'id';
      applyLocaleToDocument(next);
      return { locale: next };
    }),
  setLocale: (locale) => {
    applyLocaleToDocument(locale);
    set({ locale });
  },
}));
