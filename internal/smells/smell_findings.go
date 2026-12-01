package smells

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/agentic-research/mache/internal/lloschema"

	"github.com/agentic-research/mache/graph"
)

// smellFinding is one row of a smell scan. Byte ranges and (1-based)
// line/column let editors jump straight to the offending span. Metric
// carries a numeric score for rules that compute one (cyclomatic
// complexity, fan-out count, line length, etc.); binary rules emit 0.
type smellFinding struct {
	RuleID    string `json:"rule_id"`
	SourceID  string `json:"source_id"`
	NodeID    string `json:"node_id,omitempty"`
	StartByte int    `json:"start_byte"`
	EndByte   int    `json:"end_byte"`
	Line      int    `json:"line"`              // 1-based
	Column    int    `json:"column"`            // 1-based
	Metric    int64  `json:"metric,omitempty"`  // rule-specific score (0 omitted)
	Snippet   string `json:"snippet,omitempty"` // short source preview
	// NodeHash is the finding's CONTENT address (hex BLAKE3 of the merkle
	// subtree), empty on producers that write no node_hash. It is what makes
	// the ratchet survive a refactor: the same code carries the same hash at
	// whatever path it lives (verified — an identical function at a/thing.go
	// and b/deep/moved.go hashes identically), so moved debt stays
	// grandfathered and a vacated path stops spending an allowance
	// (mache-dd45a3).
	NodeHash string `json:"node_hash,omitempty"`
	// Group identifies the set this finding belongs to, for a Grouped rule:
	// a short digest of the rule's group_key. Findings with the same Group
	// are instances of one thing. Empty for every other rule.
	Group string `json:"group,omitempty"`
	// key is the node as the rule returned it, which is what the _ast
	// lookups below join on: the same string as NodeID on projection-v4, and
	// a nid on projection-v6, where NodeID is that nid's rendered path
	// (mache-90cb9f). Never serialized.
	key any
}

// ensureSmellQueryContext installs the canonical views/tables (v_defs,
// v_refs, v_test_nodes, v_doc_refs) and loads the capnp binding sidecar on
// the scan's connection. v_test_nodes and v_doc_refs are materialized TEMP
// TABLEs, not views, specifically so their cost is paid once per scan rather
// than once per rule (see ensureTestNodesView's comment): re-materializing
// them per rule measured ~9s/rule on a mid-size Rust repo's leyline .db
// (mache-808b0b). openSmellScan is its only caller, so a run pays it once
// however many rules it executes.
func ensureSmellQueryContext(s *smellScan) error {
	if err := EnsureCanonicalViews(s); err != nil {
		return err
	}
	// Capnp readthrough (mache-190508 step 3): if this scan knows its
	// dbPath AND a sibling .bindings.capnp event log exists, load its
	// records into the per-connection _capnp_binding_refs TEMP table.
	// v_refs is already configured to UNION over that table (in
	// EnsureCanonicalViews); empty table -> no extra rows.
	return lloschema.LoadCapnpBindings(s, s.DBPath())
}

// RunSmellRule executes one rule's SQL, optionally scoped to one source, on a
// scan of its own. A caller running several rules opens one scan and calls
// runSmellRuleQuery per rule, so the vocabulary is installed once.
func RunSmellRule(ctx context.Context, qg graph.RefsQuerier, rule *SmellRule, sourceID string, limit int) ([]smellFinding, error) {
	s, err := openSmellScan(ctx, qg)
	if err != nil {
		return nil, err
	}
	defer func() { _ = s.Close() }()
	return runSmellRuleQuery(s, rule, sourceID, limit)
}

// runSmellRuleQuery executes rule's SQL on s, whose connection holds the
// vocabulary the rule reads.
func runSmellRuleQuery(qg *smellScan, rule *SmellRule, sourceID string, limit int) ([]smellFinding, error) {
	if err := refuseOnOpaqueIDs(qg, rule); err != nil {
		return nil, err
	}
	scope := ""
	args := []any{}
	if sourceID != "" && rule.ScopeColumn != "" {
		scope = "AND " + rule.ScopeColumn + " = ?"
		args = append(args, sourceID)
	}

	query := fmt.Sprintf(rule.Query, scope) + fmt.Sprintf(" LIMIT %d", limit)

	rows, err := qg.QueryRefs(query, args...)
	if err != nil {
		return nil, withViewHint(rule, err)
	}
	defer func() { _ = rows.Close() }()

	var out []smellFinding
	for rows.Next() {
		var (
			src       string
			key       any
			startByte int
			endByte   int
			startRow  int
			startCol  int
			metric    int64
			groupKey  sql.NullString
		)
		dest := []any{&src, &key, &startByte, &endByte, &startRow, &startCol, &metric}
		if rule.Grouped {
			dest = append(dest, &groupKey)
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		out = append(out, smellFinding{
			RuleID:    rule.ID,
			SourceID:  src,
			key:       key,
			StartByte: startByte,
			EndByte:   endByte,
			Line:      startRow + 1, // tree-sitter is 0-indexed; agents expect 1-based
			Column:    startCol + 1,
			Metric:    metric,
			Group:     groupDigest(groupKey),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Release the connection before the enrichment query so we don't hold
	// two open cursors on a single-connection backend.
	_ = rows.Close()
	// Ids before anything that compares them: isFileLevel asks whether a
	// node IS its file, which only a rendered path can answer on v6.
	if err := renderNodeIDs(qg, out); err != nil {
		return nil, err
	}
	// Content addresses first: the ratchet keys on them, so a finding without
	// one silently degrades to path keying (mache-dd45a3).
	if err := enrichNodeHashes(qg, out); err != nil {
		return nil, err
	}
	if err := enrichLocations(qg, out); err != nil {
		return nil, err
	}
	return out, nil
}

// groupDigest is a finding's Group: the first 12 hex digits of the SHA-256 of
// its rule's group_key, or empty when the rule returned none. The key itself
// can run to thousands of characters (duplicate_code's is a whole function's
// structure), which is no use as an identifier.
func groupDigest(key sql.NullString) string {
	if !key.Valid || key.String == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(key.String))
	return hex.EncodeToString(sum[:6])
}

// enrichLocChunk bounds the _ast IN(...) lookup batch size, kept well under
// SQLite's default 999 bound-variable limit so a rule returning thousands of
// findings can't blow the query (var for test injection).
var enrichLocChunk = 900

// enrichLocations backfills byte/line/column on findings whose rule left them
// at the zero-location default. The node_defs-based rules (dead_code,
// duplicate_definitions, god_file, fan_out_skew, untested_function) emit
// `0 AS start_byte` in SQL because node_defs/nodes don't carry spans — but the
// span already ships in _ast keyed by node_id (mache-ae54d8). One batched
// lookup patches every still-zero finding. No-op when _ast is absent (the
// standalone tree-sitter backend) — the query errors and findings keep their
// file-level location, an honest degradation. _ast-native rules (long_function,
// cyclomatic, …) already compute a span in SQL and are left untouched.
// enrichNodeHashes fills in each finding's content address from `_ast`.
//
// Only CONSTRUCT-level findings get one. File-level findings are
// deliberately left path-keyed.
//
// "File-level" is TWO shapes, and mache-dd45a3 shipped having handled only
// the first. god_file emits an empty node_id. long_file emits a node_id
// that IS the file — `src.node_id` on the file's own `_ast` row, where the
// node id and the source id are the same string. Keying on "no node_id"
// therefore let long_file through, and its three baseline entries were
// hash-keyed on whole-file hashes: any edit to a long file re-flagged it
// as new debt it did not add. Found by this gate failing on a test file
// that only grew.
//
// The correct test is whether the finding's node IS the file, whatever
// route the rule took to say so.
//
// The tempting move is to key them on the file's own `_ast` row, which does
// exist. Measured, that is a trap: a file's merkle hash covers its whole
// content, so ANY edit changes it — verified, one appended function took
// 6e1abfb0… to 15986e62…. A god_file entry keyed that way would stop matching
// the moment anyone touched the file, so the next PR editing any of the
// thirteen current god files would fail the gate on debt it did not add.
// That is a worse failure than the one this fixes, and in the opposite
// direction.
//
// For "this FILE is too big", the path IS the identity. Move-invariance is
// what construct-level findings need, because a construct is what gets moved.
//
// A producer with no `_ast` leaves every hash empty, and the ratchet falls
// back to path keying for those findings too. That degradation is deliberate
// and documented rather than an error: a standalone backend genuinely has no
// content address to offer.
// isFileLevel reports whether a finding is about a whole FILE rather than a
// construct inside one, and so must stay keyed on its path.
//
// A file's merkle hash covers all of its content, so it changes on any edit.
// Content-keying a file-level finding would revoke its grandfathering the
// moment anyone touched the file — a gate failure on debt the author did not
// add, which is the same defect the content keying exists to fix, pointed the
// other way.
//
// Two shapes qualify: no node at all (god_file emits `” AS node_id`), and a
// node that IS the file (long_file emits the file's own `_ast` row, whose
// node_id equals the source_id).
func isFileLevel(f smellFinding) bool {
	return f.NodeID == "" || f.NodeID == f.SourceID
}

// ErrPathShapedRule is returned for a rule marked PathShapedIDs on a database
// whose node ids are not paths.
var ErrPathShapedRule = errors.New("rule reads node ids as paths, which projection-v6 does not store")

// viewForRawTable is the stable view for each ley-line-open table a rule
// could name directly (mache-be17ce).
var viewForRawTable = map[string]string{
	"_ast":      "v_ast",
	"nodes":     "v_nodes",
	"node_defs": "v_defs",
	"node_refs": "v_refs",
}

// withViewHint adds the fix to a "no such column" from a rule that names a
// ley-line-open table in Requires. Such a rule was written against LLO's
// column names, which projection-v6 changed (mache v0.22.0); SQLite's message
// alone does not say so, and the change is not in the rule author's repo.
// It reads the rule's declared tables, not its SQL, and never refuses.
func withViewHint(rule *SmellRule, err error) error {
	if !strings.Contains(err.Error(), "no such column") {
		return err
	}
	var raw, views []string
	for _, t := range rule.Requires {
		if v, ok := viewForRawTable[t]; ok {
			raw, views = append(raw, t), append(views, v)
		}
	}
	if len(raw) == 0 {
		return err
	}
	return fmt.Errorf("%w; this rule reads %s directly, whose columns ley-line-open's "+
		"projection-v6 renamed (mache v0.22.0, mache-be17ce): read %s instead and name "+
		"it in Requires (see examples/smell-rules/)",
		err, strings.Join(raw, ", "), strings.Join(views, ", "))
}

// refuseOnOpaqueIDs refuses a PathShapedIDs rule on projection-v6, whose node
// ids are integers: running it would answer, wrongly, rather than fail.
func refuseOnOpaqueIDs(qg graph.RefsQuerier, rule *SmellRule) error {
	if !rule.PathShapedIDs {
		return nil
	}
	v6, err := lloschema.TableHasColumn(qg, "nodes", "nid")
	if err != nil {
		return fmt.Errorf("rule %s: probe nodes.nid: %w", rule.ID, err)
	}
	if v6 {
		return fmt.Errorf("rule %s: %w (mache-2dc105)", rule.ID, ErrPathShapedRule)
	}
	return nil
}

// renderNodeIDs sets each finding's NodeID from the key its rule returned:
// the key itself on projection-v4, where a node id is its path, and the
// address of the nid on projection-v6, with shared ancestors named once. An
// occurrence LLO stores no node for (an injected language,
// ley-line-open-260fcf) is named as LLO's wire names it
// (lloschema.OccurrencePath), as v4 named it too.
func renderNodeIDs(qg graph.RefsQuerier, findings []smellFinding) error {
	var r *lloschema.PathRenderer
	for i := range findings {
		switch k := findings[i].key.(type) {
		case string:
			findings[i].NodeID = k
		case int64:
			if r == nil {
				r = lloschema.QuerierRenderer(qg)
			}
			path, ok, err := r.OccurrencePath(k)
			if err != nil {
				return fmt.Errorf("render node %d: %w", k, err)
			}
			if ok {
				findings[i].NodeID = path
			}
		}
	}
	return nil
}

// astRowsByKey reads cols from v_ast for every node key, in chunks under
// SQLite's bound-variable limit, calling row with each result (node_id first,
// then cols). v_ast is the vocabulary's view over _ast, installed by
// ensureSmellQueryContext, so the same lookup reads both projections.
func astRowsByKey(qg graph.RefsQuerier, keys []any, cols string, row func(*sql.Rows) error) error {
	for start := 0; start < len(keys); start += enrichLocChunk {
		batch := keys[start:min(start+enrichLocChunk, len(keys))]
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(batch)), ",")
		rows, err := qg.QueryRefs("SELECT node_id, "+cols+" FROM v_ast WHERE node_id IN ("+placeholders+")", batch...)
		if err != nil {
			return err
		}
		for rows.Next() {
			if err := row(rows); err != nil {
				_ = rows.Close()
				return err
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		_ = rows.Close()
	}
	return nil
}

// hasAST reports whether the producer wrote an _ast mache can read.
func hasAST(qg graph.RefsQuerier) (bool, error) {
	body, err := lloschema.ASTSelect(qg)
	return body != "", err
}

func enrichNodeHashes(qg graph.RefsQuerier, findings []smellFinding) error {
	keys := make([]any, 0, len(findings))
	seen := make(map[any]bool, len(findings))
	for _, f := range findings {
		if isFileLevel(f) || seen[f.key] {
			continue // file-level finding, or already queued
		}
		seen[f.key] = true
		keys = append(keys, f.key)
	}
	if len(keys) == 0 {
		return nil
	}
	_, hasHash, err := lloschema.NodeHashExpr(qg, "_ast", "")
	if err != nil {
		return fmt.Errorf("enrich node hashes: %w", err)
	}
	if !hasHash {
		return nil // standalone producer: path keying, by design
	}

	byNode := make(map[any]string, len(keys))
	err = astRowsByKey(qg, keys, "hex(node_hash)", func(rows *sql.Rows) error {
		var key any
		var hash sql.NullString
		if err := rows.Scan(&key, &hash); err != nil {
			return err
		}
		if hash.Valid && hash.String != "" {
			// Normalize case: SQL hex() returns UPPERCASE while the
			// incremental memo carries lowercase. Identical content
			// reaching the ratchet under two spellings would key as two
			// different findings — caught by the memo-vs-full-scan
			// byte-equality test, which is exactly what it is for.
			byNode[key] = strings.ToLower(hash.String)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("enrich node hashes: _ast lookup: %w", err)
	}
	for i := range findings {
		if isFileLevel(findings[i]) {
			continue
		}
		if h, ok := byNode[findings[i].key]; ok {
			findings[i].NodeHash = h
		}
	}
	return nil
}

func enrichLocations(qg graph.RefsQuerier, findings []smellFinding) error {
	needsLoc := func(f smellFinding) bool { return f.StartByte == 0 && f.Line <= 1 }
	keys := make([]any, 0)
	seen := make(map[any]bool)
	for i := range findings {
		f := findings[i]
		if f.NodeID == "" || (!needsLoc(f) && f.SourceID != "") {
			continue // already fully located, or no node to key on
		}
		if !seen[f.key] {
			seen[f.key] = true
			keys = append(keys, f.key)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	// _ast is absent on the standalone tree-sitter backend — that's an
	// expected no-op, not an error. Probe once (rather than string-matching a
	// "no such table" failure) so that any error from the chunked lookups below
	// is a genuine query failure we must surface, not silent location loss.
	ok, err := hasAST(qg)
	if err != nil {
		return fmt.Errorf("enrich locations: probe _ast: %w", err)
	}
	if !ok {
		return nil
	}

	type loc struct {
		sourceID           string
		startByte, endByte int
		startRow, startCol int
	}
	byNode := make(map[any]loc, len(keys))
	err = astRowsByKey(qg, keys, "source_id, start_byte, end_byte, start_row, start_col", func(rows *sql.Rows) error {
		var (
			key              any
			srcID            string
			sb, eb           int
			startRow, startC sql.NullInt64
		)
		if err := rows.Scan(&key, &srcID, &sb, &eb, &startRow, &startC); err != nil {
			return err
		}
		byNode[key] = loc{srcID, sb, eb, int(startRow.Int64), int(startC.Int64)}
		return nil
	})
	if err != nil {
		// _ast exists (probed above) yet the lookup failed — a real error
		// (e.g. too-many-variables); surface it instead of swallowing.
		return fmt.Errorf("enrich locations: _ast lookup: %w", err)
	}

	for i := range findings {
		l, ok := byNode[findings[i].key]
		if !ok {
			continue
		}
		// Backfill the span only when the rule left it zero (don't clobber
		// SQL-computed spans from _ast-native rules).
		if needsLoc(findings[i]) {
			findings[i].StartByte = l.startByte
			findings[i].EndByte = l.endByte
			findings[i].Line = l.startRow + 1
			findings[i].Column = l.startCol + 1
		}
		// Backfill the file when the rule's source_file fallback was empty.
		if findings[i].SourceID == "" {
			findings[i].SourceID = l.sourceID
		}
	}
	return nil
}

// populateSnippets fills the Snippet field on each finding. We batch by
// source_id so a file's _source bytes are read at most once.
func populateSnippets(qg graph.RefsQuerier, findings []smellFinding) {
	if len(findings) == 0 {
		return
	}
	sources := newSourceReader(qg)
	for i := range findings {
		// A source that cannot be read gives no snippet.
		src, err := sources.bytes(findings[i].SourceID)
		if err != nil {
			continue
		}
		const padding = 30
		s := max(findings[i].StartByte-padding, 0)
		e := min(findings[i].EndByte+padding, len(src))
		if s < e {
			snippet := string(src[s:e])
			snippet = strings.ReplaceAll(snippet, "\n", " ")
			findings[i].Snippet = strings.TrimSpace(snippet)
		}
	}
}

// sourceReader reads source files as they were parsed, which is what
// findings' offsets refer to, each at most once. Reading only
// _source.content left every snippet empty on a real leyline db, where that
// column is NULL and the bytes live in source_blobs (mache-46c59d).
type sourceReader struct {
	qg graph.RefsQuerier
	// cols is the _source column list for this database, resolved on first
	// use; colsErr is why it could not be.
	cols    string
	colsErr error
	probed  bool
	// read holds every source asked for; nil marks one that could not be
	// read, so it is not tried again.
	read map[string][]byte
}

func newSourceReader(qg graph.RefsQuerier) *sourceReader {
	return &sourceReader{qg: qg, read: map[string][]byte{}}
}

// bytes is the parsed bytes of sourceID. A source that is missing or fails
// verification (mache-c1eb7a) is an error.
func (r *sourceReader) bytes(sourceID string) ([]byte, error) {
	if src, ok := r.read[sourceID]; ok {
		if src == nil {
			return nil, fmt.Errorf("no source for %s", sourceID)
		}
		return src, nil
	}
	r.read[sourceID] = nil
	if !r.probed {
		r.cols, r.colsErr = lloschema.SourceColumns(r.qg)
		r.probed = true
	}
	if r.colsErr != nil {
		return nil, fmt.Errorf("read source of %s: %w", sourceID, r.colsErr)
	}
	rows, err := r.qg.QueryRefs("SELECT "+r.cols+" FROM _source WHERE id = ?", sourceID)
	if err != nil {
		return nil, fmt.Errorf("read source of %s: %w", sourceID, err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, fmt.Errorf("no source stored for %s", sourceID)
	}
	var s lloschema.SourceScan
	if err := rows.Scan(s.Targets()...); err != nil {
		return nil, fmt.Errorf("read source of %s: %w", sourceID, err)
	}
	src, err := s.Bytes()
	if err != nil {
		return nil, fmt.Errorf("read source of %s: %w", sourceID, err)
	}
	if src == nil {
		src = []byte{}
	}
	r.read[sourceID] = src
	return src, nil
}

// smellResponse is the on-the-wire envelope for a single rule's run. Both
// consumers of the smell engine emit it: the find_smells MCP tool and the
// find-smells CLI's json/md formats.
//
// It lives here, constructed by one function, because the two paths had
// already drifted while both "looked right" in isolation. They are supposed to
// be the same rules over the same .db producing the same answer — that is what
// makes a committed baseline generated by the CLI meaningful to an agent
// calling the MCP tool.
type smellResponse struct {
	Rule  string `json:"rule"`
	Total int    `json:"total"`
	// Truncated reports that Total is a floor rather than a count: the query
	// returned as many rows as the cap allowed, so an unknown number more may
	// exist.
	//
	// Without it the envelope is indistinguishable between "this repo has 200
	// findings" and "here are the first 200 of some larger number" — and the
	// second is the common case on anything big. Measured on mache's own
	// 862-file tree at the default cap of 200: cyclomatic_complexity has 3,980
	// findings, magic_int_in_comparison 1,430, duplicate_code 340. Three of
	// fourteen rules, under-reported by up to 20x, with nothing in the payload
	// saying so (mache-2b1ea7).
	//
	// Omitted when false so a clean, complete result keeps its existing shape.
	Truncated bool           `json:"truncated,omitempty"`
	Findings  []smellFinding `json:"findings"`
}

// newSmellResponse builds the envelope, normalizing a nil finding set to an
// empty slice.
//
// That normalization is contract, not cosmetics: a nil slice marshals to
// `null`, which forces every JSON consumer to special-case the clean-gate
// case — the common one — and diverges from --format=sarif, which always
// emits arrays. The CLI did this and the MCP handler did not, so the identical
// clean run serialized as `"findings": []` from one path and `"findings":
// null` from the other.
// limit is the cap the query ran under, used to detect truncation. Pass
// noSmellLimit when the caller did not impose one.
//
// The detection is len(findings) >= limit, which is deliberately CONSERVATIVE:
// a rule with exactly limit findings is reported as possibly truncated when it
// is not. That direction is the safe one — over-warning costs a reader one
// re-run with a higher cap, while under-warning is the silence this exists to
// end. Getting it exact would mean asking the database for a count, which for
// these analytic queries costs as much as producing the rows.
//
// `>=` rather than `==` because a caller handing over MORE rows than the cap is
// a caller bug, and answering "complete" for it would be the worst outcome
// available. SQL LIMIT makes that unreachable today; the predicate does not
// depend on it staying unreachable.
func newSmellResponse(ruleID string, findings []smellFinding, limit int) smellResponse {
	if findings == nil {
		findings = []smellFinding{}
	}
	return smellResponse{
		Rule:      ruleID,
		Total:     len(findings),
		Truncated: limit > 0 && len(findings) >= limit,
		Findings:  findings,
	}
}

// noSmellLimit marks a call that ran without a cap, so truncation is impossible.
const noSmellLimit = 0

func jsonOrPanic(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "marshal: %v"}`, err)
	}
	return string(b)
}
