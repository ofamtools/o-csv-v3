// Package app implements the dual-host o-csv-v3 spreadsheet workspace on ofam.dev/ochazuke-v3.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ofam.dev/o-csv-v3/sheet"
	"ofam.dev/o-edit/structdoc"
	"ofam.dev/o-term/vt"
	"ofam.dev/o-tui/screen"
	ochazuke "ofam.dev/ochazuke-v3"
)

type viewKind uint8

const (
	viewSheet viewKind = iota
	viewVim
)

type promptKind uint8

const (
	promptNone promptKind = iota
	promptCellEdit
	promptRenameCol
	promptInsertCol
	promptSearch
	promptFacet
)

// Workspace is the strictly encapsulated dual-host o-csv-v3 application.
type Workspace struct {
	path          string
	sep           byte
	ed            *ochazuke.Editor
	tbl           *structdoc.Table
	parseErr      string
	view          viewKind
	visible       []int // 1-based table row indices
	curIdx        int   // index into visible
	curCol        int
	sortCol       int
	sortDesc      bool
	search        string
	filters       []sheet.Filter
	prompt        promptKind
	promptBuf     *ochazuke.Buffer
	facetItems    []sheet.FacetCount
	facetCursor   int
	facetSelected map[string]bool
	status        string
}

// New creates a Workspace from an optional file path and raw delimited text.
func New(path, raw string) *Workspace {
	sep := sheet.DetectSeparator(raw, path)
	w := &Workspace{
		path:          path,
		sep:           sep,
		ed:            ochazuke.NewEditor(raw, ochazuke.EditorOptions{}),
		sortCol:       -1,
		facetSelected: map[string]bool{},
		status:        "h/j/k/l: move · g j/k: next non-empty cell · e: edit · f: facets · /: search · s: sort · Tab: Vim · ctrl+s: save",
	}
	w.reparse()
	return w
}

// Cursor returns the active (visibleRowIdx, colIdx) cell position.
func (w *Workspace) Cursor() (int, int) { return w.curIdx, w.curCol }

// Text returns the exact current format-preserving CSV/TSV text.
func (w *Workspace) Text() string { return w.ed.Text() }

func (w *Workspace) reparse() {
	tbl, err := ochazuke.ParseTable(w.ed.Text(), w.sep)
	if err != nil {
		w.parseErr = err.Error()
		return
	}
	w.tbl = tbl
	w.parseErr = ""
	w.visible = sheet.VisibleRows(tbl, w.filters, w.search)
	if len(w.visible) > 0 {
		w.curIdx = max(0, min(w.curIdx, len(w.visible)-1))
	} else {
		w.curIdx = 0
	}
	if tbl.Columns() > 0 {
		w.curCol = max(0, min(w.curCol, tbl.Columns()-1))
	} else {
		w.curCol = 0
	}
}

// Spec implements ochazuke.App.
func (w *Workspace) Spec() ochazuke.PageSpec {
	title := "o-csv-v3"
	if w.path != "" {
		title += " · " + filepath.Base(w.path)
	}
	return ochazuke.PageSpec{
		ID:      "o-csv-v3",
		Title:   title,
		Arrange: "table",
		Bindings: []ochazuke.Binding{
			{ID: "view.toggle", Key: "tab", Mode: "normal", When: "!vim", Action: "view.toggle", Label: "Sheet / Vim"},
			{ID: "file.save", Key: "ctrl+s", Mode: "global", Action: "file.save", Label: "Save"},
			{ID: "app.quit", Key: "q", Mode: "normal", When: "sheet", Action: "app.quit", Label: "Quit"},
			{ID: "nav.down", Key: "j", Mode: "normal", When: "sheet", Action: "nav.down", Label: "Down"},
			{ID: "nav.up", Key: "k", Mode: "normal", When: "sheet", Action: "nav.up", Label: "Up"},
			{ID: "nav.left", Key: "h", Mode: "normal", When: "sheet", Action: "nav.left", Label: "Left"},
			{ID: "nav.right", Key: "l", Mode: "normal", When: "sheet", Action: "nav.right", Label: "Right"},
			{ID: "cell.next_nonempty", Key: "g j", Mode: "normal", When: "sheet", Action: "cell.next_nonempty", Label: "Next non-empty cell"},
			{ID: "cell.prev_nonempty", Key: "g k", Mode: "normal", When: "sheet", Action: "cell.prev_nonempty", Label: "Prev non-empty cell"},
			{ID: "nav.top", Key: "g g", Mode: "normal", When: "sheet", Action: "nav.top", Label: "First row"},
			{ID: "nav.bottom", Key: "G", Mode: "normal", When: "sheet", Action: "nav.bottom", Label: "Last row"},
			{ID: "cell.edit", Key: "e", Mode: "normal", When: "sheet", Action: "cell.edit", Label: "Edit cell"},
			{ID: "col.rename", Key: "r", Mode: "normal", When: "sheet", Action: "col.rename", Label: "Rename column"},
			{ID: "col.insert", Key: "a", Mode: "normal", When: "sheet", Action: "col.insert", Label: "Insert column"},
			{ID: "col.drop", Key: "X", Mode: "normal", When: "sheet", Action: "col.drop", Label: "Drop column"},
			{ID: "col.move_left", Key: "alt+h", Mode: "normal", When: "sheet", Action: "col.move_left", Label: "Move col left"},
			{ID: "col.move_right", Key: "alt+l", Mode: "normal", When: "sheet", Action: "col.move_right", Label: "Move col right"},
			{ID: "row.add", Key: "o", Mode: "normal", When: "sheet", Action: "row.add", Label: "Insert row"},
			{ID: "row.drop", Key: "x", Mode: "normal", When: "sheet", Action: "row.drop", Label: "Delete row"},
			{ID: "col.sort", Key: "s", Mode: "normal", When: "sheet", Action: "col.sort", Label: "Sort column"},
			{ID: "col.facet", Key: "f", Mode: "normal", When: "sheet", Action: "col.facet", Label: "Facet filter"},
			{ID: "sheet.search", Key: "/", Mode: "normal", When: "sheet", Action: "sheet.search", Label: "Search rows"},
			{ID: "filter.clear", Key: "c", Mode: "normal", When: "sheet", Action: "filter.clear", Label: "Clear filters"},
			{ID: "edit.undo", Key: "u", Mode: "normal", When: "sheet", Action: "edit.undo", Label: "Undo"},
			{ID: "edit.redo", Key: "ctrl+r", Mode: "normal", When: "sheet", Action: "edit.redo", Label: "Redo"},
		},
	}
}

// Facts implements ochazuke.App.
func (w *Workspace) Facts() ochazuke.Facts {
	major := "normal"
	if w.prompt != promptNone || w.view == viewVim {
		major = "insert"
	}
	return ochazuke.Facts{
		MajorMode:  major,
		MinorModes: []string{"minor.tool.csv"},
		Page:       "o-csv-v3",
		Flags: map[string]bool{
			"sheet": w.view == viewSheet && w.prompt == promptNone,
			"vim":   w.view == viewVim,
		},
	}
}

// Read implements ochazuke.App with windowed Offset/Limit support for huge CSVs in Wave 4 Bright API.
func (w *Workspace) Read(params ochazuke.ReadParams) ochazuke.ReadResult {
	offset := max(0, params.Offset)
	limit := params.Limit
	if limit <= 0 {
		limit = 200
	}
	total := len(w.visible)
	end := min(total, offset+limit)
	cols := 0
	if w.tbl != nil {
		cols = w.tbl.Columns()
	}
	rows := make([]ochazuke.Row, 0, max(0, end-offset))
	focusedID := ""
	for i := offset; i < end; i++ {
		tr := w.visible[i]
		id := fmt.Sprintf("row-%d", tr)
		if i == w.curIdx {
			focusedID = id
		}
		props := map[string]any{"_row": tr}
		var parts []string
		for c := 0; c < cols; c++ {
			hdr := w.tbl.Cell(0, c)
			val := w.tbl.Cell(tr, c)
			props[hdr] = val
			if len(parts) < 4 {
				parts = append(parts, val)
			}
		}
		rows = append(rows, ochazuke.Row{
			ID:    id,
			Kind:  "csv_row",
			Title: strings.Join(parts, " │ "),
			Props: props,
		})
	}
	mode := "sheet"
	if w.view == viewVim {
		mode = "vim:" + string(w.ed.Mode())
	}
	return ochazuke.ReadResult{
		Rows:       rows,
		FocusedID:  focusedID,
		Total:      total,
		Offset:     offset,
		Mode:       mode,
		Status:     w.status,
		CustomDraw: w.draw,
	}
}

// Do implements ochazuke.App.
func (w *Workspace) Do(req ochazuke.ActionRequest) ochazuke.ActionResult {
	switch req.Action {
	case "app.quit":
		return ochazuke.ActionResult{Quit: true}
	case "view.toggle":
		if w.view == viewSheet {
			w.view = viewVim
			w.status = "Raw Vim mode (Esc+Tab returns to Sheet)"
		} else {
			w.reparse()
			w.view = viewSheet
		}
		return ochazuke.ActionResult{Dirty: true}
	case "file.save":
		return w.saveFile()
	case "nav.down":
		if w.curIdx < len(w.visible)-1 {
			w.curIdx++
		}
	case "nav.up":
		if w.curIdx > 0 {
			w.curIdx--
		}
	case "nav.left":
		if w.curCol > 0 {
			w.curCol--
		}
	case "nav.right":
		if w.tbl != nil && w.curCol < w.tbl.Columns()-1 {
			w.curCol++
		}
	case "nav.top":
		w.curIdx = 0
	case "nav.bottom":
		if len(w.visible) > 0 {
			w.curIdx = len(w.visible) - 1
		}
	case "cell.next_nonempty":
		if next := sheet.NextNonEmpty(w.tbl, w.visible, w.curIdx, w.curCol, +1); next >= 0 {
			w.curIdx = next
			w.status = fmt.Sprintf("Jumped to row %d (%s = %q)", w.visible[next], w.tbl.Cell(0, w.curCol), w.tbl.Cell(w.visible[next], w.curCol))
		} else {
			w.status = "No more non-empty cells below in this column"
		}
	case "cell.prev_nonempty":
		if prev := sheet.NextNonEmpty(w.tbl, w.visible, w.curIdx, w.curCol, -1); prev >= 0 {
			w.curIdx = prev
			w.status = fmt.Sprintf("Jumped to row %d (%s = %q)", w.visible[prev], w.tbl.Cell(0, w.curCol), w.tbl.Cell(w.visible[prev], w.curCol))
		} else {
			w.status = "No more non-empty cells above in this column"
		}
	case "cell.edit":
		if w.tbl == nil || len(w.visible) == 0 {
			return ochazuke.ActionResult{}
		}
		tr := w.visible[w.curIdx]
		if val, ok := req.Args["value"].(string); ok {
			ochazuke.ApplySplices(w.ed, w.tbl.Set(tr, w.curCol, val))
			w.reparse()
			w.status = "Updated cell"
			return ochazuke.ActionResult{Dirty: true}
		}
		w.prompt = promptCellEdit
		w.promptBuf = ochazuke.NewBuffer(w.tbl.Cell(tr, w.curCol))
		w.status = fmt.Sprintf("Edit [%d,%s] (Enter apply · Esc cancel)", tr, w.tbl.Cell(0, w.curCol))
	case "col.rename":
		if w.tbl == nil || w.tbl.Columns() == 0 {
			return ochazuke.ActionResult{}
		}
		w.prompt = promptRenameCol
		w.promptBuf = ochazuke.NewBuffer(w.tbl.Cell(0, w.curCol))
		w.status = "Rename column header:"
	case "col.insert":
		w.prompt = promptInsertCol
		w.promptBuf = ochazuke.NewBuffer("new_col")
		w.status = "Insert column name:"
	case "col.drop":
		if w.tbl != nil && w.tbl.Columns() > 1 {
			ochazuke.ApplySplices(w.ed, w.tbl.RemoveColumn(w.curCol))
			w.reparse()
			w.status = "Dropped column"
		}
	case "col.move_left":
		if w.tbl != nil && w.curCol > 0 {
			sp, next := w.tbl.MoveColumn(w.curCol, -1)
			ochazuke.ApplySplices(w.ed, sp)
			w.curCol = next
			w.reparse()
			w.status = "Moved column left"
		}
	case "col.move_right":
		if w.tbl != nil && w.curCol < w.tbl.Columns()-1 {
			sp, next := w.tbl.MoveColumn(w.curCol, +1)
			ochazuke.ApplySplices(w.ed, sp)
			w.curCol = next
			w.reparse()
			w.status = "Moved column right"
		}
	case "row.add":
		if w.tbl != nil {
			at := w.tbl.Rows()
			if len(w.visible) > 0 {
				at = w.visible[w.curIdx] + 1
			}
			vals := make([]string, w.tbl.Columns())
			ochazuke.ApplySplices(w.ed, w.tbl.InsertRow(at, vals))
			w.reparse()
			w.status = "Inserted row"
		}
	case "row.drop":
		if w.tbl != nil && len(w.visible) > 0 {
			tr := w.visible[w.curIdx]
			ochazuke.ApplySplices(w.ed, w.tbl.RemoveRows(tr, tr))
			w.reparse()
			w.status = "Deleted row"
		}
	case "col.sort":
		if w.tbl != nil && w.tbl.Rows() > 2 {
			if w.sortCol == w.curCol {
				w.sortDesc = !w.sortDesc
			} else {
				w.sortCol, w.sortDesc = w.curCol, false
			}
			ochazuke.ApplySplices(w.ed, w.tbl.SortRows(1, w.curCol, w.sortDesc))
			w.reparse()
			dir := "asc"
			if w.sortDesc {
				dir = "desc"
			}
			w.status = fmt.Sprintf("Sorted %s (%s)", w.tbl.Cell(0, w.curCol), dir)
		}
	case "col.facet":
		if w.tbl == nil || w.tbl.Columns() == 0 {
			return ochazuke.ActionResult{}
		}
		prof := sheet.ProfileColumn(w.tbl, w.curCol)
		w.facetItems = prof.Facets
		w.facetCursor = 0
		w.facetSelected = map[string]bool{}
		w.prompt = promptFacet
		w.status = fmt.Sprintf("Facet filter %s (%s · %d/%d filled)", prof.Name, prof.Inferred, prof.NonEmpty, prof.Total)
	case "sheet.search":
		w.prompt = promptSearch
		w.promptBuf = ochazuke.NewBuffer(w.search)
		w.status = "Search rows:"
	case "filter.clear":
		w.filters = nil
		w.search = ""
		w.reparse()
		w.status = "Cleared filters"
	case "edit.undo":
		w.ed.Press(ochazuke.Key{Name: "u"})
		w.reparse()
		w.status = "Undone"
	case "edit.redo":
		w.ed.Press(ochazuke.Key{Name: "ctrl+r"})
		w.reparse()
		w.status = "Redone"
	}
	return ochazuke.ActionResult{Dirty: true, Status: w.status}
}

func (w *Workspace) saveFile() ochazuke.ActionResult {
	if w.path == "" {
		w.status = "Scratch buffer: pass a file path to save"
		return ochazuke.ActionResult{Status: w.status}
	}
	tmp := w.path + ".o-csv-tmp"
	if err := os.WriteFile(tmp, []byte(w.ed.Text()), 0o644); err != nil {
		w.status = "Save error: " + err.Error()
		return ochazuke.ActionResult{Status: w.status}
	}
	if err := os.Rename(tmp, w.path); err != nil {
		_ = os.Remove(tmp)
		w.status = "Save error: " + err.Error()
		return ochazuke.ActionResult{Status: w.status}
	}
	w.status = "Saved " + w.path
	return ochazuke.ActionResult{Status: w.status}
}

// HandleKey implements ochazuke.App.
func (w *Workspace) HandleKey(k ochazuke.TermKey) ochazuke.ActionResult {
	if w.prompt == promptFacet {
		switch k.Name {
		case "esc":
			w.prompt = promptNone
		case "j", "down":
			if w.facetCursor < len(w.facetItems)-1 {
				w.facetCursor++
			}
		case "k", "up":
			if w.facetCursor > 0 {
				w.facetCursor--
			}
		case "space":
			if w.facetCursor < len(w.facetItems) {
				v := w.facetItems[w.facetCursor].Value
				if w.facetSelected[v] {
					delete(w.facetSelected, v)
				} else {
					w.facetSelected[v] = true
				}
			}
		case "enter":
			var vals []string
			for _, it := range w.facetItems {
				if w.facetSelected[it.Value] {
					vals = append(vals, it.Value)
				}
			}
			if len(vals) == 0 && w.facetCursor < len(w.facetItems) {
				vals = []string{w.facetItems[w.facetCursor].Value}
			}
			if len(vals) > 0 && w.tbl != nil {
				w.filters = append(w.filters, sheet.Filter{Col: w.curCol, ColKey: w.tbl.Cell(0, w.curCol), Values: vals})
				w.reparse()
				w.status = fmt.Sprintf("Filtered %s (%d rows)", w.tbl.Cell(0, w.curCol), len(w.visible))
			}
			w.prompt = promptNone
		}
		return ochazuke.ActionResult{Dirty: true}
	}
	if w.prompt != promptNone {
		switch k.Name {
		case "esc":
			w.prompt = promptNone
		case "enter":
			val := w.promptBuf.String()
			switch w.prompt {
			case promptCellEdit:
				if w.tbl != nil && len(w.visible) > 0 {
					ochazuke.ApplySplices(w.ed, w.tbl.Set(w.visible[w.curIdx], w.curCol, val))
					w.reparse()
					w.status = "Updated cell"
				}
			case promptRenameCol:
				if w.tbl != nil {
					ochazuke.ApplySplices(w.ed, w.tbl.Set(0, w.curCol, val))
					w.reparse()
					w.status = "Renamed column"
				}
			case promptInsertCol:
				if w.tbl != nil && strings.TrimSpace(val) != "" {
					ochazuke.ApplySplices(w.ed, w.tbl.InsertColumn(w.curCol+1, strings.TrimSpace(val)))
					w.reparse()
					w.status = "Inserted column " + val
				}
			case promptSearch:
				w.search = val
				w.reparse()
				w.status = fmt.Sprintf("Search %q: %d rows", val, len(w.visible))
			}
			w.prompt = promptNone
		default:
			if !w.promptBuf.HandleReadline(k) && k.Rune != 0 {
				w.promptBuf.TypeRune(k.Rune)
			}
		}
		return ochazuke.ActionResult{Dirty: true}
	}
	if w.view == viewVim {
		if k.Name == "tab" && string(w.ed.Mode()) == "normal" {
			w.reparse()
			w.view = viewSheet
			return ochazuke.ActionResult{Dirty: true}
		}
		out := w.ed.Press(ochazuke.ToModalKey(k))
		w.reparse()
		for _, ev := range out.Events {
			if string(ev.Kind) == "quit" {
				return ochazuke.ActionResult{Quit: true}
			}
			if string(ev.Kind) == "write" {
				return w.saveFile()
			}
		}
		return ochazuke.ActionResult{Dirty: true}
	}
	return ochazuke.ActionResult{}
}

func (w *Workspace) draw(s *ochazuke.Screen) {
	pal := ochazuke.DefaultPalette()
	sw, sh := s.Size()
	s.BeginFrame(pal.Bg)

	s.FillRect(screen.Rect{W: sw, H: 1}, ' ', vt.ColorDefault, pal.Surface, 0)
	modeLabel := "SHEET"
	if w.view == viewVim {
		modeLabel = "VIM:" + strings.ToUpper(string(w.ed.Mode()))
	}
	x := s.DrawBadge(1, 0, sw, modeLabel, pal.Bg, pal.Accent, true)
	cellRef := "empty"
	if w.tbl != nil && w.curCol < w.tbl.Columns() && len(w.visible) > 0 {
		cellRef = fmt.Sprintf("R%d · %s = %q", w.visible[w.curIdx], w.tbl.Cell(0, w.curCol), w.tbl.Cell(w.visible[w.curIdx], w.curCol))
	}
	s.DrawTruncated(x+1, 0, max(10, sw-x-2), cellRef, pal.Text, pal.Surface, vt.AttrBold)

	topY := 1
	if len(w.filters) > 0 || w.search != "" {
		s.FillRect(screen.Rect{Y: 1, W: sw, H: 1}, ' ', vt.ColorDefault, pal.SurfaceHi, 0)
		px := 1
		if w.search != "" {
			px = s.DrawBadge(px, 1, sw, "/"+w.search+"/", pal.Bg, pal.Cyan, false) + 1
		}
		for _, f := range w.filters {
			px = s.DrawBadge(px, 1, sw-16, fmt.Sprintf("%s∈{%s}", f.ColKey, strings.Join(f.Values, ",")), pal.Bg, pal.Emerald, false) + 1
		}
		s.DrawText(max(px, sw-14), 1, 13, fmt.Sprintf("%d rows", len(w.visible)), pal.TextDim, pal.SurfaceHi, 0)
		topY = 2
	}

	bodyH := max(1, sh-topY-1)
	if w.view == viewVim {
		lines := ochazuke.EditorLines(w.ed, bodyH, 2)
		top := w.ed.Top()
		for i, ln := range lines {
			s.DrawTruncated(1, topY+i, sw-2, fmt.Sprintf("%3d │ %s", top+i+1, ln), pal.Text, pal.Bg, 0)
		}
	} else if w.tbl != nil {
		cols := w.tbl.Columns()
		colW := make([]int, cols)
		for c := 0; c < cols; c++ {
			colW[c] = max(10, min(18, (sw-8)/max(1, cols)))
		}
		if w.curCol < cols {
			colW[w.curCol] = min(max(colW[w.curCol]+12, 24), max(14, sw-12))
		}
		// Header row
		cx := 1
		s.DrawText(cx, topY, 4, "#   ", pal.Muted, pal.Bg, vt.AttrBold)
		cx += 5
		for c := 0; c < cols && cx < sw-1; c++ {
			cw := min(colW[c], sw-cx-1)
			fg := pal.TextDim
			if c == w.curCol {
				fg = pal.Focus
			}
			s.DrawTruncated(cx, topY, cw, w.tbl.Cell(0, c), fg, pal.Bg, vt.AttrBold)
			cx += cw + 1
		}
		// Data rows
		listH := max(1, bodyH-1)
		start := 0
		if w.curIdx >= listH {
			start = w.curIdx - listH + 1
		}
		for i := 0; i < listH && start+i < len(w.visible); i++ {
			vi := start + i
			tr := w.visible[vi]
			ry := topY + 1 + i
			rowBG := pal.Bg
			if vi == w.curIdx {
				rowBG = pal.SurfaceHi
				s.FillRect(screen.Rect{Y: ry, W: sw, H: 1}, ' ', vt.ColorDefault, rowBG, 0)
			}
			cx = 1
			s.DrawText(cx, ry, 4, fmt.Sprintf("%-4d", tr), pal.Muted, rowBG, 0)
			cx += 5
			for c := 0; c < cols && cx < sw-1; c++ {
				cw := min(colW[c], sw-cx-1)
				val := w.tbl.Cell(tr, c)
				fg := pal.Text
				if strings.TrimSpace(val) == "" {
					val = "·"
					fg = pal.Muted
				}
				bg := rowBG
				if vi == w.curIdx && c == w.curCol {
					bg, fg = pal.FocusBg, pal.Focus
					s.FillRect(screen.Rect{X: cx, Y: ry, W: cw, H: 1}, ' ', vt.ColorDefault, bg, 0)
				}
				s.DrawTruncated(cx, ry, cw, val, fg, bg, 0)
				cx += cw + 1
			}
		}
	}

	if w.prompt == promptFacet {
		ow, oh := min(54, sw-4), min(max(8, len(w.facetItems)+4), sh-4)
		ox, oy := (sw-ow)/2, (sh-oh)/2
		s.DrawBox(screen.Rect{X: ox, Y: oy, W: ow, H: oh}, pal.Focus, pal.Surface, true)
		s.DrawTruncated(ox+2, oy+1, ow-4, "FACET FILTER (space toggle · enter apply)", pal.Focus, pal.Surface, vt.AttrBold)
		for i, it := range w.facetItems {
			if i >= oh-3 {
				break
			}
			ry := oy + 2 + i
			bg, fg := pal.Surface, pal.Text
			if i == w.facetCursor {
				bg, fg = pal.FocusBg, pal.Focus
				s.FillRect(screen.Rect{X: ox + 1, Y: ry, W: ow - 2, H: 1}, ' ', vt.ColorDefault, bg, 0)
			}
			chk := "[ ]"
			if w.facetSelected[it.Value] {
				chk = "[✓]"
			}
			s.DrawTruncated(ox+2, ry, ow-4, fmt.Sprintf("%s %-28s (%d)", chk, it.Value, it.Count), fg, bg, 0)
		}
	}

	footY := sh - 1
	s.FillRect(screen.Rect{Y: footY, W: sw, H: 1}, ' ', vt.ColorDefault, pal.Surface, 0)
	if w.prompt != promptNone && w.prompt != promptFacet {
		s.DrawTruncated(1, footY, sw-2, "EDIT: "+w.promptBuf.String()+"▏", pal.Focus, pal.Surface, vt.AttrBold)
	} else {
		st := w.status
		if w.parseErr != "" {
			st = "CSV error: " + w.parseErr
		}
		s.DrawTruncated(1, footY, sw-2, st, pal.TextDim, pal.Surface, 0)
	}
}
