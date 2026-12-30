
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/adesh33UIUC/terrawatch/internal/database"
)

func main() {
    connString := "postgres://terrawatch:terrawatch_local_dev@127.0.0.1:5433/terrawatch?sslmode=disable"

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    db, err := database.Open(ctx, connString)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer db.Close()

    // Create migration tracking table.
    _, err = db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version TEXT PRIMARY KEY,
            applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
        )
    `)
    if err != nil {
        log.Fatalf("Failed to create migration tracking table: %v", err)
    }

    const version = "001_init"

    var exists bool
    err = db.QueryRowContext(
        ctx,
        "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)",
        version,
    ).Scan(&exists)
    if err != nil {
        log.Fatalf("Failed to check migration status: %v", err)
    }

    if exists {
        fmt.Printf("Migration %s already applied. Skipping.\n", version)
        return
    }

    migration, err := os.ReadFile("migrations/001_init.sql")
    if err != nil {
        log.Fatalf("Failed to read migration file: %v", err)
    }

    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        log.Fatalf("Failed to start migration transaction: %v", err)
    }
    defer tx.Rollback()

    if _, err := tx.ExecContext(ctx, string(migration)); err != nil {
        log.Fatalf("Failed to apply migration: %v", err)
    }

    _, err = tx.ExecContext(
        ctx,
        "INSERT INTO schema_migrations (version) VALUES ($1)",
        version,
    )
    if err != nil {
        log.Fatalf("Failed to record migration: %v", err)
    }

    if err := tx.Commit(); err != nil {
        log.Fatalf("Failed to commit migration: %v", err)
    }

    fmt.Printf("Successfully applied migration %s!\n", version)
}
