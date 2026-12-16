-- The same transfer db_usage counts, split by SQL statement (internal/db/meter.go, stmttally.go), so a month that
-- runs out of Neon's 5 GB says which statements spent it. A statement is its SQL text with whitespace collapsed and
-- cut at 200 characters, never its arguments; past 500 distinct texts a process adds the rest under
-- "(other statements)". Rows are only ever added to.
CREATE TABLE IF NOT EXISTS db_statement_usage (
    day       date   NOT NULL,
    source    text   NOT NULL,
    statement text   NOT NULL,
    bytes     bigint NOT NULL DEFAULT 0,
    calls     bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (day, source, statement)
);
