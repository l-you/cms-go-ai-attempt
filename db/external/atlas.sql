-- sqlc-only projection of Atlas 1.3.0-owned metadata, verified against real PostgreSQL.
-- Atlas creates the full table; never apply this input file as an application migration.
CREATE SCHEMA atlas_schema_revisions;
CREATE TABLE atlas_schema_revisions.atlas_schema_revisions (
    version varchar NOT NULL PRIMARY KEY,
    applied bigint NOT NULL,
    total bigint NOT NULL,
    error text NULL
);
