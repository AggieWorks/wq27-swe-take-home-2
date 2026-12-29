# Dibs API

Follow the [assessment README](../README.md) for setup, seeding and tests. The API uses Go, Gin and GORM. Startup applies embedded Goose migrations. Use only a fresh disposable local database.

## Folder Structure

```
internal/
└── adapter/
    └── store/
        └── postgres/
            ├── migrations/
            │   └── *.sql
            ├── repository/
            │   └── *.go
            ├── seed/
            │   └── *.sql
            └── db.go
```

-   `migrations` - contains migration files that define schema updates to the database such as new tables
-   `repository` - contains implementations of repository interfaces defined in `core/port`
-   `seed` - contains files to seed data into the database (used for development purposes)
-   `db.go` - contains logic to create a new Postgres service; handles migrations and creates a `*gorm.DB` instance that can be used by repositories
