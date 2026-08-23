package store

// schema 定义全部 SQLite 表。migrate 使用 CREATE TABLE IF NOT EXISTS，
// 保证重启后表结构一致且不丢失数据。
const schema = `
CREATE TABLE IF NOT EXISTS sites (
	id          TEXT PRIMARY KEY,
	code        TEXT NOT NULL UNIQUE,
	name        TEXT NOT NULL,
	latitude    REAL NOT NULL,
	longitude   REAL NOT NULL,
	region      TEXT NOT NULL DEFAULT '',
	habitat     TEXT NOT NULL DEFAULT '',
	season_start TEXT NOT NULL DEFAULT '',
	season_end   TEXT NOT NULL DEFAULT '',
	min_visits  INTEGER NOT NULL DEFAULT 2,
	target_rounds INTEGER NOT NULL DEFAULT 1,
	boundary_area REAL NOT NULL DEFAULT 0,
	boundary_note TEXT NOT NULL DEFAULT '',
	state       TEXT NOT NULL DEFAULT 'pending',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS visits (
	id          TEXT PRIMARY KEY,
	site_id     TEXT NOT NULL REFERENCES sites(id),
	round       INTEGER NOT NULL,
	planned_date TEXT NOT NULL DEFAULT '',
	observed_at TEXT NOT NULL DEFAULT '',
	observer_id TEXT NOT NULL DEFAULT '',
	result      INTEGER NOT NULL DEFAULT 0,
	state       TEXT NOT NULL DEFAULT 'planned',
	fingerprint TEXT NOT NULL UNIQUE,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_visits_site ON visits(site_id);
CREATE INDEX IF NOT EXISTS idx_visits_round ON visits(round);

CREATE TABLE IF NOT EXISTS efforts (
	visit_id     TEXT PRIMARY KEY REFERENCES visits(id),
	minutes      INTEGER NOT NULL DEFAULT 0,
	distance_km  REAL NOT NULL DEFAULT 0,
	observers    INTEGER NOT NULL DEFAULT 0,
	method       TEXT NOT NULL DEFAULT '',
	coverage_percent REAL NOT NULL DEFAULT 0,
	note         TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS covariates (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	visit_id   TEXT NOT NULL REFERENCES visits(id),
	name       TEXT NOT NULL,
	value      REAL NOT NULL DEFAULT 0,
	unit       TEXT NOT NULL DEFAULT '',
	source     TEXT NOT NULL DEFAULT '',
	is_missing INTEGER NOT NULL DEFAULT 0,
	degraded   INTEGER NOT NULL DEFAULT 0,
	degrade_note TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_covariates_visit ON covariates(visit_id);

CREATE TABLE IF NOT EXISTS assumptions (
	id          TEXT PRIMARY KEY,
	version     INTEGER NOT NULL DEFAULT 1,
	site_id     TEXT NOT NULL REFERENCES sites(id),
	name        TEXT NOT NULL,
	desc        TEXT NOT NULL DEFAULT '',
	const_detect INTEGER NOT NULL DEFAULT 1,
	indep_visits INTEGER NOT NULL DEFAULT 1,
	season_window INTEGER NOT NULL DEFAULT 1,
	observer_cover INTEGER NOT NULL DEFAULT 1,
	no_covariate_gap INTEGER NOT NULL DEFAULT 1,
	state       TEXT NOT NULL DEFAULT 'draft',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_assumptions_site ON assumptions(site_id);

CREATE TABLE IF NOT EXISTS assumption_checks (
	id           TEXT PRIMARY KEY,
	assumption_id TEXT NOT NULL REFERENCES assumptions(id),
	check_name   TEXT NOT NULL,
	level        TEXT NOT NULL,
	detail       TEXT NOT NULL DEFAULT '',
	evidence     TEXT NOT NULL DEFAULT '',
	created_at   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_checks_assumption ON assumption_checks(assumption_id);

CREATE TABLE IF NOT EXISTS model_runs (
	id           TEXT PRIMARY KEY,
	assumption_id TEXT NOT NULL REFERENCES assumptions(id),
	site_id      TEXT NOT NULL REFERENCES sites(id),
	label        TEXT NOT NULL DEFAULT '',
	input_set_id TEXT NOT NULL DEFAULT '',
	seed         INTEGER NOT NULL DEFAULT 0,
	state        TEXT NOT NULL DEFAULT 'queued',
	fit_summary  TEXT NOT NULL DEFAULT '',
	reject_reason TEXT NOT NULL DEFAULT '',
	created_at   TEXT NOT NULL,
	fitted_at    TEXT,
	published_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_runs_site ON model_runs(site_id);
CREATE INDEX IF NOT EXISTS idx_runs_assumption ON model_runs(assumption_id);

CREATE TABLE IF NOT EXISTS exclusion_decisions (
	id         TEXT PRIMARY KEY,
	run_id     TEXT NOT NULL REFERENCES model_runs(id),
	visit_id   TEXT NOT NULL REFERENCES visits(id),
	reason     TEXT NOT NULL DEFAULT '',
	note       TEXT NOT NULL DEFAULT '',
	applied    INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	applied_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_exclusions_run ON exclusion_decisions(run_id);

CREATE TABLE IF NOT EXISTS publish_snapshots (
	run_id        TEXT PRIMARY KEY REFERENCES model_runs(id),
	input_set_id  TEXT NOT NULL,
	assumption_id TEXT NOT NULL,
	site_id       TEXT NOT NULL,
	seed          INTEGER NOT NULL,
	fit_summary   TEXT NOT NULL,
	exclusion_ids TEXT NOT NULL DEFAULT '',
	visit_ids     TEXT NOT NULL DEFAULT '',
	published_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS import_events (
	id         TEXT PRIMARY KEY,
	source     TEXT NOT NULL DEFAULT '',
	total      INTEGER NOT NULL DEFAULT 0,
	imported   INTEGER NOT NULL DEFAULT 0,
	skipped    INTEGER NOT NULL DEFAULT 0,
	rejected   INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS run_input_sets (
	input_set_id TEXT NOT NULL,
	visit_id     TEXT NOT NULL,
	PRIMARY KEY (input_set_id, visit_id)
);
CREATE INDEX IF NOT EXISTS idx_inputsets_visit ON run_input_sets(visit_id);

CREATE TABLE IF NOT EXISTS meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL DEFAULT ''
);
`
