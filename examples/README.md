# compile-kit examples

Each directory contains a minimal project that demonstrates compile-kit integration:

| Directory | Type | Description |
|-----------|------|-------------|
| `go-app/` | go | Minimal Go CLI with `version.go` for auto-detection |
| `angular-app/` | angular | Angular project config with production build |
| `gradle-app/` | gradle | Standard Gradle Java application |
| `gradle-jib-app/` | gradle+jib | Gradle project with Jib for Docker image builds |
| `node-app/` | node | Node.js with npm build script |

## Usage

```bash
# Build a specific example
cd examples/go-app
compile-kit build

# Or from workspace root
compile-kit build --project go-app --config examples/go-app/compile-kit.yml

# Test the scanner
cd examples
compile-kit init --dry-run
```

Each example is designed to be auto-detectable by `compile-kit init`.
