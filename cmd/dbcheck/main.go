package main

import (
    "context"
    "fmt"
    "log"

    "github.com/adesh33UIUC/terrawatch/internal/database"
)

func main() {
    connString := "postgres://terrawatch:terrawatch_local_dev@127.0.0.1:5433/terrawatch?sslmode=disable"

    db, err := database.Open(context.Background(), connString)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    fmt.Println("Successfully connected to PostgreSQL!")
}