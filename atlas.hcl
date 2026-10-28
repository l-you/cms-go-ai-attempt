env "local" {
  url = getenv("DATABASE_URL")
  dev = getenv("ATLAS_DEV_DATABASE_URL")
  migration {
    dir = "file://db/migrations"
  }
}

// CI URLs cannot be supplied by secrets or production configuration.
// PGPASSWORD authenticates only to the workflow's isolated PostgreSQL service.
env "ci" {
  url = "postgres://cms@postgres:5432/cms?sslmode=disable"
  dev = "postgres://cms@postgres:5432/atlas_dev?sslmode=disable"
  migration {
    dir = "file://db/migrations"
  }
}
