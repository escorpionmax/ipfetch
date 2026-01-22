# IPFetch

Simple IP geolocation lookup using the free ip-api.com service.

## Features

- Single static executable (no dependencies)
- Cross-platform: Windows, Linux, macOS
- Multiple output formats for different use cases
- No API token required

---

## Build

### Quick Build

```bash
# Linux / macOS
go build -ldflags="-s -w" -o ipfetch ipfetch.go

# Windows
go build -ldflags="-s -w" -o ipfetch.exe ipfetch.go
```

### Build Options

| Option | Command | Description |
|--------|---------|-------------|
| Static | `CGO_ENABLED=0 go build ...` | Fully static, no libc dependency |
| Debug | Remove `-ldflags="-s -w"` | Include debug symbols |
| Stripped | `-ldflags="-s -w"` (default) | Smaller binary, no debug info |

### Cross-Platform Builds

```bash
# Linux 64-bit
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ipfetch ipfetch.go

# macOS 64-bit
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o ipfetch ipfetch.go

# Windows 64-bit
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ipfetch.exe ipfetch.go
```

**Recommendation:** Use `CGO_ENABLED=0` for maximum portability.

---

## Usage

### Basic Example

**Linux / macOS:**
```bash
./ipfetch 8.8.8.8
```

**Windows:**
```batch
ipfetch.exe 8.8.8.8
```

**Output:**
```
  City:      Ashburn
  Region:    Virginia
  Country:   United States (US)
  ZIP:       20149
  ISP:       Google LLC
  Org:       Google Public DNS
  Coords:    39.0300, -77.5000
  Timezone:  America/New_York
```

### Options

| Flag | Description |
|------|-------------|
| (none) | Multi-line short (default) |
| `-1` | One-line output |
| `-full` | Show all available fields |
| `-json` | Raw JSON output |

### Examples

```bash
# One-line summary
./ipfetch -1 8.8.8.8
# Output: Ashburn | Virginia | United States | Google LLC | 39.03, -77.50

# All fields (multi-line)
./ipfetch -full 8.8.8.8
# Output: Status, Query, Country, City, Coordinates, etc.

# One-line with all fields
./ipfetch -1 -full 8.8.8.8
# Output: Status=success | Query=8.8.8.8 | Country=United States | ...

# Raw JSON
./ipfetch -json 8.8.8.8
# Output: {"status":"success","city":"Ashburn",...}
```

---

## Scripting

### Get a Specific Field (Linux/macOS)

```bash
# Using jq (install with: sudo apt install jq)
CITY=$(./ipfetch -json 8.8.8.8 | jq -r '.city')
echo "City: $CITY"
# Output: City: Ashburn

# Using grep/sed (no jq required)
CITY=$(./ipfetch -json 8.8.8.8 | grep -o '"city":"[^"]*"' | sed 's/"city":"//;s/"//')
echo "City: $CITY"
```

### Get a Specific Field (Windows PowerShell)

```powershell
$data = ./ipfetch.exe -json 8.8.8.8 | ConvertFrom-Json
Write-Host "City: $($data.city)"
# Output: City: Ashburn
```

### Use in Automation Scripts

```bash
#!/bin/bash
# Check if IP is from a specific country

IP="$1"
COUNTRY=$(./ipfetch -json "$IP" | jq -r '.country_code')

if [ "$COUNTRY" = "US" ]; then
    echo "IP is from United States"
else
    echo "IP is from outside US"
fi
```

```powershell
# PowerShell: Check IP organization

$ip = $args[0]
$data = .\ipfetch.exe -json $ip | ConvertFrom-Json

if ($data.isp -like "*Google*") {
    Write-Host "Google IP detected"
}
```

### Quick Field Reference

| Field | JSON Key | One-Line Position |
|-------|----------|-------------------|
| City | `.city` | 1st |
| Region | `.regionName` | 2nd |
| Country | `.country` | 3rd |
| ISP | `.isp` | 4th |
| Coordinates | `.lat`, `.lon` | 5th (lat,lon) |

---

## License

MIT
