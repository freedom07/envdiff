# envdiff

Compare and validate `.env` files. Catch missing variables before they crash your production deploy.

```
$ envdiff .env.example .env

MISSING in .env:
  ✗ STRIPE_SECRET_KEY
  ✗ AWS_REGION

EXTRA in .env:
  + SENTRY_DSN

DIFFERENT values:
  ≠ DATABASE_URL  (masked)
  ≠ JWT_SECRET  (masked)

EMPTY values:
  ⚠ REDIS_URL (empty in .env)
```

## Why

Every web developer has deployed to production with a missing env variable at least once. `.env.example` exists as a convention, but nobody actually validates against it. `diff` shows raw values (security risk) and doesn't understand key-value structure.

envdiff compares by **key**, masks values by default, and exits with code 1 when variables are missing. Drop it into CI and never deploy with missing env vars again.

## Install

### Go install

```bash
go install github.com/freedom07/envdiff@latest
```

### Download binary

```bash
# macOS (Apple Silicon)
curl -sL https://github.com/freedom07/envdiff/releases/latest/download/envdiff_$(curl -s https://api.github.com/repos/freedom07/envdiff/releases/latest | grep tag_name | cut -d '"' -f4 | tr -d v)_darwin_arm64.tar.gz | tar xz
sudo mv envdiff /usr/local/bin/

# macOS (Intel)
curl -sL https://github.com/freedom07/envdiff/releases/latest/download/envdiff_$(curl -s https://api.github.com/repos/freedom07/envdiff/releases/latest | grep tag_name | cut -d '"' -f4 | tr -d v)_darwin_amd64.tar.gz | tar xz
sudo mv envdiff /usr/local/bin/

# Linux (amd64)
curl -sL https://github.com/freedom07/envdiff/releases/latest/download/envdiff_$(curl -s https://api.github.com/repos/freedom07/envdiff/releases/latest | grep tag_name | cut -d '"' -f4 | tr -d v)_linux_amd64.tar.gz | tar xz
sudo mv envdiff /usr/local/bin/
```

### Build from source

```bash
git clone https://github.com/freedom07/envdiff.git
cd envdiff
go build -o envdiff .
```

## Usage

### Compare two files

```bash
envdiff .env.example .env.production
```

### Validate against .env.example

```bash
envdiff check
```

Automatically finds `.env.example` (or `.env.sample`, `.env.template`) in the current directory and compares it against `.env`.

### CI mode

```bash
envdiff check --ci
```

Outputs JSON and exits with code 1 if any required variables are missing. Perfect for CI/CD pipelines:

```yaml
# GitHub Actions
- name: Validate env vars
  run: envdiff check --ci
```

### Show actual values

```bash
envdiff .env.example .env --show-values
```

> **Caution:** This reveals secret values in the output.

### JSON output

```bash
envdiff .env.example .env --format json
```

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | No missing variables (extras, differences, and empty values are warnings only) |
| 1 | Missing variables found, or file not found |

## Parser support

- `KEY=VALUE` — standard key-value pairs
- `# comments` — lines starting with `#`
- `export KEY=VALUE` — with or without `export` prefix
- `KEY="value"` / `KEY='value'` — quoted values
- `KEY=""` multiline — double-quoted multiline values
- `KEY=` — empty values (reported as warnings)

## License

MIT
