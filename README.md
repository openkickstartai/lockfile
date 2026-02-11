# lockfile

Dependency vulnerability scanner. Scans package-lock.json, go.sum, requirements.txt for known CVEs.

## Install

```bash
go install github.com/openkickstartai/lockfile@latest
```

## Usage

```bash
lockfile scan ./
lockfile scan --format sarif > results.sarif
```

## Testing

```bash
go test ./...
```
