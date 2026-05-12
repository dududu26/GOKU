const path = require("node:path");

function sanitizeProjectPath(input) {
  if (typeof input !== "string") throw new Error("invalid_path");
  if (input.length < 1 || input.length > 256) throw new Error("invalid_path");
  if (input.includes("\u0000")) throw new Error("invalid_path");
  if (input.startsWith("/")) throw new Error("invalid_path");

  const normalized = path.posix.normalize(input);
  if (normalized === "." || normalized.startsWith("../") || normalized.includes("/../")) {
    throw new Error("invalid_path");
  }
  return normalized;
}

function isValidSlug(s) {
  if (typeof s !== "string") return false;
  if (s.length < 2 || s.length > 32) return false;
  return /^[a-z0-9-]+$/.test(s) && !s.startsWith("-") && !s.endsWith("-");
}

function isValidEmail(s) {
  if (typeof s !== "string") return false;
  if (s.length < 5 || s.length > 254) return false;
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(s);
}

module.exports = { sanitizeProjectPath, isValidSlug, isValidEmail };
