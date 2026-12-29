package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"ofam.dev/o-csv-v3/app"
	ochazuke "ofam.dev/ochazuke-v3"
)

const sampleCSV = `id,status,note
1,paid,"first note"
2,failed,
3,failed,
4,paid,urgent
`

func TestSparseJumpEditUndoFacetAndWindowedBrightAPI(t *testing.T) {
	w := app.New("orders.csv", sampleCSV)

	// Move right twice to sparse "note" column (col 2: "first note", "", "", "urgent").
	ochazuke.Drive(w, ochazuke.Size{W: 80, H: 16},
		ochazuke.TermKey{Name: "l"},
		ochazuke.TermKey{Name: "l"},
		ochazuke.TermKey{Name: "g"},
		ochazuke.TermKey{Name: "j"},
	)
	r, c := w.Cursor()
	if r != 3 || c != 2 {
		t.Fatalf("g j should skip empty rows straight to visible row 3, got (%d, %d)", r, c)
	}

	// g k jumps right back to row 0!
	ochazuke.Drive(w, ochazuke.Size{W: 80, H: 16},
		ochazuke.TermKey{Name: "g"},
		ochazuke.TermKey{Name: "k"},
	)
	r, _ = w.Cursor()
	if r != 0 {
		t.Fatalf("g k should jump back to row 0, got %d", r)
	}

	// Format-preserving cell edit + undo restores original CSV including quotes!
	ochazuke.Drive(w, ochazuke.Size{W: 80, H: 16},
		ochazuke.TermKey{Name: "e"},
		ochazuke.TermKey{Name: "ctrl+u"},
		ochazuke.TermKey{Name: "h", Rune: 'h'},
		ochazuke.TermKey{Name: "i", Rune: 'i'},
		ochazuke.TermKey{Name: "enter"},
	)
	if !strings.Contains(w.Text(), `1,paid,"hi"`) {
		t.Fatalf("expected updated cell, got:\n%s", w.Text())
	}
	ochazuke.Drive(w, ochazuke.Size{W: 80, H: 16}, ochazuke.TermKey{Name: "u"})
	if w.Text() != sampleCSV {
		t.Fatalf("undo did not preserve original CSV:\n%s", w.Text())
	}

	// Windowed Bright API read (offset=1, limit=2)
	in := strings.NewReader(`{"id":1,"method":"page.read","params":{"offset":1,"limit":2}}` + "\n" + `{"id":2,"method":"page.do","params":{"action":"app.quit"}}` + "\n")
	var out bytes.Buffer
	if err := ochazuke.ServeBright(context.Background(), app.New("orders.csv", sampleCSV), in, &out); err != nil {
		t.Fatalf("ServeBright: %v", err)
	}
	var resp struct {
		Data ochazuke.ReadResult `json:"data"`
	}
	firstLine := strings.Split(strings.TrimSpace(out.String()), "\n")[0]
	if err := json.Unmarshal([]byte(firstLine), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Data.Total != 4 || resp.Data.Offset != 1 || len(resp.Data.Rows) != 2 {
		t.Fatalf("unexpected windowed response: total=%d offset=%d len=%d", resp.Data.Total, resp.Data.Offset, len(resp.Data.Rows))
	}
}
