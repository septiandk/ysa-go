# YSA-Go (Yet Simple Application)

YSA-Go is an opinionated, high-performance modular application platform for Golang. It combines the speed of **GoFiber** and **pgx** with a structured, Laravel-like developer experience, enabling you to build scalable backend applications with ease.

## Philosophy

- **Simplicity**: Boilerplate is minimized. Configuration is centralized.
- **Performance**: Built on top of Fiber (fasthttp) and pgx (native PostgreSQL) for raw speed.
- **Modularity**: Domain logic is encapsulated in modules (e.g., Auth, Dashboard) that can be easily added or removed.
- **Single Binary**: All assets, including HTML templates and static files, are embedded into the final executable.

## Features

- **Blazing Fast**: Uses GoFiber web framework and pgx native PostgreSQL driver.
- **Modular Architecture**: Clean separation of concerns with a plugin-like module system.
- **CLI Tooling**: Built-in CLI for project scaffolding, migrations, and server management.
- **Authentication**: Integrated JWT authentication with robust RBAC (Roles & Permissions).
- **Admin Dashboard**: Pre-built, server-rendered admin panel for managing users and system settings.
- **Auto-TLS**: Automatic generation and management of self-signed certificates for local development.

## Installation

Currently, YSA-Go is installed by building from source:

1.  Clone the repository:
    ```bash
    git clone https://github.com/septiandk/ysa-go.git
    cd ysa-go
    ```

2.  Build the CLI tool:
    ```bash
    go build -o ysa.exe ./cmd/ysa/
    ```

3.  (Optional) Add the binary to your PATH or move it to a bin directory.

## Quick Start

### 1. Create a New Project

Scaffold a new application using the `new` command:

```bash
./ysa new my-app
cd my-app
```

This creates a new directory with a standard structure:
- `main.go`: Application entry point.
- `config.yml`: Configuration file.
- `go.mod`: Go module definition.

### 2. Configure Environment

Rename `.env.example` to `.env` (if applicable) or edit `config.yml` to set your database credentials:

```yaml
database:
  host: "localhost"
  user: "postgres"
  password: "password"
  name: "my_app_db"
```

### 3. Run Migrations

Apply the core database schema (Users, Roles, Permissions):

```bash
../ysa migrate
```

### 4. Start the Server

Launch the application:

```bash
../ysa run
```

Access the application at `http://localhost:3000`.

## Architecture Overview

YSA-Go follows a layered monolith architecture:

- **cmd/**: Entry points for the application (CLI commands).
- **internal/**:
    - **core/**: Core framework logic (App, Server, Database, Config).
    - **module/**: Module loading and registration system.
    - **cli/**: Command definitions (cobra).
- **modules/**: Domain-specific modules.
    - `ysa-auth`: Authentication logic and models.
    - `ysa-dashboard`: Admin UI.
    - `ysa-comp-profile`: Company settings.
- **web/**: Embedded frontend assets (HTML views, CSS, JS).

## CLI Reference

| Command | Description |
| :--- | :--- |
| `ysa new <name>` | Create a new project |
| `ysa run` | Start the server |
| `ysa migrate` | Run pending migrations |
| `ysa migrate:rollback` | Rollback the last batch of migrations |
| `ysa module:add <url>` | Install a module from a Git repository |
| `ysa https:generate` | Generate dev TLS certificates |

## License

This project is licensed under the MIT License.
