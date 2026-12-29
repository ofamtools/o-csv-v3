# o-csv-v3

A dual-host, format-preserving modal CSV / TSV / PSV spreadsheet workspace built on [`ofam.dev/ochazuke-v3`](https://ofam.dev/ochazuke-v3) and [`ofam.dev/o-edit`](https://ofam.dev/o-edit).

- **Standalone TTY:** `o-csv-v3 [file.csv]` (auto-detects `,`, `\t`, `|`, `;`; stdin or scratch buffer)
- **Wave 4 Bright Native Extension Page:** `o-csv-v3 --bright-api [file.csv]` (windowed `page.read` for large files)
- **Fast sparse-column navigation:** `g j` / `g k` jump straight down/up in the current column to the next/previous non-empty cell!
- **Format-preserving edits via `o-edit/structdoc`:** `e` inline edit cell, `r` rename header, `o` add row, `x` delete row, `a` insert column, `X` drop column, `alt+h`/`alt+l` reorder columns, `s` sort column — all synced with `Tab` Raw Vim view on one `u`/`ctrl+r` undo stack.
- **Faceted filtering:** `f` opens distinct value counts per column (`space` multi-select IN filter), `/` searches all cells, active filters show as removable pills.

See [API.md](API.md) for the stripped-down agent-readable API reference.
