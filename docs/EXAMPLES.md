# Canon Usage Examples

This guide provides comprehensive examples of using Canon to enforce architectural decisions, invariants, and constraints in your projects.

## Table of Contents

- [Getting Started](#getting-started)
- [Basic Workflow](#basic-workflow)
- [Defining Rules](#defining-rules)
  - [Architectural Decisions](#architectural-decisions)
  - [Invariants](#invariants)
  - [Constraints](#constraints)
- [Checking Changes](#checking-changes)
- [Real-World Scenarios](#real-world-scenarios)
- [CI/CD Integration](#cicd-integration)
- [Advanced Usage](#advanced-usage)

---

## Getting Started

### Initialize Canon in Your Project

```bash
# Initialize .canon/ directory structure
canon init

# Output:
# ✓ Initialized Canon in .canon/
#
# Created:
#   .canon/canon.json
#   .canon/decisions/
#   .canon/invariants/
#   .canon/constraints/
#   .canon/decisions/example-decision.json
```

This creates the following structure:

```
.canon/
├── canon.json              # Metadata
├── decisions/              # Architectural decisions
│   └── example-decision.json
├── invariants/             # System invariants
└── constraints/            # Performance/resource limits
```

---

## Basic Workflow

### 1. Define Your Rules

Create JSON files in the appropriate directories:

**`.canon/decisions/async-processing.json`**
```json
{
  "id": "async-processing",
  "status": "accepted",
  "summary": "All order processing must be asynchronous",
  "rationale": "Synchronous processing blocks threads and doesn't scale under peak load",
  "severity": "hard",
  "scope": ["orders", "payments", "fulfillment"],
  "tags": ["async", "scalability", "performance", "synchronous", "blocking"]
}
```

### 2. List All Rules

```bash
canon list

# Shows all decisions, invariants, and constraints with a summary
```

### 3. Check Proposed Changes

```bash
# Check if a change violates any rules
canon check --change "Make order processing synchronous"
# ❌ Canon violation detected (exit code 1)
```

### 4. Explain Specific Rules

```bash
# Get detailed information about a specific rule
canon explain async-processing

# Shows full details including scope, tags, and rationale
```

---

## Defining Rules

### Architectural Decisions

Decisions capture important architectural choices and their context.

#### Example: Database Choice

**`.canon/decisions/postgres-only.json`**
```json
{
  "id": "postgres-only",
  "status": "accepted",
  "summary": "PostgreSQL is the only approved RDBMS",
  "rationale": "Standardizing on PostgreSQL reduces operational complexity and leverages team expertise",
  "severity": "hard",
  "scope": ["database", "data-storage", "persistence"],
  "tags": ["postgresql", "mysql", "database", "rdbms", "mariadb", "oracle"]
}
```

**Blocks these changes:**
- "Add MySQL support for analytics"
- "Use Oracle database for reporting"
- "Switch to MariaDB for better performance"

#### Example: API Design Pattern

**`.canon/decisions/rest-api-only.json`**
```json
{
  "id": "rest-api-only",
  "status": "accepted",
  "summary": "All public APIs must be RESTful",
  "rationale": "REST provides consistency, simplicity, and wide client support",
  "severity": "soft",
  "scope": ["api", "web-services"],
  "tags": ["rest", "graphql", "grpc", "soap", "api-design"]
}
```


---

### Invariants

Invariants define rules that must always hold true.

#### Example: Security Requirements

**`.canon/invariants/auth-required.json`**
```json
{
  "id": "auth-required",
  "description": "All API endpoints must require authentication",
  "severity": "hard",
  "scope": ["api", "security", "endpoints"]
}
```

**`.canon/invariants/tls-only.json`**
```json
{
  "id": "tls-only",
  "description": "All external communication must use TLS 1.2 or higher",
  "severity": "hard",
  "scope": ["security", "network", "api"]
}
```

---

### Constraints

Constraints define performance and resource limits.

#### Example: Performance Limits

**`.canon/constraints/api-latency.json`**
```json
{
  "id": "api-latency",
  "type": "latency",
  "severity": "hard",
  "limit_ms": 200,
  "scope": ["api", "performance"]
}
```

**`.canon/constraints/database-query.json`**
```json
{
  "id": "database-query",
  "type": "latency",
  "severity": "soft",
  "limit_ms": 100,
  "scope": ["database", "queries"]
}
```

---

## Checking Changes

### Basic Checks

```bash
# Check a simple change
canon check --change "Add Redis cache"
# ✓ No canon violations detected

# Check a violating change
canon check --change "Make API calls synchronous"
# ❌ Canon violation detected (exit code 1)
```

### JSON Output Mode

Use `--json` for CI/CD integration:

```bash
canon check --change "Add MySQL support" --json
# Returns structured JSON with findings and exit_code
```

---

## Real-World Scenarios

### Scenario 1: Microservices Migration

You're migrating from a monolith to microservices and need to enforce architectural patterns.

**Define the pattern:**

**`.canon/decisions/event-driven.json`**
```json
{
  "id": "event-driven",
  "status": "accepted",
  "summary": "Microservices must communicate via events, not direct calls",
  "rationale": "Event-driven architecture provides loose coupling and better fault isolation",
  "severity": "hard",
  "scope": ["microservices", "architecture", "communication"],
  "tags": ["events", "messaging", "synchronous", "direct-call", "http-call"]
}
```

**Check proposed changes:**

```bash
# ✓ Good: Using events
canon check --change "Add event listener for order created"

# ❌ Bad: Direct HTTP call
canon check --change "Call payment service directly via HTTP"
```

### Scenario 2: Security Compliance

Enforce security requirements across your application.

**`.canon/decisions/no-secrets-in-code.json`**
```json
{
  "id": "no-secrets-in-code",
  "status": "accepted",
  "summary": "Secrets must be stored in environment variables or secret management systems",
  "rationale": "Hardcoded secrets in code lead to security breaches when repositories are exposed",
  "severity": "hard",
  "scope": ["security", "secrets", "credentials"],
  "tags": ["secrets", "hardcode", "environment", "credentials", "api-key", "password"]
}
```

```bash
canon check --change "Hardcode API key in config file"
# ❌ Violation: no-secrets-in-code
```


## CI/CD Integration

### GitHub Actions Example

```yaml
name: Canon Check

on:
  pull_request:
    types: [opened, synchronize]

jobs:
  canon-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Install Canon
        run: |
          curl -L https://github.com/aze3ma/canon/releases/latest/download/canon-linux-amd64 -o canon
          chmod +x canon
          sudo mv canon /usr/local/bin/

      - name: Check PR title against canon
        run: |
          canon check --change "${{ github.event.pull_request.title }}" || exit $?
```

### GitLab CI Example

```yaml
canon:check:
  stage: validate
  script:
    - canon check --change "$CI_COMMIT_TITLE"
  only:
    - merge_requests
```

### Pre-commit Hook

Add Canon checks to your pre-commit workflow by creating `.git/hooks/commit-msg` that runs `canon check --change "$commit_msg"` and exits based on the result.

---

## Advanced Usage

### Export and Import

Share canon rules across teams or projects:

```bash
# Export all rules to a single file
canon export --output team-standards.json

# Import rules from another project
canon import --input ../other-project/canon-export.json

# Import with overwrite flag
canon import --input standards.json --overwrite
```

### Version Control Best Practices

Commit `.canon/` directory to version control and review rule changes in PRs. Use branches for proposing new rules with `"status": "proposed"` and update to `"accepted"` after team approval.

---

## Troubleshooting

### No Violations Detected (Expected Violation)

**Problem:** Canon doesn't catch a change you expected it to block.

**Solution:** Check your tags and summary keywords:

```bash
# List all rules to verify
canon list

# Explain the specific rule
canon explain your-rule-id

# Add missing tags
# Update .canon/decisions/your-rule.json to include relevant keywords
```

### Too Many False Positives

**Problem:** Canon flags legitimate changes.

**Solution:** Refine your tags and consider severity:

```json
{
  "severity": "soft",  // Change from "hard" to "soft" for warnings
  "tags": ["specific-term"]  // Use more specific tags
}
```

### Rules Not Loading

**Problem:** `canon list` shows fewer rules than expected.

**Solution:** Validate JSON syntax:

```bash
# Check JSON files
cat .canon/decisions/your-rule.json | jq .

# Verify file structure
ls -la .canon/decisions/
```

---

## Next Steps

- [CI/CD Integration Guide](./CI_INTEGRATION.md)
- [Contributing Rules](../CONTRIBUTING.md)
- [Canon Architecture](../README.md)

---

**Need help?** Open an issue at https://github.com/aze3ma/canon/issues
