# Go Todo App

A simple todo/task manager built with Go and vanilla JavaScript. Uses MySQL for storage and serves a static frontend from the same server.

## Stack

- **Backend** — Go (standard `net/http`)
- **Database** — MySQL
- **Frontend** — HTML, CSS, JavaScript (no frameworks)

## Project Structure

```
todo-app/
├── config/         # Database connection
├── controllers/    # HTTP handlers
├── env/            # Environment variables parsing
├── models/         # Todo struct
├── repository/     # SQL queries
├── public/         # Static frontend (index.html, style.css, script.js)
├── main.go
├── setup.sql       # Database setup script
└── .env            # Environment variables (create this)
```

## Getting Started

### 1. Database setup

Run `setup.sql` in your MySQL client:

```bash
mysql -u root -p < setup.sql
```

Or manually:

```sql
CREATE DATABASE todo_db;
USE todo_db;
CREATE TABLE todos (
  id        INT AUTO_INCREMENT PRIMARY KEY,
  title     VARCHAR(255) NOT NULL,
  completed TINYINT(1) DEFAULT 0
);
```

### 2. Configure credentials

Create a `.env` file in the root of the project and add your MySQL database credentials:

```env
DB_USER=root
DB_PASSWORD=your_password
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=todo_db
```

### 3. Run

```bash
go run main.go
```

Then open [http://localhost:8080](http://localhost:8080) in your browser.

## API Endpoints

| Method | URL | Description |
|--------|-----|-------------|
| `GET` | `/api/todos` | Get all todos |
| `POST` | `/api/todos` | Create a todo |
| `POST` | `/api/todos/update` | Toggle completed |
| `DELETE` | `/api/todos/delete?id=<id>` | Delete a todo |

## Features

- Add, complete, and delete tasks
- Filter by All / Active / Done
- Clear all completed tasks at once
- Keyboard shortcut: press **Enter** to add a task

## Testing

The project includes unit tests for the core components over the following layers, mocking external database interactions via `go-sqlmock`:
- **Repository layer** (`repository/todo_repo_test.go`): CRUD query verifications.
- **Controller layer** (`controllers/todo_controller_test.go`): API request/response format validation and integration handling via `net/http/httptest`.
- **Environment handlers** (`env/env_test.go`): Config loader sanity checks.

To run the full test suite, simply use:

```bash
go test ./... -v
```
