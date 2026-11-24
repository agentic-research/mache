package mcpserve

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/agentic-research/mache/api"
	"github.com/agentic-research/mache/graph"
	"github.com/agentic-research/mache/internal/ingest"
	machetmpl "github.com/agentic-research/mache/internal/template"
)

// serveRecordsDirect serves a JSON array of records through the direct path:
// the records are loaded into a temporary records db, one row each, and
// projected on demand. ok is false when it cannot, and the caller ingests the
// file the usual way:
//
//   - the document is not an array (an object is a different shape);
//   - the schema is a source schema;
//   - the schema uses something the direct path refuses (a selector inside a
//     record, a templated root): the log names it.
//
// Ingesting a 164,464-record graph into memory took about four minutes on
// every start. The direct path loads the records and indexes their refs in
// seconds, and the engine/direct matrix holds the two to the same answers for
// any schema the direct path accepts (mache-1bf0d8, mache-b33274).
//
// The records db is not a cache: it is rebuilt on every start and removed
// when the graph closes. Caching belongs to ley-line (ley-line-open-19c59c).
func serveRecordsDirect(dataSource string, schema *api.Topology) (graph.Graph, func(), bool) {
	if filepath.Ext(dataSource) != ".json" || ingest.SchemaUsesTreeSitter(schema) {
		return nil, nil, false
	}
	dir, err := os.MkdirTemp("", "mache-records-*")
	if err != nil {
		log.Printf("serve %s: cannot make a records db (%v); ingesting into memory", dataSource, err)
		return nil, nil, false
	}
	discard := func() { _ = os.RemoveAll(dir) }
	dbPath := filepath.Join(dir, "records.db")

	start := time.Now()
	n, err := graph.LoadRecords(dataSource, dbPath)
	if err != nil {
		discard()
		if !errors.Is(err, graph.ErrNotRecordArray) {
			log.Printf("serve %s: loading records: %v; ingesting into memory", dataSource, err)
		}
		return nil, nil, false
	}
	g, err := graph.OpenSQLiteGraph(dbPath, schema, machetmpl.Render)
	if err != nil {
		discard()
		log.Printf("serve %s: %v; ingesting into memory instead", dataSource, err)
		return nil, nil, false
	}
	if err := g.EagerScan(); err != nil {
		_ = g.Close()
		discard()
		log.Printf("serve %s: scanning records: %v; ingesting into memory instead", dataSource, err)
		return nil, nil, false
	}
	log.Printf("serve %s: %d records served directly, ready in %s", dataSource, n, time.Since(start).Round(time.Millisecond))
	return g, func() { _ = g.Close(); discard() }, true
}
