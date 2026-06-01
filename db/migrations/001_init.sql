CREATE TABLE foods (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT    NOT NULL,
  calories    INTEGER NOT NULL,
  protein     INTEGER NOT NULL,
  carbs       INTEGER NOT NULL,
  fat         INTEGER NOT NULL,
  deleted_at  DATETIME
);

CREATE TABLE entries (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  food_id     INTEGER NOT NULL REFERENCES foods(id),
  grams       INTEGER NOT NULL,
  created_at  DATETIME NOT NULL DEFAULT (DATETIME('now','localtime'))
);
