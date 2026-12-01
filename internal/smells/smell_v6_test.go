package smells

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/agentic-research/mache/internal/fixturedb"
	"github.com/agentic-research/mache/internal/lloschema"
)

// The smell engine on ley-line-open's projection-v6 (mache-90cb9f), whose node
// ids are integers. A rule reads them through the vocabulary as opaque keys;
// the engine renders them to paths for the finding and looks locations and
// content addresses up by the key, so a shape-agnostic rule reports the same
// findings from either projection.

func smellSpec(t *testing.T, p fixturedb.Producer) *dbQuerier {
	b := fixturedb.New(t, p)
	b.Source("pkg/a.go", "go", "")
	b.Source("pkg/b.go", "go", "")
	b.ASTNode("pkg/a.go", "source_file", "pkg/a.go", fixturedb.Span{EndByte: 900, EndRow: 90})
	b.ASTNode("pkg/a.go/function_declaration_0", "function_declaration", "pkg/a.go",
		fixturedb.Span{StartByte: 20, EndByte: 400, StartRow: 2, EndRow: 40})
	b.ASTNode("pkg/a.go/function_declaration_1", "function_declaration", "pkg/a.go",
		fixturedb.Span{StartByte: 410, EndByte: 900, StartRow: 41, StartCol: 1, EndRow: 90})
	b.ASTNode("pkg/b.go", "source_file", "pkg/b.go", fixturedb.Span{EndByte: 80, EndRow: 8})
	b.ASTNode("pkg/b.go/method_declaration", "method_declaration", "pkg/b.go",
		fixturedb.Span{StartByte: 10, EndByte: 80, StartRow: 1, EndRow: 8})
	_, f := b.Build()
	return fixtureQuerier(f)
}

func TestSmells_ShapeAgnosticRulesSameFindingsFromProjectionV4AndV6(t *testing.T) {
	for _, id := range []string{"long_function", "long_file"} {
		t.Run(id, func(t *testing.T) {
			run := func(p fixturedb.Producer) []smellFinding {
				f := smellSpec(t, p)
				out, err := RunSmellRule(context.Background(), f, embeddedRule(t, id), "", 100)
				require.NoError(t, err)
				for i := range out {
					out[i].key = nil // the raw key is a nid on one side by design
				}
				return out
			}
			v4 := run(fixturedb.Leyline)
			require.NotEmpty(t, v4, "the v4 side must find something, or the comparison is vacuous")
			assert.Equal(t, v4, run(fixturedb.LeylineV6))
		})
	}
}

// A finding on v6 names its node by path, carries the node's content address,
// and is located from _ast through the key.
func TestSmells_V6FindingIsAPathWithAHashAndALocation(t *testing.T) {
	out, err := RunSmellRule(context.Background(), smellSpec(t, fixturedb.LeylineV6), embeddedRule(t, "long_function"), "", 100)
	require.NoError(t, err)
	require.NotEmpty(t, out)
	top := out[0]
	assert.Equal(t, "pkg/a.go/function_declaration_1", top.NodeID)
	assert.Equal(t, "pkg/a.go", top.SourceID)
	assert.NotEmpty(t, top.NodeHash, "the ratchet keys construct findings on their content address")
	assert.Equal(t, 42, top.Line)
	assert.Equal(t, 2, top.Column)
}

// A rule that declares it reads meaning into node_id's shape is refused on v6,
// where it would answer wrongly, and still runs where ids are paths. No
// built-in rule declares it any more (TestEveryBuiltinRule_*); an external
// rule written against path ids still can.
func TestSmells_PathShapedRuleIsRefusedOnV6Only(t *testing.T) {
	rule := *embeddedRule(t, "long_function")
	rule.ID, rule.PathShapedIDs = "path_shaped_external", true

	_, err := RunSmellRule(context.Background(), smellSpec(t, fixturedb.LeylineV6), &rule, "", 100)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrPathShapedRule), "got %v", err)
	assert.Contains(t, err.Error(), "mache-2dc105", "the error names the work that lifts it")

	_, err = RunSmellRule(context.Background(), smellSpec(t, fixturedb.Leyline), &rule, "", 100)
	assert.NoError(t, err)
}

// A nid with no node is either an occurrence in an injected language, which
// LLO numbers in its host file but does not store (ley-line-open-260fcf), and
// is named as LLO's wire names it, as v4 named it too; or a nid in no interned
// file, which renders as no node rather than as a number dressed up as an id.
func TestRenderNodeIDs_ANidWithNoNode(t *testing.T) {
	f := smellSpec(t, fixturedb.LeylineV6)
	var fileID int64
	require.NoError(t, f.DB.QueryRow(`SELECT file_id FROM _source WHERE id = 'pkg/a.go'`).Scan(&fileID))
	injected := fileID<<lloschema.V6FileShift | 9999
	findings := []smellFinding{{key: int64(1) << 40}, {key: "kept/as/is"}, {key: injected}}
	require.NoError(t, renderNodeIDs(f, findings))
	assert.Empty(t, findings[0].NodeID)
	assert.Equal(t, "kept/as/is", findings[1].NodeID)
	assert.Equal(t, "pkg/a.go#inj@9999", findings[2].NodeID)
}

// A rule that emits no span (the node_defs-based ones emit 0 AS start_byte)
// is located from _ast by its key: on v6, the nid.
func TestEnrichLocations_V6BackfillsByKey(t *testing.T) {
	f := smellSpec(t, fixturedb.LeylineV6)
	s := scanOf(t, f)
	var nid int64
	require.NoError(t, s.conn.QueryRowContext(s.ctx, `SELECT nid FROM v_node_path WHERE path = ?`,
		"pkg/a.go/function_declaration_1").Scan(&nid))

	findings := []smellFinding{{key: nid}}
	require.NoError(t, renderNodeIDs(s, findings))
	require.NoError(t, enrichLocations(s, findings))
	assert.Equal(t, "pkg/a.go/function_declaration_1", findings[0].NodeID)
	assert.Equal(t, "pkg/a.go", findings[0].SourceID, "the file comes from _ast, through the nid")
	assert.Equal(t, 410, findings[0].StartByte)
	assert.Equal(t, 42, findings[0].Line)
}

// A custom rule written before projection-v6 reads _ast's old columns. On a
// v6 db SQLite says only "no such column"; the error must also say what to
// read instead, since the cause (LLO renamed the columns, mache v0.22.0) is
// not in the rule's repo. This is rosary's long_file_rosary, verbatim.
func TestSmells_ARuleOnRawASTColumnsIsToldToReadTheView(t *testing.T) {
	rule := &SmellRule{
		ID:          "long_file_rosary",
		Requires:    []string{"_ast"},
		ScopeColumn: "src.source_id",
		Query: "SELECT src.source_id, src.node_id, src.start_byte, src.end_byte, src.start_row, src.start_col, src.end_row AS metric " +
			"FROM _ast src WHERE src.node_kind = 'source_file' %s ORDER BY metric DESC, src.source_id",
	}

	_, err := RunSmellRule(context.Background(), smellSpec(t, fixturedb.LeylineV6), rule, "", 100)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no such column", "SQLite's own message is kept")
	assert.Contains(t, err.Error(), "v_ast", "names the view to read")
	assert.Contains(t, err.Error(), "mache-be17ce", "names the change")

	// The same rule on a projection-v4 db still runs: the hint is only for
	// the failure, never a refusal.
	_, err = RunSmellRule(context.Background(), smellSpec(t, fixturedb.Leyline), rule, "", 100)
	assert.NoError(t, err)
}
