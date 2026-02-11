# lockfile

Dependency vulnerability scanner. Scans package-lock.json, go.sum, requirements.txt for known CVEs.

## Install from source

```bash
git clone https://github.com/openkickstartai/lockfile.git
cd lockfile
go build -o lockfile .
```

## Usage

```bash
./lockfile scan .
./lockfile scan --format sarif > results.sarif
```

## Testing

```bash
go test -v ./...
```
