# YSA-Go Implementation Notes

## Architecture
YSA-Go is a modular monolith built on GoFiber and PostgreSQL (pgx). It follows a layered architecture:

- **cmd/**: Entry points (CLI).
- **internal/core/**: Framework core (App, Config, Server, Database, Middleware).
- **internal/module/**: Module system (Registry, Loader).
- **modules/**: Domain modules (Auth, Dashboard, etc.).

## Key Decisions

1. **Native pgx**: We use `jackc/pgx/v5` native interface for maximum performance and features, skipping `database/sql`.
2. **Global Config**: `viper` is used for configuration, loaded once at startup.
3. **Embedded Assets**: `web/` assets and `templates/` are embedded in the binary using `go:embed`.
4. **No ORM**: We use raw SQL with repository pattern. `sqlc` is recommended for future development but not enforced in the core framework yet (hand-written migrations for now).

## Modules

### ysa-auth
- **Responsibility**: Authentication, JWT tokens, RBAC.
- **Models**: User, Role, Permission.
- **Middleware**: `JWTMiddleware`, `RequireRole`, `RequirePermission`.

### ysa-dashboard
- **Responsibility**: Admin UI for managing users and roles.
- **Routes**: `/dashboard/*`

### ysa-comp-profile
- **Responsibility**: Managing company branding and contact info.

## CLI Reference

- `ysa new <project>`: Scaffolds a new project.
- `ysa run`: Starts the server.
- `ysa migrate`: Runs pending migrations.
- `ysa module:add <url>`: Installs a module from Git.
- `ysa https:generate`: Generates dev certificates.
