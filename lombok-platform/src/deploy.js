const fs = require("node:fs/promises");
const path = require("node:path");
const crypto = require("node:crypto");

async function ensureDir(dir) {
  await fs.mkdir(dir, { recursive: true });
}

async function writeFileAtomic(filePath, data) {
  const dir = path.dirname(filePath);
  await ensureDir(dir);
  const tmp = `${filePath}.tmp-${crypto.randomBytes(8).toString("hex")}`;
  await fs.writeFile(tmp, data);
  await fs.rename(tmp, filePath);
}

async function materializeDeployment({ db, projectId, deployId, baseDir }) {
  const files = db.prepare("SELECT path, content FROM project_files WHERE project_id = ?").all(projectId);

  const releaseRoot = path.join(baseDir, projectId, "releases", deployId, "public");
  await ensureDir(releaseRoot);

  for (const f of files) {
    const outPath = path.join(releaseRoot, f.path);
    await writeFileAtomic(outPath, Buffer.from(f.content));
  }

  const currentDir = path.join(baseDir, projectId, "current");
  await ensureDir(path.dirname(currentDir));
  await fs.rm(currentDir, { recursive: true, force: true });
  await fs.cp(releaseRoot, currentDir, { recursive: true });

  return { releaseRoot, currentDir };
}

module.exports = { materializeDeployment };
