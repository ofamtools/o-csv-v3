# ofam.dev/o-csv-v3 — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `ofam.dev/o-csv-v3/app` (`package app`)

Package app implements the dual-host o-csv-v3 spreadsheet workspace on ofam.dev/ochazuke-v3.

### Types
#### `type Workspace`
Workspace is the strictly encapsulated dual-host o-csv-v3 application.
```go
type Workspace struct {
	// contains filtered or unexported fields
}
```
- `func New(path, raw string) *Workspace` — New creates a Workspace from an optional file path and raw delimited text.
- `func (w *Workspace) Cursor() (int, int)` — Cursor returns the active (visibleRowIdx, colIdx) cell position.
- `func (w *Workspace) Do(req ochazuke.ActionRequest) ochazuke.ActionResult` — Do implements ochazuke.App.
- `func (w *Workspace) Facts() ochazuke.Facts` — Facts implements ochazuke.App.
- `func (w *Workspace) HandleKey(k ochazuke.TermKey) ochazuke.ActionResult` — HandleKey implements ochazuke.App.
- `func (w *Workspace) Read(params ochazuke.ReadParams) ochazuke.ReadResult` — Read implements ochazuke.App with windowed Offset/Limit support for huge CSVs in Wave 4 Bright API.
- `func (w *Workspace) Spec() ochazuke.PageSpec` — Spec implements ochazuke.App.
- `func (w *Workspace) Text() string` — Text returns the exact current format-preserving CSV/TSV text.


## `ofam.dev/o-csv-v3/sheet` (`package sheet`)

Package sheet provides delimiter detection, column profiling/facets, row filtering, and sparse-column non-empty jumping over structdoc.Table.

### Functions
- `func DetectSeparator(text string, filename string) byte` — DetectSeparator guesses the best delimiter from the first few non-empty lines.
- `func NextNonEmpty(tbl *structdoc.Table, visible []int, curIdx, col, delta int) int` — NextNonEmpty finds the next (delta=+1) or previous (delta=-1) visible index whose cell in col has non-empty content (used by g j / g k). Returns -1 if none exists.
- `func VisibleRows(tbl *structdoc.Table, filters []Filter, query string) []int` — VisibleRows returns the 1-based table row indices passing all column filters and global search.

### Types
#### `type ColumnProfile`
ColumnProfile summarizes one column's fill rate, inferred type, and top values.
```go
type ColumnProfile struct {
	Name		string		`json:"name"`
	Inferred	string		`json:"inferred"`
	NonEmpty	int		`json:"nonEmpty"`
	Total		int		`json:"total"`
	Facets		[]FacetCount	`json:"facets,omitempty"`
}
```
- `func ProfileColumn(tbl *structdoc.Table, col int) ColumnProfile` — ProfileColumn computes type inference, fill count, and top distinct values for column col.

#### `type FacetCount`
FacetCount is one distinct cell value and its count in a column.
```go
type FacetCount struct {
	Value	string	`json:"value"`
	Count	int	`json:"count"`
}
```

#### `type Filter`
Filter restricts visible data rows (0-indexed data rows start at table row 1).
```go
type Filter struct {
	Col	int		`json:"col"`
	ColKey	string		`json:"colKey"`
	Values	[]string	`json:"values"`
}
```

