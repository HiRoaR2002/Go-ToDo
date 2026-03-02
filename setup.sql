-- ============================================================
-- Taskflow Todo App — Database Setup
-- Run this against your MySQL server before starting the app.
-- ============================================================

-- 1. Create the database (if it doesn't exist)
CREATE DATABASE IF NOT EXISTS todo_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE todo_db;

-- 2. Create the todos table
CREATE TABLE IF NOT EXISTS todos (
  id        INT          NOT NULL AUTO_INCREMENT,
  title     VARCHAR(255) NOT NULL,
  completed TINYINT(1)   NOT NULL DEFAULT 0,
  created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. Optional: seed a few sample tasks to verify everything works
INSERT INTO todos (title, completed) VALUES
  ('Set up Go server',      1),
  ('Design the frontend',   1),
  ('Write the repository',  0),
  ('Build the API routes',  0),
  ('Deploy to production',  0);
