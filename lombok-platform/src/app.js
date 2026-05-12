const express = require("express");
const crypto = require("node:crypto");
const { requireAuth, hashPassword, verifyPassword, signJwt } = require("./auth");
const { sanitizeProjectPath, isValidSlug, isValidEmail } = require("./validation");
const { materializeDeployment } = require("./deploy");

function nowIso() {
  return new Date().toISOString();
}

function newId() {
  return crypto.randomUUID();
}

function createApp({ db, jwtSecret, baseDir }) {
  const app = express();
  app.use(express.json({ limit: "12mb" }));

  const auth = requireAuth(jwtSecret);

  app.get("/health", (req, res) => res.json({ ok: true }));

  app.post("/auth/register", async (req, res) => {
    const { email, password, userSlug } = req.body || {};
    if (!isValidEmail(email)) return res.status(400).json({ error: "invalid_email" });
    if (typeof password !== "string" || password.length < 8) return res.status(400).json({ error: "invalid_password" });
    if (!isValidSlug(userSlug)) return res.status(400).json({ error: "invalid_user_slug" });

    const passwordHash = await hashPassword(password);
    const id = newId();

    try {
      db.prepare("INSERT INTO users (id, email, user_slug, password_hash, created_at) VALUES (?, ?, ?, ?, ?)")
        .run(id, String(email).toLowerCase(), String(userSlug), passwordHash, nowIso());
    } catch {
      return res.status(409).json({ error: "user_exists" });
    }

    const token = signJwt({ userId: id }, jwtSecret);
    res.json({ token });
  });

  app.post("/auth/login", async (req, res) => {
    const { email, password } = req.body || {};
    if (!isValidEmail(email)) return res.status(400).json({ error: "invalid_email" });
    if (typeof password !== "string") return res.status(400).json({ error: "invalid_password" });

    const row = db.prepare("SELECT id, password_hash FROM users WHERE email = ?").get(String(email).toLowerCase());
    if (!row) return res.status(401).json({ error: "invalid_credentials" });

    const ok = await verifyPassword(password, row.password_hash);
    if (!ok) return res.status(401).json({ error: "invalid_credentials" });

    const token = signJwt({ userId: row.id }, jwtSecret);
    res.json({ token });
  });

  function requireProjectOwner(projectId, userId) {
    const p = db.prepare("SELECT id FROM projects WHERE id = ? AND user_id = ?").get(projectId, userId);
    return !!p;
  }

  app.post("/projects", auth, (req, res) => {
    const { slug } = req.body || {};
    if (!isValidSlug(slug)) return res.status(400).json({ error: "invalid_project_slug" });

    const id = newId();
    try {
      db.prepare("INSERT INTO projects (id, user_id, slug, created_at) VALUES (?, ?, ?, ?)")
        .run(id, req.auth.userId, String(slug), nowIso());
    } catch {
      return res.status(409).json({ error: "project_exists" });
    }

    res.json({ id, slug: String(slug) });
  });

  app.put("/projects/:projectId/files", auth, (req, res) => {
    const { projectId } = req.params;
    if (!requireProjectOwner(projectId, req.auth.userId)) return res.status(404).json({ error: "project_not_found" });

    const { path, contentBase64, contentType } = req.body || {};

    let safePath;
    try {
      safePath = sanitizeProjectPath(path);
    } catch {
      return res.status(400).json({ error: "invalid_path" });
    }

    const buf = Buffer.from(String(contentBase64 || ""), "base64");
    const sizeBytes = buf.byteLength;

    const stmt = db.prepare(`
      INSERT INTO project_files (id, project_id, path, content, content_type, size_bytes, updated_at)
      VALUES (?, ?, ?, ?, ?, ?, ?)
      ON CONFLICT(project_id, path) DO UPDATE SET
        content = excluded.content,
        content_type = excluded.content_type,
        size_bytes = excluded.size_bytes,
        updated_at = excluded.updated_at
    `);

    const ts = nowIso();
    stmt.run(newId(), projectId, safePath, buf, String(contentType || "application/octet-stream"), sizeBytes, ts);
    res.json({ path: safePath, sizeBytes, updatedAt: ts });
  });

  app.post("/projects/:projectId/deploy", auth, async (req, res) => {
    const { projectId } = req.params;
    if (!requireProjectOwner(projectId, req.auth.userId)) return res.status(404).json({ error: "project_not_found" });

    const total = db.prepare("SELECT COALESCE(SUM(size_bytes), 0) AS total FROM project_files WHERE project_id = ?")
      .get(projectId).total;

    const deployId = newId();
    const note = (req.body && req.body.note) ? String(req.body.note) : null;

    db.prepare("INSERT INTO deployments (id, project_id, created_at, total_size_bytes, note) VALUES (?, ?, ?, ?, ?)")
      .run(deployId, projectId, nowIso(), total, note);

    const out = await materializeDeployment({ db, projectId, deployId, baseDir });
    res.json({ deployId, totalSizeBytes: total, localPath: out.currentDir, serveUrl: `http://127.0.0.1:8080/${projectId}/` });
  });

  return app;
}

module.exports = { createApp };
