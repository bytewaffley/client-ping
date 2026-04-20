# Contributing to Go-Notion Contact Bridge 🤝

First of all, thank you for taking the time to contribute! This project aims to provide a lightweight and reliable contact backend solution for frontend developers.
As a contributor, please follow the guidelines below to maintain code quality and project consistency.

## Development Setup

1. **Prerequisites**: Make sure you have Go 1.26+ installed.
2. **Clone the Repository**:

   ```bash
   git clone https://github.com/wafley/client-ping.git
   cd client-ping
   ```
3. **Environment**: Copy `.env.example` to `.env` and fill in your Notion credentials for integration testing.

## Git Workflow

We use a branch-based workflow:

1. **Fork** this repository.
2. Create a new branch for your feature or bug fix:
   `git checkout -b feature/feature-name` or `git checkout -b fix/bug-name`
3. Make **commits** with descriptive messages (following [Conventional Commits](https://www.conventionalcommits.org/)):

   * `feat: ...` for new features
   * `fix: ...` for bug fixes
   * `docs: ...` for documentation changes
4. **Push** to your branch and open a **Pull Request**.

## Coding Standards

* **Clean Architecture**: Ensure new code follows the existing folder structure.

  * Entry point & routes in `cmd/`
  * Business logic in `internal/`
* **Concurrency**: If adding new workers, ensure there are no *race conditions*. Use `go test -race` to verify.
* **Formatting**: Always run `go fmt ./...` before committing.

## Testing Standards

We do not accept Pull Requests without tests.

* Ensure every new function has unit tests in `*_test.go` files.
* Use **mocking** if your feature interacts with external APIs or databases.
* **Coverage**: Aim to maintain or improve total coverage (currently ~90%).

Run tests with:

```bash
go test -v -cover ./...
```

## Reporting Issues

If you find a bug or have a feature request:

1. Check if the issue has already been reported.
2. If not, create a new issue with the appropriate label (`bug`, `enhancement`, or `question`).
3. Provide detailed steps to reproduce the issue.

---

Thank you for helping improve **Go-Notion Contact Bridge**!
