// Package sheet provides delimiter detection, column profiling/facets, row filtering,
// and sparse-column non-empty jumping over structdoc.Table.
package sheet

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"ofam.dev/o-edit/structdoc"
)

// FacetCount is one distinct cell value and its count in a column.
type FacetCount struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// ColumnProfile summarizes one column's fill rate, inferred type, and top values.
type ColumnProfile struct {
	Name     string       `json:"name"`
	Inferred string       `json:"inferred"`
	NonEmpty int          `json:"nonEmpty"`
	Total    int          `json:"total"`
	Facets   []FacetCount `json:"facets,omitempty"`
}

// Filter restricts visible data rows (0-indexed data rows start at table row 1).
type Filter struct {
	Col    int      `json:"col"`
	ColKey string   `json:"colKey"`
	Values []string `json:"values"`
}

// DetectSeparator guesses the best delimiter from the first few non-empty lines.
func DetectSeparator(text string, filename string) byte {
	low := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(low, ".tsv"):
		return '\t'
	case strings.HasSuffix(low, ".psv"):
		return '|'
	}
	first := ""
	for _, ln := range strings.Split(text, "\n") {
		if t := strings.TrimSpace(ln); t != "" {
			first = t
			break
		}
	}
	best := byte(',')
	bestCount := strings.Count(first, ",")
	for _, cand := range []byte{'\t', '|', ';'} {
		if c := strings.Count(first, string(cand)); c > bestCount {
			best, bestCount = cand, c
		}
	}
	return best
}

// ProfileColumn computes type inference, fill count, and top distinct values for column col.
func ProfileColumn(tbl *structdoc.Table, col int) ColumnProfile {
	if tbl == nil || tbl.Rows() == 0 {
		return ColumnProfile{}
	}
	prof := ColumnProfile{
		Name:  tbl.Cell(0, col),
		Total: max(0, tbl.Rows()-1),
	}
	counts := map[string]int{}
	allNum, allBool := true, true
	for r := 1; r < tbl.Rows(); r++ {
		val := strings.TrimSpace(tbl.Cell(r, col))
		if val == "" {
			counts["[empty]"]++
			continue
		}
		prof.NonEmpty++
		if len(val) <= 80 {
			counts[val]++
		}
		if _, err := strconv.ParseFloat(val, 64); err != nil {
			allNum = false
		}
		low := strings.ToLower(val)
		if low != "true" && low != "false" && low != "0" && low != "1" {
			allBool = false
		}
	}
	switch {
	case prof.NonEmpty == 0:
		prof.Inferred = "empty"
	case allBool:
		prof.Inferred = "bool"
	case allNum:
		prof.Inferred = "number"
	default:
		prof.Inferred = "string"
	}
	fc := make([]FacetCount, 0, len(counts))
	for k, c := range counts {
		fc = append(fc, FacetCount{Value: k, Count: c})
	}
	slices.SortFunc(fc, func(a, b FacetCount) int {
		if a.Count != b.Count {
			return cmp.Compare(b.Count, a.Count)
		}
		return cmp.Compare(a.Value, b.Value)
	})
	if len(fc) > 50 {
		fc = fc[:50]
	}
	prof.Facets = fc
	return prof
}

// VisibleRows returns the 1-based table row indices passing all column filters and global search.
func VisibleRows(tbl *structdoc.Table, filters []Filter, query string) []int {
	if tbl == nil || tbl.Rows() <= 1 {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]int, 0, tbl.Rows()-1)
	cols := tbl.Columns()
	for r := 1; r < tbl.Rows(); r++ {
		if !matchesFilters(tbl, r, filters) {
			continue
		}
		if q != "" {
			hit := false
			for c := 0; c < cols; c++ {
				if strings.Contains(strings.ToLower(tbl.Cell(r, c)), q) {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

func matchesFilters(tbl *structdoc.Table, row int, filters []Filter) bool {
	for _, f := range filters {
		val := strings.TrimSpace(tbl.Cell(row, f.Col))
		if val == "" {
			val = "[empty]"
		}
		if !slices.Contains(f.Values, val) {
			return false
		}
	}
	return true
}

// NextNonEmpty finds the next (delta=+1) or previous (delta=-1) visible index whose cell in col
// has non-empty content (used by g j / g k). Returns -1 if none exists.
func NextNonEmpty(tbl *structdoc.Table, visible []int, curIdx, col, delta int) int {
	if tbl == nil || len(visible) == 0 || delta == 0 {
		return -1
	}
	for i := curIdx + delta; i >= 0 && i < len(visible); i += delta {
		if strings.TrimSpace(tbl.Cell(visible[i], col)) != "" {
			return i
		}
	}
	return -1
}
