# Contributing to Canon

Thank you for considering contributing to Canon! This document provides guidelines for contributing to the project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Development Workflow](#development-workflow)
- [Coding Standards](#coding-standards)
- [Commit Message Guidelines](#commit-message-guidelines)
- [Pull Request Process](#pull-request-process)
- [Testing](#testing)
- [Release Process](#release-process)

## Code of Conduct

Be respectful, professional, and inclusive. We welcome contributions from everyone.

## Getting Started

1. **Fork the repository** on GitHub
2. **Clone your fork** locally:
   ```bash
   git clone https://github.com/YOUR-USERNAME/canon.git
   cd canon
   ```
3. **Add upstream remote:**
   ```bash
   git remote add upstream https://github.com/aze3ma/canon.git
   ```

## Development Setup

### Prerequisites

- Go 1.25 or later
- Git
- golangci-lint (for linting)

### Install Dependencies

```bash
go mod download
```

### Build

```bash
go build -o canon ./cmd/canon
```

### Run Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -v -race -coverprofile=coverage.out ./...

# View coverage
go tool cover -html=coverage.out
```

### Lint

```bash
golangci-lint run
```

## Development Workflow

### 1. Create a Feature Branch

```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/your-bug-fix
```

### 2. Make Changes

- Follow the [Coding Standards](#coding-standards)
- Write tests for new functionality
- Update documentation as needed
- Run tests and linting locally

### 3. Commit Changes

Follow the [Commit Message Guidelines](#commit-message-guidelines):

```bash
git add .
git commit -m "feat(cli): add new command for X"
```

### 4. Keep Up to Date

```bash
git fetch upstream
git rebase upstream/main
```

### 5. Push to Your Fork

```bash
git push origin feature/your-feature-name
```

### 6. Open a Pull Request

- Go to GitHub and open a PR from your fork to `aze3ma/canon:main`
- Fill out the PR template
- Link any related issues

## Coding Standards

Canon follows Go best practices and specific software engineering principles.

### Key Principles

- **SOLID**: Single Responsibility, Open/Closed, Liskov Substitution, Interface Segregation, Dependency Inversion
- **KISS**: Keep it simple and deterministic
- **DRY**: Centralize common logic (validation helpers, UI utilities)
- **Separation of Concerns**: Each package has one clear responsibility

### Go Style

- **Format**: Always run `go fmt ./...` before committing
- **Naming**: Use `MixedCaps` not `snake_case`
- **Errors**: Handle all errors explicitly (no `_` for errors)
- **Comments**: Write doc comments for all exported items
- **Imports**: Standard library first, then third-party, then internal

### Package Responsibilities

| Package            | Responsibility              | Does NOT Handle                          |
| ------------------ | --------------------------- | ---------------------------------------- |
| `internal/core`    | Domain types and validation | File I/O, matching, UI                   |
| `internal/loader`  | Loading JSON from disk      | Validation, matching, formatting         |
| `internal/checker` | Token matching logic        | File loading, UI output                  |
| `internal/ui`      | Terminal styling            | Business logic, file I/O                 |
| `internal/cli`     | Orchestration and flags     | Core logic (delegates to other packages) |

### Example: Good CLI Command

```go
func runCheck(cmd *cobra.Command, args []string) error {
    // Delegate to appropriate packages
    canon, err := loader.LoadCanon(".canon")
    if err != nil { return err }

    findings, err := checker.Check(checkChange, canon)
    if err != nil { return err }

    output := ui.FormatFindings(findings)
    fmt.Println(output)

    return nil
}
```

## Commit Message Guidelines

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

### Types

- `feat`: New feature (triggers MINOR version bump)
- `fix`: Bug fix (triggers PATCH version bump)
- `docs`: Documentation only
- `style`: Code formatting (no logic changes)
- `refactor`: Code restructuring (no behavior change)
- `perf`: Performance improvement
- `test`: Adding or updating tests
- `chore`: Build tasks, dependencies, etc.

### Breaking Changes

Add `!` after type or `BREAKING CHANGE:` in footer (triggers MAJOR version bump):

```bash
feat!: change JSON output structure

BREAKING CHANGE: Decision JSON now uses snake_case instead of camelCase
```

### Examples

```bash
feat(cli): add import/export commands
fix(checker): correct exit code for soft violations
docs(readme): update installation instructions
perf(loader): optimize file loading (10x faster)
test(checker): add tests for tag matching
chore(deps): update lipgloss to v1.2.0
```

### Scope

Common scopes:

- `cli`: CLI commands and flags
- `core`: Domain types and validation
- `loader`: File loading
- `checker`: Matching logic
- `ui`: Terminal styling
- `deps`: Dependencies
- `ci`: CI/CD workflows

## Pull Request Process

### Before Submitting

1. **Run full test suite:**

   ```bash
   go test ./...
   golangci-lint run
   ```

2. **Verify no breaking changes** (unless intentional):

   ```bash
   # Test JSON output hasn't changed
   ./canon list --json > new.json
   diff old.json new.json
   ```

3. **Update documentation** if needed:
   - README.md for user-facing changes
   - CONTRIBUTING.md for development guidelines

### PR Template

Your PR should include:

- **Description**: What does this PR do?
- **Motivation**: Why is this change needed?
- **Testing**: How was this tested?
- **Breaking Changes**: Any breaking changes? (Yes/No)
- **Checklist**: See below

### PR Checklist

- [ ] Tests pass locally (`go test ./...`)
- [ ] Linting passes (`golangci-lint run`)
- [ ] Code is formatted (`go fmt ./...`)
- [ ] New code has tests
- [ ] Documentation updated if needed
- [ ] Commit messages follow guidelines
- [ ] No breaking changes (or documented if intentional)

### Review Process

1. A maintainer will review your PR
2. Address any feedback by pushing new commits to your branch
3. Once approved, your PR will be merged

## Testing

### Test Structure

```
internal/
├── core/
│   ├── decision.go
│   └── decision_test.go
├── checker/
│   ├── checker.go
│   ├── checker_test.go
│   └── testdata/
│       └── fixtures/
```

### Writing Tests

**Unit Tests** for pure functions:

```go
func TestTokenize(t *testing.T) {
    got := tokenize("Hello World")
    want := []string{"hello", "world"}
    if !reflect.DeepEqual(got, want) {
        t.Errorf("got %v, want %v", got, want)
    }
}
```

**Table-Driven Tests** for multiple cases:

```go
func TestValidate(t *testing.T) {
    tests := []struct {
        name    string
        input   Decision
        wantErr bool
    }{
        {"valid", Decision{ID: "d1", Severity: "hard"}, false},
        {"missing ID", Decision{Severity: "hard"}, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.input.Validate()
            if (err != nil) != tt.wantErr {
                t.Errorf("got error %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Test Coverage

- Aim for >50% coverage (CI will check this)
- Focus on critical paths and edge cases
- 100% coverage is not required

## Release Process

Releases are automated via GitHub Actions when you push a tag.

### Version Numbering

We follow [Semantic Versioning](https://semver.org/):

- **MAJOR**: Breaking changes (v1.0.0 → v2.0.0)
- **MINOR**: New features (v1.0.0 → v1.1.0)
- **PATCH**: Bug fixes (v1.0.0 → v1.0.1)

### Creating a Release

(Maintainers only)

1. Update version in `internal/cli/version.go`
2. Commit: `git commit -m "chore: bump version to v1.2.3"`
3. Tag: `git tag -a v1.2.3 -m "Release v1.2.3"`
4. Push: `git push origin v1.2.3`

GitHub Actions will:

- Run all tests
- Build binaries for all platforms
- Create GitHub release with changelog
- Publish Docker images

## Questions?

- **Bugs**: Open an [issue](https://github.com/aze3ma/canon/issues)
- **Features**: Open an issue for discussion first
- **Questions**: Check existing issues or open a new one

## License

By contributing, you agree that your contributions will be licensed under the same license as the project.

---

Thank you for contributing to Canon!
