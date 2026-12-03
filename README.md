# labelexp-cli

A small exporter that turns annotation JSONL into a compact CSV for review
passes. Labels are lowercased, de-duplicated and sorted before they are joined
with semicolons, so re-running the export on the same batch produces
byte-identical output. Records without an `id` are dropped and counted.

```
go run . data.jsonl --out review.csv
```

Rows below `--min-confidence` and rows with an empty label set are skipped
unless `--keep-unlabeled` is passed. `--url` reads the same JSONL from an HTTP
endpoint, which is handy when the annotation batch is served by a review
service. A one-line summary (read/written/skipped/blank) is printed to stderr.
