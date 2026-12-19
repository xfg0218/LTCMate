// Playwright webServer: real API + disposable PostgreSQL + isolated Vite proxy.
// Never loads .env, reuses an existing server, or connects to an application DB.
const { spawn, spawnSync } = require('node:child_process');
const { mkdtempSync, openSync, closeSync, readFileSync, rmSync } = require('node:fs');
const { tmpdir } = require('node:os');
const path = require('node:path');
const net = require('node:net');
const { randomBytes } = require('node:crypto');
const { pathToFileURL } = require('node:url');
const { setTimeout: delay } = require('node:timers/promises');

const root = path.resolve(__dirname, '..');
const frontend = path.join(root, 'frontend');
const baseURL = new URL(process.env.E2E_BASE_URL || 'http://127.0.0.1:5175');
if (baseURL.protocol !== 'http:' || !['127.0.0.1', 'localhost'].includes(baseURL.hostname) ||
    !baseURL.port || baseURL.pathname !== '/' || baseURL.search || baseURL.hash || baseURL.username || baseURL.password) {
  throw new Error('E2E_BASE_URL must be an explicit local HTTP port, e.g. http://127.0.0.1:5175');
}
const temp = mkdtempSync(path.join(tmpdir(), 'ltcmate-e2e-'));
const dataDir = path.join(temp, 'postgres');
const backendLog = path.join(temp, 'backend.log');
const env = { PATH: process.env.PATH, HOME: process.env.HOME, TMPDIR: temp, LANG: 'C', LC_ALL: 'C' };
let pgctl, postgresStarted = false, backend, vite, closing;

function run(command, args, extra = {}) {
  const result = spawnSync(command, args, { cwd: temp, env, encoding: 'utf8', timeout: 120000, maxBuffer: 16 * 1024 * 1024, ...extra });
  if (result.error || result.status !== 0) {
    throw new Error(`${path.basename(command)} failed: ${result.error?.message || result.signal || result.status}\n${result.stdout || ''}\n${result.stderr || ''}`);
  }
  return result.stdout.trim();
}

async function reservePort() {
  const server = net.createServer();
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  const port = server.address().port;
  await new Promise((resolve, reject) => server.close(error => error ? reject(error) : resolve()));
  return port;
}

async function cleanup() {
  if (closing) return closing;
  closing = (async () => {
    await vite?.close();
    if (backend && backend.exitCode === null && backend.signalCode === null) {
      await new Promise(resolve => {
        const timer = setTimeout(() => backend.kill('SIGKILL'), 12000);
        backend.once('exit', () => { clearTimeout(timer); resolve(); });
        backend.kill('SIGTERM');
      });
    }
    if (postgresStarted) run(pgctl, ['-D', dataDir, '-m', 'immediate', '-w', 'stop']);
    // Only the directory returned by this process's mkdtemp is ever deleted.
    rmSync(temp, { recursive: true, force: true });
  })();
  return closing;
}

for (const signal of ['SIGINT', 'SIGTERM']) process.once(signal, () => {
  cleanup().then(() => process.exit(0), error => { console.error(error.message); process.exit(1); });
});

async function start() {
  const bindir = process.env.PG_BINDIR || run('pg_config', ['--bindir']);
  pgctl = path.join(bindir, 'pg_ctl');
  run(path.join(bindir, 'initdb'), ['-D', dataDir, '-U', 'ltc_e2e', '--auth-local=trust', '--auth-host=trust', '--no-locale', '-E', 'UTF8']);
  const dbPort = await reservePort();
  run(pgctl, ['-D', dataDir, '-l', path.join(temp, 'postgres.log'), '-o', `-h 127.0.0.1 -p ${dbPort} -k '' -F`, '-w', 'start']);
  postgresStarted = true;
  const connection = ['-h', '127.0.0.1', '-p', String(dbPort), '-U', 'ltc_e2e'];
  run(path.join(bindir, 'createdb'), [...connection, 'ltc_e2e']);
  const psql = args => {
    const label = args[0] === '-f' ? path.basename(args[1]) : 'isolated project seed';
    const started = Date.now();
    console.log(`[E2E database] applying ${label}`);
    const output = run(path.join(bindir, 'psql'), ['-X', '-q', ...connection, '-d', 'ltc_e2e', '-v', 'ON_ERROR_STOP=1', ...args]);
    console.log(`[E2E database] ${label} completed in ${Date.now() - started}ms`);
    return output;
  };
  const schema = path.join(root, 'sql/schema');
  psql(['-f', path.join(schema, '00_schema.sql')]);
  psql(['-f', path.join(schema, '01_seed.sql')]);
  psql(['-c', `
    DO $$ BEGIN
      IF NOT EXISTS (SELECT 1 FROM users WHERE username = 'admin')
        OR NOT EXISTS (SELECT 1 FROM contracts WHERE id = 'cont-001' AND customer_id = 'cust-001')
        OR NOT EXISTS (SELECT 1 FROM customers WHERE id = 'cust-001')
        OR NOT EXISTS (SELECT 1 FROM users WHERE id = 'user-pm') THEN
        RAISE EXCEPTION 'Required integration seed is missing';
      END IF;
    END $$;
    INSERT INTO projects (id, project_number, name, contract_id, customer_id, project_manager, project_type, status, budget_amount)
    VALUES ('e2e-project-001', 'E2E-PROJECT-001', 'E2E 华为云交付项目', 'cont-001', 'cust-001', 'user-pm', 'implementation', 'initiated', 3200000);
  `]);

  const binary = path.join(temp, 'ltcmate-server');
  run('go', ['build', '-o', binary, './cmd/server'], { cwd: path.join(root, 'backend') });
  const apiPort = await reservePort();
  const log = openSync(backendLog, 'w');
  backend = spawn(binary, [], {
    cwd: temp,
    env: {
      ...env, DB_HOST: '127.0.0.1', DB_PORT: String(dbPort), DB_USER: 'ltc_e2e', DB_NAME: 'ltc_e2e',
      DB_PASSWORD: randomBytes(24).toString('hex'), DB_SSLMODE: 'disable',
      PORT: String(apiPort), LTC_JWT_SECRET: randomBytes(32).toString('hex'), LTC_AES_KEY: randomBytes(16).toString('hex'),
      AUTOMIGRATE: '0', INIT_SQL: '0', DEMO_MODE: '0', CORS_ORIGINS: baseURL.origin,
    },
    stdio: ['ignore', log, log],
  });
  closeSync(log);
  backend.on('error', error => { console.error(error.message); process.exitCode = 1; });
  const deadline = Date.now() + 90000;
  let ready = false;
  while (Date.now() < deadline) {
    if (backend.exitCode !== null || backend.signalCode !== null) throw new Error('Isolated backend exited before readiness');
    try {
      const response = await fetch(`http://127.0.0.1:${apiPort}/health`, { signal: AbortSignal.timeout(2000) });
      if (response.ok && (await response.json()).status === 'ok') { ready = true; break; }
    } catch (error) {
      if (error.name !== 'TimeoutError' && error.cause?.code !== 'ECONNREFUSED') throw error;
    }
    await delay(100); // Bounded startup readiness polling, never a browser-test wait.
  }
  if (!ready) throw new Error('Isolated backend readiness timed out');
  const { createServer } = await import(pathToFileURL(path.join(frontend, 'node_modules/vite/dist/node/index.js')).href);
  vite = await createServer({
    root: frontend, configFile: path.join(frontend, 'vite.config.js'), envFile: false,
    server: {
      host: baseURL.hostname, port: Number(baseURL.port), strictPort: true,
      proxy: { '/api': { target: `http://127.0.0.1:${apiPort}`, changeOrigin: true } },
    },
  });
  await vite.listen();
  backend.once('exit', () => {
    if (!closing) { console.error('Isolated backend stopped unexpectedly'); cleanup().finally(() => process.exit(1)); }
  });
  console.log(`Isolated E2E ready at ${baseURL.origin} (temporary PostgreSQL; no application DB access)`);
}

start().catch(async error => {
  console.error(error.message);
  try { console.error(readFileSync(backendLog, 'utf8')); } catch { /* Backend may not have started. */ }
  try { await cleanup(); } catch (cleanupError) { console.error(cleanupError.message); }
  process.exit(1);
});
