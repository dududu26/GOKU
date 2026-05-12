const bcrypt = require("bcryptjs");
const jwt = require("jsonwebtoken");

async function hashPassword(password) {
  const saltRounds = 12;
  return bcrypt.hash(password, saltRounds);
}

async function verifyPassword(password, passwordHash) {
  return bcrypt.compare(password, passwordHash);
}

function signJwt(payload, secret) {
  return jwt.sign(payload, secret, { expiresIn: "7d" });
}

function requireAuth(secret) {
  return (req, res, next) => {
    const header = req.headers.authorization || "";
    const token = header.startsWith("Bearer ") ? header.slice(7) : null;
    if (!token) return res.status(401).json({ error: "unauthorized" });
    try {
      req.auth = jwt.verify(token, secret);
      next();
    } catch {
      res.status(401).json({ error: "unauthorized" });
    }
  };
}

module.exports = { hashPassword, verifyPassword, signJwt, requireAuth };
