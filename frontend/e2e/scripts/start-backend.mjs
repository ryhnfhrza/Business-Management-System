import fs from 'node:fs';
import path from 'node:path';
import { spawn } from 'node:child_process';

const rootDir = path.resolve(import.meta.dirname, '..', '..', '..');
const envTestPath = path.join(rootDir, '.env.test');

const envMap = {};
if (fs.existsSync(envTestPath)) {
  const raw = fs.readFileSync(envTestPath, 'utf8');
  for (const line of raw.split(/\r?\n/)) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith('#')) continue;
    const idx = trimmed.indexOf('=');
    if (idx === -1) continue;
    envMap[trimmed.slice(0, idx).trim()] = trimmed.slice(idx + 1).trim();
  }
}

const appEnv = process.env.APP_ENV || envMap.APP_ENV || 'test';
if (appEnv.toLowerCase() === 'production') {
  console.error('Refusing to start E2E backend with APP_ENV=production');
  process.exit(1);
}

const rawDsn = (process.env.TEST_DATABASE_URL || envMap.TEST_DATABASE_URL || '').replace(/^mysql:\/\//, '');
const m = rawDsn.match(/^([^:]+):([^@]+)@tcp\(([^:]+):(\d+)\)\/([^?]+)/);
if (!m) {
  console.error('TEST_DATABASE_URL (env or .env.test) is missing or invalid');
  process.exit(1);
}

const [, dbUser, dbPass, dbHost, dbPort, dbName] = m;
if (dbName !== 'business_management_test') {
  console.error(`Database isolation guard triggered: expected business_management_test, got ${dbName}`);
  process.exit(1);
}

const backendDir = path.join(rootDir, 'backend');
const child = spawn('go', ['run', './cmd/api'], {
  cwd: backendDir,
  stdio: 'inherit',
  env: {
    ...process.env,
    APP_ENV: 'test',
    APP_PORT: '18088',
    APP_NAME: 'business-management-saas-e2e',
    DATABASE_HOST: dbHost,
    DATABASE_PORT: dbPort,
    DATABASE_USER: dbUser,
    DATABASE_PASSWORD: dbPass,
    DATABASE_NAME: dbName,
    FRONTEND_URL: 'http://127.0.0.1:15173',
    SESSION_TTL_HOURS: '24',
  },
});

const shutdown = () => {
  if (!child.killed) {
    child.kill('SIGTERM');
  }
};
process.on('SIGINT', shutdown);
process.on('SIGTERM', shutdown);
child.on('exit', (code) => process.exit(code ?? 0));
