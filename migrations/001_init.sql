CREATE TABLE projects (
  id                 INTEGER PRIMARY KEY,
  key                TEXT NOT NULL COLLATE NOCASE UNIQUE,
  name               TEXT NOT NULL,
  description        TEXT NOT NULL DEFAULT '',
  archived           INTEGER NOT NULL DEFAULT 0,
  next_issue_number  INTEGER NOT NULL DEFAULT 1,
  created_at         TEXT NOT NULL,
  updated_at         TEXT NOT NULL,
  CHECK (key GLOB '[A-Za-z][A-Za-z0-9]*' AND length(key) BETWEEN 1 AND 10)
);

CREATE TABLE issues (
  id           INTEGER PRIMARY KEY,
  project_id   INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  number       INTEGER NOT NULL,
  title        TEXT NOT NULL,
  description  TEXT NOT NULL DEFAULT '',
  status       TEXT NOT NULL DEFAULT 'todo'
               CHECK (status IN ('backlog','todo','in_progress','done','cancelled')),
  priority     TEXT NOT NULL DEFAULT 'none'
               CHECK (priority IN ('none','low','med','high','urgent')),
  due_on       TEXT,
  completed_at TEXT,
  created_at   TEXT NOT NULL,
  updated_at   TEXT NOT NULL,
  UNIQUE (project_id, number)
);

CREATE INDEX issues_status_idx ON issues(status);
CREATE INDEX issues_project_status_idx ON issues(project_id, status);
CREATE INDEX issues_due_idx ON issues(due_on);

CREATE TABLE labels (
  id   INTEGER PRIMARY KEY,
  name TEXT NOT NULL COLLATE NOCASE UNIQUE
);

CREATE TABLE issue_labels (
  issue_id INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  label_id INTEGER NOT NULL REFERENCES labels(id) ON DELETE CASCADE,
  PRIMARY KEY (issue_id, label_id)
);

CREATE TABLE comments (
  id         INTEGER PRIMARY KEY,
  issue_id   INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  body       TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (length(trim(body)) > 0)
);

CREATE INDEX comments_issue_idx ON comments(issue_id, id);

-- schema_migrations is owned by the migration runner (internal/store/migrate.go)
