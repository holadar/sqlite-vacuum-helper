# sqlite-vacuum-helper

Small Go CLI for running SQLite incremental vacuum during environment audit runs. It reports page counts before and after and can post the summary to an HTTP endpoint.

## Behavior
- Reads `PRAGMA page_count;` before work.
- Runs `PRAGMA incremental_vacuum(N);` with `--pages`.
- Reads the page count again and prints freed pages.
- Sends optional JSON when `--report-url` is set.
- Tags reports with `--label` for audit batches.

## Usage
```
go install github.com/holadar/sqlite-vacuum-helper@latest
vac app.db --pages 200
vac app.db --pages 200 --label web-01 --report-url http://127.0.0.1:8080/vacuum
```

Sample output:
```
database: app.db
pages requested: 200
page_count before: 1842
page_count after: 1631
pages freed: 211
```

## Edge cases
- Requires `sqlite3` on PATH; the Go binary does not link SQLite.
- `--pages` must be positive.
- HTTP report failures make the command exit non-zero.
- Page count is a file-level measure, not a full freelist report.
- WAL files can change size outside the main database page count.

## Tests
```
go test ./...
```
