require("dotenv").config();
const { createDb } = require("./db");
const { createApp } = require("./app");

const db = createDb(process.env.DATABASE_PATH);

const app = createApp({
  db,
  jwtSecret: process.env.JWT_SECRET,
  baseDir: process.env.SITES_BASE_DIR
});

const host = process.env.HOST || "127.0.0.1";
const port = Number(process.env.PORT || 3000);
app.listen(port, host);
