package mcpserve

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/agentic-research/mache/api"
	"github.com/agentic-research/mache/graph"
)

func recordsSchema(childSelector string) *api.Topology {
	return &api.Topology{Version: "v1", Nodes: []api.Node{{
		Name: "mods", Selector: "$",
		Children: []api.Node{{
			Name: "{{.name}}", Selector: childSelector,
			Refs:  []string{"{{range .uses}}{{.}}\n{{end}}"},
			Files: []api.Leaf{{Name: "doc", ContentTemplate: "{{.doc}}"}},
		}},
	}}}
}

func writeJSON(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "data.json")
	require.NoError(t, os.WriteFile(p, []byte(body), 0o644))
	return p
}

const moduleRecords = `[{"name":"A","doc":"a","uses":["B"]},{"name":"B","doc":"b","uses":[]},{"name":"C","doc":"c","uses":["B","A"]}]`

// moduleAnswers is what a session asks first of a module graph: the listing, a
// file, and who references B.
func moduleAnswers(t *testing.T, g graph.Graph) (kids []string, doc string, callers []string) {
	t.Helper()
	kids, err := g.ListChildren("mods")
	require.NoError(t, err)
	buf := make([]byte, 64)
	n, err := g.ReadContent("mods/A/doc", buf, 0)
	require.NoError(t, err)
	cs, err := g.GetCallers("B")
	require.NoError(t, err)
	for _, c := range cs {
		callers = append(callers, c.ID)
	}
	return kids, string(buf[:n]), callers
}

// `mache serve --schema S data.json` serves an array of records through the
// direct path (no ingestion into memory) and answers what the in-memory
// ingest answers. That ingest took about four minutes for the 164,464-record
// Lean graph on every start (mache-1bf0d8).
func TestServe_ARecordArrayIsServedDirectly(t *testing.T) {
	data := writeJSON(t, moduleRecords)
	schema := recordsSchema("$[*]")

	g, si, cleanup, err := buildServeGraph(data, schema)
	require.NoError(t, err)
	assert.Nil(t, si, "a single file has no watcher")
	_, direct := g.(*graph.SQLiteGraph)
	require.True(t, direct, "served by the direct path, got %T", g)
	kids, doc, callers := moduleAnswers(t, g)

	memory, _, memCleanup, err := buildMemoryServeGraph(data, schema)
	require.NoError(t, err)
	defer memCleanup()
	wantKids, wantDoc, wantCallers := moduleAnswers(t, memory)
	assert.Equal(t, wantKids, kids)
	assert.Equal(t, wantDoc, doc)
	assert.ElementsMatch(t, wantCallers, callers)
	assert.ElementsMatch(t, []string{"mods/A", "mods/C"}, callers)

	// list_directory says of a record's files what the in-memory ingest says,
	// size included: the direct path once omitted every size (mache-1bf0d8).
	for _, dir := range []string{"mods/A", "mods/B"} {
		want := callTool(t, makeListDirHandler(memory), map[string]any{"path": dir})
		got := callTool(t, makeListDirHandler(g), map[string]any{"path": dir})
		assert.JSONEq(t, want, got, dir)
		assert.Contains(t, got, `"size": 1`, dir)
	}

	// The records db is the graph's, and goes with it.
	dbPath := g.(*graph.SQLiteGraph).DBPath()
	require.FileExists(t, dbPath)
	cleanup()
	assert.NoFileExists(t, dbPath)
	assert.NoDirExists(t, filepath.Dir(dbPath))
}

// What the direct path cannot hold is ingested into memory as before, and
// still answers: a schema it refuses, and a document that is not an array.
func TestServe_FallsBackToMemoryWhenTheDirectPathCannotHoldTheData(t *testing.T) {
	for name, c := range map[string]struct {
		body   string
		schema *api.Topology
	}{
		"selector inside a record": {
			body: `[{"name":"srv","tools":[{"name":"A","doc":"a"},{"name":"B","doc":"b"}]}]`,
			schema: &api.Topology{Version: "v1", Nodes: []api.Node{{
				Name: "mods", Selector: "$",
				Children: []api.Node{{
					Name: "{{.name}}", Selector: "$[*].tools[*]",
					Files: []api.Leaf{{Name: "doc", ContentTemplate: "{{.doc}}"}},
				}},
			}}},
		},
		"an object, not an array": {
			body:   `{"name":"A","doc":"a","uses":[]}`,
			schema: recordsSchema("$"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			g, _, cleanup, err := buildServeGraph(writeJSON(t, c.body), c.schema)
			require.NoError(t, err)
			defer cleanup()
			_, inMemory := g.(*graph.MemoryStore)
			require.True(t, inMemory, "ingested into memory, got %T", g)
			buf := make([]byte, 8)
			n, err := g.ReadContent("mods/A/doc", buf, 0)
			require.NoError(t, err)
			assert.Equal(t, "a", string(buf[:n]))
		})
	}
}

func TestLoadRecords(t *testing.T) {
	db := filepath.Join(t.TempDir(), "r.db")
	n, err := graph.LoadRecords(writeJSON(t, moduleRecords), db)
	require.NoError(t, err)
	assert.Equal(t, 3, n)

	_, err = graph.LoadRecords(writeJSON(t, `{"a":1}`), filepath.Join(t.TempDir(), "o.db"))
	require.ErrorIs(t, err, graph.ErrNotRecordArray)

	for name, body := range map[string]string{
		"unterminated":          `[{"a":1}`,
		"content after":         `[{"a":1}] {"b":2}`,
		"not JSON in the array": `[{"a":1}, nope]`,
	} {
		_, err := graph.LoadRecords(writeJSON(t, body), filepath.Join(t.TempDir(), "x.db"))
		require.Error(t, err, name)
	}
}
