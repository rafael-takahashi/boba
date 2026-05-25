CREATE TABLE foods (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT    NOT NULL UNIQUE,
  calories    INTEGER NOT NULL,  -- per 100g
  protein     INTEGER NOT NULL,  -- per 100g
  carbs       INTEGER NOT NULL,  -- per 100g
  fat         INTEGER NOT NULL,  -- per 100g
  created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE entries (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  food_id     INTEGER NOT NULL REFERENCES foods(id),
  grams       INTEGER NOT NULL,
  logged_at   DATE    NOT NULL DEFAULT (date('now')),
  created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX entries_logged_at_idx ON entries(logged_at);
CREATE INDEX entries_food_id_idx   ON entries(food_id);
