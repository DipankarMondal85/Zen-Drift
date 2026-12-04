// Emberfall — Express app: static game files plus the Hall of Legends API.
//
// This module only builds the app; it never calls listen(). Vercel runs it as a
// serverless function (see vercel.json) and server.js runs it locally.

import express from 'express';
import pg from 'pg';
import dotenv from 'dotenv';
import path from 'path';
import { fileURLToPath } from 'url';
import rateLimit from 'express-rate-limit';
import validator from 'validator';

dotenv.config();

const app = express();
const { Pool } = pg;

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

/**
 * SSL is on by default (Neon requires it). A URL with sslmode=disable turns it
 * off, which is what a local or Docker PostgreSQL needs.
 */
function buildPoolConfig(rawUrl) {
  if (!rawUrl) return null;
  const url = new URL(rawUrl);
  const sslmode = url.searchParams.get('sslmode');
  url.searchParams.delete('sslmode');
  url.searchParams.delete('uselibpqcompat');
  const sslOff = sslmode === 'disable' || sslmode === 'false';
  return { connectionString: url.toString(), ssl: sslOff ? false : { rejectUnauthorized: false } };
}

const poolConfig = buildPoolConfig(process.env.DATABASE_URL);
const pool = poolConfig ? new Pool({ ...poolConfig, max: 5 }) : null;

if (!pool) {
  console.warn('DATABASE_URL is not set — the game plays, but the Hall of Legends stays empty.');
}

app.use(express.json({ limit: '8kb' }));
app.use(express.static(path.join(__dirname, '../public')));

const writeLimiter = rateLimit({
  windowMs: 60 * 1000,
  max: 20,
  standardHeaders: true,
  legacyHeaders: false,
  message: { error: 'Too many requests, please slow down.' },
});

const readLimiter = rateLimit({
  windowMs: 60 * 1000,
  max: 120,
  standardHeaders: true,
  legacyHeaders: false,
  message: { error: 'Rate limit exceeded.' },
});

let schemaReady = null;
function ensureSchema() {
  if (!pool) return Promise.reject(new Error('No database configured'));
  if (!schemaReady) {
    schemaReady = pool
      .query(`
        CREATE TABLE IF NOT EXISTS legends (
          id SERIAL PRIMARY KEY,
          hero_name VARCHAR(40) NOT NULL,
          level INTEGER NOT NULL,
          run_seconds INTEGER NOT NULL,
          kills INTEGER NOT NULL DEFAULT 0,
          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );
      `)
      .catch((err) => {
        schemaReady = null; // let the next request try again
        throw err;
      });
  }
  return schemaReady;
}

app.get('/', (req, res) => {
  res.sendFile(path.join(__dirname, '../public', 'index.html'));
});

app.get('/api/health', readLimiter, async (req, res) => {
  if (!pool) return res.status(503).json({ ok: false, db: false, reason: 'DATABASE_URL missing' });
  try {
    await ensureSchema();
    await pool.query('SELECT 1');
    return res.json({ ok: true, db: true });
  } catch (err) {
    return res.status(503).json({ ok: false, db: false, reason: err.message });
  }
});

app.get('/api/legends', readLimiter, async (req, res) => {
  if (!pool) return res.json([]);
  try {
    await ensureSchema();
    const result = await pool.query(
      'SELECT hero_name, level, run_seconds, kills FROM legends ORDER BY run_seconds ASC, level DESC LIMIT 10',
    );
    return res.json(result.rows);
  } catch (err) {
    console.error('Legends read failed:', err.message);
    return res.status(500).json({ error: 'Internal server error' });
  }
});

app.post('/api/legends', writeLimiter, async (req, res) => {
  if (!pool) return res.status(503).json({ error: 'Hall of Legends is not configured' });

  const body = req.body || {};
  const name = validator.escape(String(body.heroName || '').trim());
  if (!validator.isLength(name, { min: 1, max: 16 })) {
    return res.status(400).json({ error: 'Hero name must be 1-16 characters' });
  }

  const level = Number(body.level);
  const runSeconds = Number(body.runSeconds);
  const kills = Number(body.kills ?? 0);
  if (!Number.isInteger(level) || level < 1 || level > 99) {
    return res.status(400).json({ error: 'Invalid level' });
  }
  if (!Number.isInteger(runSeconds) || runSeconds < 0 || runSeconds > 86400) {
    return res.status(400).json({ error: 'Invalid run time' });
  }
  if (!Number.isInteger(kills) || kills < 0 || kills > 100000) {
    return res.status(400).json({ error: 'Invalid kill count' });
  }

  try {
    await ensureSchema();
    const result = await pool.query(
      'INSERT INTO legends (hero_name, level, run_seconds, kills) VALUES ($1, $2, $3, $4) RETURNING id',
      [name, level, runSeconds, kills],
    );
    return res.json({ success: true, id: result.rows[0].id });
  } catch (err) {
    console.error('Legends write failed:', err.message);
    return res.status(500).json({ error: 'Internal server error' });
  }
});

export default app;
