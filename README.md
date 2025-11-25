# Web Crawler & Fetcher

A fast web crawler and content fetcher written in Go. Grabs content from multiple URLs at once, respects robots.txt, and handles rate limiting properly.

## What it does

- Fetches web pages really fast using concurrent workers
- Crawls websites and extracts links automatically
- Respects robots.txt (because we're not jerks)
- Built-in rate limiting per host
- HTTP/2 support for speed
- Progress tracking for large batches
- Proper timeout handling

## Quick Start

```bash
# Fetch a single URL
go run *.go https://example.com

# Fetch multiple URLs
go run *.go https://example.com https://golang.org

# Use a file with URLs
go run *.go -file urls.txt

# Enable crawler mode
go run *.go -crawl -depth 2 https://example.com

# Show progress
go run *.go -file urls.txt -progress
```

## Options

```
-timeout duration    Request timeout (default: 30s)
-workers int         Concurrent workers (default: 10)
-file string         Read URLs from file
-progress            Show progress updates
-verbose             Show content preview
-crawl               Enable crawler mode
-depth int           Max crawl depth (default: 1)
```

## Examples

Fetch with custom settings:
```bash
go run *.go -timeout 10s -workers 20 https://example.com
```

Crawl a site:
```bash
go run *.go -crawl -depth 3 -file urls.txt
```

Large batch with progress:
```bash
go run *.go -file big-list.txt -workers 50 -progress
```

## URL File Format

Just put one URL per line. Comments work too:

```
# My URLs
https://example.com
https://golang.org

# More URLs
https://github.com
```

## What happens under the hood

- Worker pool pattern for efficiency
- Connection pooling (1000 max idle connections)
- HTTP/2 multiplexing when available
- Per-host rate limiting
- robots.txt caching
- 10MB size limit per page
- Smart headers that match real browsers
- Automatic cookie handling
- Built-in error diagnosis

## Performance

For 100 URLs you're looking at:
- Sequential: 5-10 minutes
- This tool: 5-10 seconds
- That's roughly 30-60x faster

Actual speed depends on network latency, server response times, and how many workers you use.

## Crawler Mode

When you enable crawler mode with `-crawl`:

1. Fetches robots.txt first
2. Only visits allowed paths
3. Respects crawl-delay directives
4. Extracts links from pages
5. Tracks visited URLs to avoid loops
6. Follows links up to max depth

## Rate Limiting

The tool automatically:
- Uses crawl-delay from robots.txt
- Falls back to 1 second between requests
- Tracks delays per host
- Won't hammer servers

## Tips

Start conservative with workers (10-20) and scale up if needed. Higher worker counts = more speed but also more memory usage (roughly 10MB per worker at peak).

For rate-limited APIs, reduce workers:
```bash
go run *.go -workers 2 -timeout 60s https://api.example.com
```

For maximum speed on fast networks:
```bash
go run *.go -workers 100 -timeout 10s -progress -file urls.txt
```

## Having Trouble?

See [`TROUBLESHOOTING.md`](TROUBLESHOOTING.md) for fixes to common errors like:
- 403 Forbidden
- 429 Rate limits
- Timeouts
- Connection issues

## Building

```bash
go build -o crawler *.go
./crawler -file urls.txt
```

That's it. No external dependencies beyond standard library.