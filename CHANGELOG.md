# Changelog

All notable changes to mache are documented here. This project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html); pre-1.0 minor
bumps may include breaking changes.

## [Unreleased]

## [v0.23.0] — 2026-12-02

### Added

- **`mache serve` serves a JSON array of records without ingesting it**
  (`mache-1bf0d8`). `mache serve --schema S data.json` loads the records into
  a temporary records db, one row each, and answers through the direct path,
  which the engine/direct matrix holds to the engine's answers. Ingesting the
  164,464-record Lean graph into memory took minutes on every start. A schema
  the direct path refuses, a document that is not an array, and source
  schemas are ingested into memory as before, and the log says why. The
  records db is rebuilt on each start and removed on exit; it is not a cache.

- **A data source served straight from its records answers `find_callers`,
  `find_definition` and `get_impact`** (`mache-1bf0d8`). The direct path (a
  `.db` whose `results(id, record)` table holds one JSON per row, projected on
  demand with no ingestion) ignored a schema's `refs` and recorded no
  definitions, so only the materialised projection could answer who
  references what. Its scan now renders `refs` per record and defines each
  leaf directory under its name. On a 164,464-record, 743,543-reference graph
  that is about 4 s from records to answering, against 40 s and nine times the
  disk for the materialised form, with the same answers.

- **`find_clones` says what differs between the copies** (`mache-202b81`).
  A clone set is functions with the same structure, and structure does not
  record names, constants or operators: `if x > 0` and `if x < 0` are the same
  shape. Each set now carries `identical_modulo_renames` (the copies are the
  same code apart from what each calls its own parameters and locals) and
  `differences`, which lists every other place they disagree as a `literal`,
  an `operator`, or a `reference` (a called function, field or type), with
  each copy's text and line. Comments are not differences. On mache itself, 4
  of 33 production sets are identical apart from renames; the rest name what a
  shared helper would have to take as a parameter.

- **`find_clones`: which functions are copies of each other** (`mache-01833e`).
  A new MCP tool that returns clone sets: functions with the same structure,
  whatever their names and constants, ranked by how much code one shared
  helper would remove, each copy with its file, line and a snippet. It is the
  `duplicate_code` rule's own findings, grouped by a key that rule's query now
  returns, so the tool and the gate cannot disagree about what a clone is;
  `find_smells` reports the same key as `group`. Go only, whole functions,
  exact structure: near-miss copies and repeated blocks inside otherwise
  different functions are not detected, the response says so, and each gap is
  pinned by a test that fails the day it closes.

- **A `refs` template that renders several lines adds one token per line**
  (`mache-de3518`, #820). A list-valued field now takes one template,
  `"refs": ["{{range .imports}}{{.}}\n{{end}}"]`, where it used to need a
  guarded template per possible index. A single-line ref is unchanged.

- **`symbol` and `token` are interchangeable** on `find_callers`,
  `find_definition`, `get_impact` and `get_dataflow` (`mache-de23b7`, #820).
  Each tool keeps its documented name and accepts the other, so the spelling
  learned from one tool works on the next.

- **`list_directory` shows files leyline did not parse** (`mache-3a375a`).
  On a projection-v7 `.db`, `_tree` records every file and directory leyline
  saw, and it is now the authority on what a listing shows: a file no parser
  projected (a binary, a text file in a language leyline has no parser for)
  is listed with `"unparsed": true` and no symbol children, and a directory
  holding only such files lists too. Every file carries `"diagnostic"` when
  the parse recorded one (`_parse_diagnostics`), so a file that parsed with
  errors says so where it is listed. `read_file` reads an unparsed text file
  from the bytes leyline stored; a binary one is refused with its size.

- **`get_diagnostics` reports what leyline's parse recorded** (`mache-3a375a`).
  A projection-v7 `.db` carries `_parse_diagnostics`: each file that parsed
  with error nodes (`symbol_kind` `parse`) or could not be projected at all
  (`unprojected`), with the parse's message and position. `get_diagnostics`
  returns those first, as LSP-shaped diagnostics with source `leyline-parse`,
  and then the language server's. They need no LSP enrichment, so on such a
  `.db` the tool now answers even without an `_lsp` table or a `file`
  argument; a `kind` filter excludes them, since they are file-level.

### Changed

- **ley-line-open pin: v0.30.0 → v0.31.0, wire major 3** (`mache-1f85ec`).
  Mache now requires a v0.31.0 daemon and refuses an older one at startup:
  the daemon's `query` reply changed shape (rows are lists of cells), and the
  two tools that read through it, `get_type_info` and `get_diagnostics` with
  a `file`, would otherwise have received the new cells as if they were
  values, with no error. The reply is decoded by ley-line's own typed client,
  and a reply the daemon cut short is an error, not a partial answer. Parsed
  databases are unaffected: the same tree parses identically under both
  releases, so nothing is rebuilt.

- **leyline v0.30.0 is the pinned backend** (`mache-d7b8db`). Tags `v0.30.0`
  and `clients/go/leyline-schema/v0.30.0` (commit `de638aea`); the four
  binary digests come from the release's `SHA256SUMS`, checked against the
  downloaded assets. It is an execution-boundary release on LLO's side
  (rootfs manifest v2, `WorkspaceGrant.writeScope`, connection fields) and
  changes nothing mache reads: the projection stays `projection-v13` and
  extraction epoch 7, the IR `merkle-ast-v3`, the wire major 2 and
  `compat_min` 0.6.0. One tree parsed by v0.29.0 and v0.30.0 has the same
  `sqlite_master`, the same `_meta` (`derived_from` included, so the
  storeRoot and parserId are unchanged and no projection or sheaf hash
  re-derives), the same row counts and the same rows; only `nodes.mtime`, a
  wall clock, differs. `leyline_version` reports `schema_version` 0.30.0
  because `execution/v1` grew; `clients/go` is untouched between the tags.
  LLO's ADR-0049 (deployment configuration) ships in this release as the
  `config.leyline/v1` specification and a library resolver only: the daemons
  still read `LEYLINE_*` variables, so the removed-variable refusal
  (`mache-0be425`) and the epoch-8 lineage bump (`mache-46d36d`) both wait
  for a later release. Release parity against the v0.29.0 pin differs only in
  `get_sheaf_status.leyline` (the expected version, the resolved path and the
  version string); smells across the pin on an unchanged tree: 0 new, 0
  vanished. The baseline was not regenerated.

- **A `.db` whose leyline projection mache does not know is refused, not
  warned about** (`mache-86e215`). Opening a db whose `_meta` declares a
  `projection_schema_version` outside the shapes mache has been checked
  against (projection-v2 through v13) now fails with
  `graph.ErrUnknownProjection`, naming the shape found, the shapes this mache
  reads, and the rebuild (`$(mache leyline path) parse`). It used to log a
  warning and read the db anyway, so a db built by a newer leyline — from a
  library caller, a cache, or a user — was read silently with the wrong shape;
  LLO's projection-v14 adds a comment/shebang/directive class model a v13
  reader would misfold, and LLO's ADR-0048 assumes a v13 consumer refuses it.
  The check runs once, in `graph.CheckProjection`, at every entry point that
  opens a db: `graph.Open`/`OpenSQLiteGraph` (`mache serve`, where a session's
  tools report it as a tool error and the daemon keeps running; the NFS mount;
  `mache pack`), `graph.OpenWritableGraph` (the writable arena mount), and
  `mache find-smells --db` (exit 4). A db that declares no projection (every
  pre-`_meta` arena and `mache build` output) and every known projection open
  as before.

- **leyline v0.29.0 is the pinned backend** (`mache-7bdcc6`). Its
  projection-v13 writes every comment as an occurrence and its extraction
  epoch 7 carries value refs; mache reads both (the two entries below and
  `mache-3465b9`). One tree parsed by v0.28.0 and v0.29.0 has the same
  tables, `node_hash` values and `storeRoot`; the `parserId` moves, and
  each release refuses the other's arena, so the parse cache and the managed
  daemon's arena start cold once. A control block now has one daemon
  (`<stem>.daemon-lock`); mache's adopt-or-spawn and its `<ctrl>.lock` lease
  are unchanged. The leyline-schema Go module moves with it (additive:
  `sigma.ClaimOf`, the execution error envelope).

- **Value references count as uses, not as calls** (`mache-c5e2f9`). From
  leyline v0.29.0 (extraction epoch 6 and on) `node_refs` also records a name
  in value position: `var h = helper`, `register(helper)`, `return err`, a
  literal element, a method value. `v_refs` gains `node_kind` and `is_value`
  (a ref in Go, Rust, Python, JavaScript, TypeScript, Java, C or C++ whose
  kind is not a call anchor). `dead_code` and `untested_function` read every
  ref, so a function used only as a value is live, and a function a test
  takes as a value is tested. `fan_out_skew` and the most-referenced ranking
  (`get_architecture`'s `most_referenced` and dependency layers, `get_overview`'s
  `ref_tokens`, `mache pack`, communities) leave value refs out, so a local
  passed to a callee is not a receiver or a hub. That includes Go's argument
  and composite-literal identifiers, which leyline recorded before epoch 6 and
  these counted until now. `find_callees` (and `get_impact`'s callees) leave
  them out too: a function's callees are what it invokes, not the names it
  passes. `find_callers` is unchanged: a value site is a caller, anchored at
  its container.

- **Comments fold into the construct they document** (`mache-1e3d11`,
  `mache-a83451`). From leyline v0.29.0 (projection-v13) every comment is an
  `_ast` and `nodes` occurrence. mache does not show them as nodes:
  `list_directory`, `get_overview` and the mount list no `comment_N`,
  `line_comment_N` or `block_comment` entries, and no path resolves to one. A
  doc comment (the comment run directly above a construct, with no blank
  line, of any comment kind: Go's `comment`, Rust's and Java's
  `line_comment`/`block_comment`, reaching over Rust attributes) extends the
  construct: its `source` leaf, `location` and write-back origin start at the
  doc comment, as they did before leyline became the only parser. `v_ast`
  gains `is_comment`; a comment's `subtree_lo`/`subtree_hi` range is empty and
  a code node's range holds no comment, since a comment's nid follows all of
  its file's code. `duplicate_code` erases every comment kind, and schema
  inference ignores comments.

- **`mache serve --mount` works again** (`mache-e0605e`). Every session of
  a `--mount` server failed. A client without MCP roots got "workspace root
  unavailable", and one that answered roots had its root turned into a
  positional source, which `--mount` refuses. Mount mode now serves the
  composite of its mounts to every session, without asking for a root, and
  each mount gets the schema inferred for its own tree (or `--schema`)
  instead of one shared schema.

- **`get_communities` reports the same modularity every time** (`mache-a76e43`).
  The modularity sum ran in Go's randomized map order, so the same
  communities came back with a modularity differing in the last digits from
  run to run. Release parity of a binary against itself caught it. The sum
  now runs in a fixed order.

- **`MACHE_HOME` relocates mache's home, and tests and `task ci` leave
  `~/.mache` alone** (`mache-6d5e62`). mache resolved `~/.mache` separately at
  about ten sites, and only the project registry refused a test's write to
  the real one. So tests and `task ci` filled a developer's `~/.mache` with
  fixture projects, a reset arena and parse caches of hundreds of MB per
  checkout. One resolver (`internal/machehome`) now serves every state path
  and honours `MACHE_HOME`; under `go test` it refuses the real `~/.mache`
  for state (the pinned-binary cache stays shared). `task install:verify`
  and the smell gate run with `MACHE_HOME` set to a per-checkout directory
  under `/tmp` whose `bin/` links the real binary cache. `mache mount` no
  longer reads `~/.mache` when given both a schema and a data path, and
  `mache install` restarts the supervised daemon only when it replaced the
  binary that daemon runs. Installing a copy elsewhere (`--bin-dir`)
  restarted your daemon for nothing, and install-verify did that on every
  `task ci`.

- **`mache mount --control` holds leyline's control-block lease**
  (`mache-6b6a90`). From leyline v0.28.0, `--reset-arena` replaces a control
  block's file, refusing while anyone holds the shared lease on
  `<control>.lock`. Every leyline daemon holds it, and now mache does too
  while it maps a control block, so a reset can no longer swap the file out
  from under a running mount, which then never saw another publish. The
  version-mismatch error now points at `--reset-arena` instead of asking
  you to delete the file.

- **A leyline daemon that fails to start says why** (`mache-e70109`). mache
  used to discard the managed daemon's stderr, so a startup failure read
  only "exit status 1". After an upgrade, a control block left by an older
  leyline stopped the daemon on every session with nothing saying so. The
  error now carries what leyline printed. With leyline v0.28.0 that case
  recovers by itself: the upgrade makes mache cold-start the arena, and
  `--reset-arena` now rebuilds the old control block.

- **leyline v0.28.0 is the pinned backend** (`mache-d3ff53`). Nothing mache
  reads changed: one tree parsed by v0.27.0 and v0.28.0 gives the same schema,
  metadata, row counts and `node_hash` values, and the leyline-schema Go
  module (moved with it) has no code changes. The daemon did change: only
  the default instance binds `~/.mache/default.sock` (a daemon on any other
  arena no longer touches it), and `--reset-arena` now rebuilds a control
  block left by an older leyline when no other process holds it, which is
  what kept the managed daemon from starting after an upgrade.

- **The HTTP endpoint refuses a request body over 4 MiB** (`mache-a1c114`).
  mcp-go 1.5.0 bounds a Streamable HTTP POST at 4 MiB, where 1.4.0 read any
  size, and mache keeps that bound: `write_file` sends one node's content,
  far below it, and an unbounded read let any local client make the daemon
  buffer an arbitrary body. Dependencies: mcp-go 1.4.0 → 1.5.0, ojg 1.28.7 →
  1.28.9, yaml/v3 3.0.5 → 3.0.6.

- **leyline v0.27.0 is the pinned backend** (`mache-f859ba`). It bundles
  SQLite 3.54.1 (a CVE fix); nothing mache reads changed: projection-v12, IR
  `merkle-ast-v3`, wire major 2 and the daemon wire are the same, and one tree
  parsed by v0.26.0 and v0.27.0 gives the same schema, metadata, row counts
  and `node_hash` values, so smell baselines carry over. The leyline-schema Go
  module moves to v0.27.0 with it. SQLite writes its version into a db's
  header, so a db's `current_root` differs from v0.26.0's for identical rows.

- **`get_overview` and `get_architecture` answer about twice as fast on a
  source tree** (`mache-86c666`). The db leyline parses a tree into belongs to
  the serving session, so mache now keeps SQLite's read lock on it for the
  session instead of taking and releasing it around every statement, which
  was two thirds of the CPU those tools spent. On mache's own repo
  `get_overview` went from 2.6 s to 1.1 s and `get_architecture` from 12 s to
  6.4 s, with identical answers. A prebuilt `.db` passed to `mache serve` is
  read as before, since something else may write it.

- **`get_architecture` and `get_overview` count the source tree's files**
  (`mache-7fed6a`). On a leyline `.db` a source file is a directory of syntax
  nodes, so both tools counted the wrong things: on mache's own repo
  `get_architecture` reported 11,015 files (syntax leaves, cut off after a
  50,000-node walk) and no test files, and `get_overview` reported 0 files.
  Both now read the tree leyline recorded (`_tree`): `file_count` and
  `total_files` are its files, `total_dirs` its directories,
  `top_level_breakdown` counts files per top-level entry, and `test_files`
  lists files named as tests by their language's convention (`*_test.go`,
  `test_*.py`, `*.spec.ts`, ...) or under a `test`/`tests`/`__tests__`/`spec`
  directory. Reading it is one query, so `get_architecture` on mache's repo
  went from 12 s to 2.5 s. A `.db` without `_tree` is counted as before.

- **`get_overview` answers in a third of a second on a large repo**
  (`mache-a6c283`). Its `ref_tokens` was the length of the full references
  map, which named every one of a repo's references (158,442 on mache's own)
  just to count the distinct tokens. It is now counted in SQL, with the same
  value; `get_overview` on mache's repo went from 2.5 s to 0.34 s. The
  `mache serve` daemon gets it too: every session's graph now passes the
  count, and every other optional capability its backend has, through to
  the tools, which a test now enforces; before, the daemon still built the
  whole map (1.1 s against 0.24 s in process).

- **A write goes through any pinned daemon that says it serves the tree**
  (`mache-161c63`). mache used to refuse writing through a daemon it had not
  started itself, because nothing reported which tree a daemon served and a
  write must not guess. leyline's `status` now reports `source_root`
  (ley-line-open-246526), so mache asks every daemon, spawned or adopted, and
  writes through it exactly when that is the node's tree, symlinks resolved.
  One serving another tree, or none, is refused with both paths named.
  mache also decodes `read_source` and `propose` with leyline-schema's own
  wire types (ley-line-open-247489) instead of a hand-kept copy, and an answer
  missing a field its outcome needs is an error rather than a zero value.

- **Writes go through leyline's propose, never straight to disk**
  (`mache-3a0fb9`). A write to a node (the NFS mount or `write_file`) used
  to splice the bytes into the source file. mache now rebuilds the node's
  whole file from the parsed bytes the node was read from, with the edit in
  place, and proposes it to the leyline daemon it started on the tree, with
  those bytes as the base; the daemon writes the file. When someone changed
  the file since mache read it, the daemon merges the two changes, or, when
  they overlap, refuses the write: `write_file` answers
  `{"status": "write_refused", "reason": "stale", "conflicts": [...]}` with
  the overlapping lines, the mount puts them in
  `_diagnostics/last-write-status`, and the file keeps the other change.
  A merged write answers `ok_merged`: the file is then not what mache built,
  so further writes to it are refused until it is re-read. Writes go only
  through a daemon mache started on the tree, since no daemon op reports a
  daemon's source tree (ley-line-open-246526); through a daemon mache found
  already running, a write is refused and the file is untouched.

- **mache refuses a leyline daemon that is not the pinned release**
  (`mache-a2edb2`). A daemon mache did not start, whether found at
  `LEYLINE_SOCKET` or the well-known socket, used to draw a one-time warning
  and then serve. LLO changes the projection and the write wire between
  releases, so a daemon left over from an older mache answered in the wrong
  shapes while the wire handshake passed. Now every adoption asks the daemon
  its release, and anything but the pin is refused with the socket, the
  daemon's pid when known, and both versions, e.g. "the leyline daemon at
  ~/.mache/default.sock (pid 4242) is v0.20.5, mache needs v0.26.0 — stop it
  and mache will start the pinned one". A daemon that cannot say, either
  because it reports no binary version, does not answer `leyline_version`, or
  cannot be reached, is refused too. `mache serve`'s startup handshake applies
  the same rule. `MACHE_LEYLINE_BINARY` still selects another leyline on
  purpose, and its daemon is not refused. The daemon mache spawned itself is
  not asked again on each operation.

- **leyline is pinned to v0.26.0** (`mache-bc3c84`, `mache-40e8e7`,
  `mache-72668d`, `mache-161c63`, `mache-99324b`, `mache-997b7f`,
  `mache-107423`, `mache-108e26`), up from v0.20.5, with the schema client at
  `clients/go/leyline-schema` v0.26.0. A daemon an earlier mache left running
  on another release is refused (see above) until it is stopped; the next
  start runs v0.26.0. v0.26.0 changes identity: node hashes are keyed under a
  new IR lineage (merkle-ast-v3), so every hash value changes and parses from
  earlier releases are rebuilt rather than reused; `read_source` and
  `propose` report a parser-free `store_root`; a node's language and grammar
  kind belong to the occurrence, not the shared content. FCA inference
  (`--infer`) reads a fielded child's grammar kind from its occurrence; on
  one 192-file tree its records, and 17 MCP answers, are identical between
  v0.25.0 and v0.26.0. The smell baseline now records the IR lineage its
  hashes were taken under, and the gate refuses to compare across lineages
  instead of reporting every finding as new; it was re-keyed once for
  merkle-ast-v3 with the same findings in every file. Sheaf invalidation events now say whether a root is
  published, and mache reads that as published / none / unknown instead of
  taking a missing or all-zero root as a root; an invalidation is delivered
  whatever its root says. A sheaf hash mache sends must be 64 lowercase hex
  (it refuses anything else before sending), and a node leyline cannot name
  now fails `find_callers` with an error rather than a bare number. v0.23.0 added the daemon's
  `source_root` and the `read_source`/`propose` wire types (see above).
  v0.24.0 writes projection-v10: `_ast`, `node_defs` and `node_refs` carry
  `node_content`'s `content_id` instead of the 32-byte `node_hash`, which
  stays in `node_content` as the identity. mache reads the hash through one
  lookup (`lloschema.NodeHashExpr`) everywhere it read the column, including
  the checks that decide whether smell findings are keyed by content or by
  path, which would otherwise have silently fallen back to path keying on a
  v10 `.db`. Earlier projections read as before. Before v10, new parses were
  projection-v9. Against v0.21.x's
  projection-v7 that drops `capnp_blobs` and `_ast_blob`, which mache never
  read, and interns the merkle edges: `node_content` gains `content_id`, the
  edges move to `node_edge`, and `node_child` becomes a view over it with the
  old columns. Plain `node_child` reads run unchanged; FCA inference
  (`--infer`), the one reader that LEFT JOINs it, joins `node_edge` instead,
  since SQLite materializes the whole view there. On one 188-file tree parsed
  by both releases the edges and contents are byte-identical, and FCA records
  and `list_directory`, `find_definition`, `find_callers`, `find_callees`,
  `get_impact`, `search`, `read_file` and `get_overview` answer identically.
  The managed arena and the parse cache are already keyed on the pin, so a
  v0.21.x arena is cold-started rather than refused; a `.db` passed to
  `build.Parse` that v0.21.x wrote is refused by leyline ("delete the .db
  ... and reparse cold"). The propose client decodes v0.22.0's new
  `aliases_existing` refusal and the second path a refusal names (`other`).
  projection-v7, from v0.21.0,
  is the base of all this: every projection-v6 table is unchanged, and two are added,
  `_tree` (every entry, explicit directories included) and
  `_parse_diagnostics`. mache's v6 readers read v7 as they are; fixturedb's
  mirror was re-derived from the released binary and now models both new
  tables, and its conformance test refuses any table leyline creates that the
  mirror neither models nor lists as deliberately unmodelled (the check had
  only compared tables the mirror already knew, so v7's additions passed
  unseen). The control block stays VERSION 3 with the publish lock, and IR
  lineage is unchanged, so node hashes and the smell baseline still apply.
  The refusals that name the nid shape (`ErrNidProjection`, formerly
  `ErrProjectionV6`) now say "projection-v6 or later", since they apply to v7.

- **The leyline daemon mache starts runs headless** (`mache-3a4713`). It was
  given `--mount ~/.mache/mount`, which nothing in mache read: on macOS a
  loopback NFS mount per daemon start, the mount type behind the Apple
  NFS-client panics, and which leyline v0.21.0 refuses below Tahoe 26.7 /
  Sequoia 15.8, where it would fail the daemon's start.

- **Upgrading no longer leaves the daemon unable to start** (`mache-bc3c84`).
  mache reuses one arena, `~/.mache/default.arena`, and cold-starts it only
  when its recorded configuration changes; the leyline release was not part
  of that record. leyline v0.21.0 exits on the projection-v6 arena v0.20.5
  left ("this arena was written by projection-v6; this binary writes
  projection-v7"), so the first daemon start after upgrading would have
  failed and every daemon-backed tool gone dark. The record now carries the
  leyline pin, and an arena another pin built is cold-started; checked by
  upgrading a real v0.20.5 arena with the v0.21.0 binary.

### Fixed

- **A client that answers roots but holds no GET stream gets its workspace
  over HTTP** (`mache-ab00c9`). mcp-go 1.5.0 queued the server's roots/list
  for the standalone GET stream only, so such a client never saw it and every
  root-dependent call failed after 5 s with "workspace root unavailable".
  mcp-go 1.6.0 sends it on the tool call's own POST stream; the transport
  matrix now serves this client like every other.

- **A client that declared no roots is no longer asked for them**
  (`mache-0e9e92`). `mache serve` sent roots/list to every client on its
  first root-dependent call, and one that ignores server requests waited out
  the whole 5 s timeout before `--path` answered it. MCP lets a server ask
  only a client that offered roots; the install gate now fails if that first
  call takes 3 s.

- **A custom smell rule written against ley-line-open's old column names is
  told what to read instead** (`mache-773df8`). Since v0.22.0 (projection-v6),
  a rule that names `_ast`, `nodes`, `node_defs` or `node_refs` in `Requires`
  and reads their old columns failed with only SQLite's `no such column`. The
  error now adds which view to read (`v_ast`, `v_nodes`, `v_defs`, `v_refs`)
  and the change behind it (`mache-be17ce`). Such a rule still runs on a
  projection-v4 db.

- **A directory listing on the direct data path says what the engine path
  says** (`mache-1bf0d8`). `list_directory` (and an NFS directory read) on a
  data source served from its records left out every file's size, and listed
  a file whose name is a template as a directory. Each listed file is now
  rendered once for its size, which is then cached. The engine/direct matrix
  gains a Listing column that compares `ListChildStats` on both paths; every
  case agrees.

- **`find-smells --format sarif` honors `--baseline`, and the action passes it**
  (`mache-5307d5`). SARIF used to carry every finding, so code-scanning showed a
  consumer's whole grandfathered baseline as open alerts on each push to main
  (389 on rosary, whose ratchet reported 0 new). With `--baseline`, SARIF now
  carries only the findings above it, the set the gate fails on. The gate
  itself still sees every finding. Consumers' existing alerts close as fixed on
  the first main push after they bump the action pin. `find-smells` also no
  longer hangs when run without a cobra context, as tests calling `RunE`
  directly do: the nil context panicked in `db.Conn` and the deferred
  `db.Close` deadlocked.

- **The direct data path renders templated file names, and refuses the two
  schema features it cannot honour** (`mache-b33274`). A file named
  `{{.kind}}.txt` is rendered per record, where the direct path used to write
  the template text as the name and no lookup reached it. A selector inside a
  record (`$.tools[*]`, a filter) and a templated root name are refused when
  the db is opened, naming the node and pointing to `mache --out`; they used
  to be accepted and served as a partial tree. The engine/direct matrix now
  has no unexplained disagreement: ten cases agree and two are refusals.

- **A missing field renders empty, never as `<no value>`** (`mache-b33274`).
  Go's template engine prints a missing map key as the text `<no value>`, so
  a file could hold that text and a directory could be named it, a value no
  record had. Every printing template action now prints a missing value as
  empty; `default`, `if`, `range` and `with` behave as before.

- **A record whose name renders empty is kept as `_unnamed`, with no symbol**
  (`mache-b33274`). On the engine path it used to be a directory named
  `<no value>`, which also defined `<no value>` as a symbol shared by every
  such record; on the direct path the record was dropped. It now keeps its
  files and references on both paths, defines nothing, and a second one is
  `_unnamed.2`. The bash, css, dockerfile, markdown and sql presets name
  some constructs from a field no walker sets, so those nodes move from
  `<no value>` to `_unnamed`.

- **A data source served straight from its records agrees with `mache --out`
  on three more things** (`mache-b33274`, `mache-299113`). Measured by a
  committed matrix of twelve planted cases
  (`internal/ingest/testdata/engine_direct_matrix.md`):

  - two records that render the same directory are both served, the second
    as `Name.2`, where the direct path served only one of them;
  - a name containing `/` or `%` is escaped the same way on both paths, where
    the direct path made the node unreachable;
  - a file whose content renders empty is kept, as an empty file, on every
    path. The engine and source projections used to drop it, so a field that
    is present but empty looked the same as no field, and the file could not
    be written to.

- **`get_impact` no longer returns only the root for a node with two names**
  (`mache-61faa0`). A node can define more than one token: a module its full
  name and its short one, a method `Type.Method` and `Method`. The caller
  lookup took one of them, by storage order, so a module whose short name
  came first showed no callers in `get_impact` while `find_callers` listed
  twenty. Callers are now the union over every token a node defines, derived
  in one place for `get_impact`, `get_dataflow`, `list_directory` and the
  mount's `callers/`, so those four cannot disagree. Known limit: the short
  name is unioned even when other definitions share it, so a Rust
  `T::new` is credited with every bare `new(...)` call in the tree
  (`mache-3d2618`).

- **`get_overview` is fast again in `--mount` mode** (`mache-553d34`). Making
  its totals exact (`mache-ddb631`) sent every graph that cannot count itself
  down a 100,000-node walk with a lookup per node, and a `--mount` composite
  is one: 14 s per call on mache's own tree, for the tool agents call first.
  A composite's totals are now the sum of its mounts' own (0.2 s, and equal to
  serving each tree alone), and the fallback walk is bounded by 2,000
  directory listings, reading child kinds from each listing. A walk that stops
  there still sets `totals_truncated`.

- **`mache --out` on JSON data is linear again** (`mache-35e730`). Every
  record re-listed all the children its shared parent directory had so far,
  twice, from the index being written, and discarded the answer: the SQLite
  writer derives children from each row's parent and never reads them from a
  node. Time quadrupled with each doubling of the records: 16,000 took 295 s
  on the reporter's machine and the 164,464-record Lean graph an estimated 28
  hours, against 4 minutes for the same JSON in `mache serve`. 16,000 records
  now take about 2 s where they took 29 s on the same machine, and the
  database written is identical row for row.

- **`get_overview` totals count the whole graph** (`mache-ddb631`, #820). For
  a data projection, `total_dirs` and `total_files` counted only the top two
  levels: 316 directories and 0 files for a graph of 164k and 658k. They are
  now a single count where the graph can give one, else a full walk; a walk
  that stops at its 100,000-node cap sets `totals_truncated`. Source-tree
  projections, which count source files, are unchanged.

- **`mache serve --http <source>` serves the positional source to clients
  that declare no MCP roots** (`mache-c0bbfd`, #818). Since v0.21.1 only
  `--stdio` honoured it; an HTTP daemon accepted the argument and then failed
  every rootless tool call with `workspace root unavailable`. Startup now logs
  what a rootless session will be served, and `--path`'s help no longer
  claims a working-directory default it never had.

- **A relative `serve --schema` resolves against the working directory**
  (`mache-c0c865`, #820). With a positional data file it used to be joined
  onto the file itself (`data.json/schema.json`). A relative path not found in
  the working directory still resolves against the project directory, or the
  data file's parent; with `--mount` it resolves inside each mount.

- **`mache --out` exports JSON data instead of mounting it** (`mache-eb0278`,
  #820). Every source now exports through one path, and `--out` needs no
  mountpoint. A positional argument with `--out` but no `--data` is refused
  with the `--data` command to run (`mache-09e85f`), rather than silently
  exporting the default data path; with `--data` it is ignored with a warning.

- **Formatting runs the pinned gofumpt, not the one on PATH** (`mache-198250`).
  `task fmt:check` installed gofumpt v0.9.2 into GOPATH/bin, then ran
  whichever `gofumpt` came first on PATH. After a Homebrew upgrade to 0.12.0
  it failed on dozens of untouched files, and the local gate no longer matched
  CI. `task fmt`, `task fmt:check` and the pre-commit hook (now
  `task gofumpt -- -w -extra`) all run `go run mvdan.cc/gofumpt@$GOFUMPT_VERSION`
  from a single Taskfile var. `TestGofumptRunsThePinnedVersion` fails on any
  bare `gofumpt` in the Taskfile or the pre-commit config.

- **The managed leyline daemon runs in its own state directory** (`mache-173446`).
  It used to inherit the working directory of whatever started mache. leyline
  before v0.31.0 can write an arena grow file at a path relative to that
  directory (ley-line-open-f68a3a), which put a 2 MiB arena at
  `internal/mcpserve/.grow` under `go test`, and could put one in a user's
  repository. The daemon now always starts in `$MACHE_HOME`.

- **Smell scans no longer stall the other tools on a served graph**
  (`mache-574dd5`). A `find_smells` scan holds one connection for its whole
  run, about a minute on a large repository, and it drew that connection from
  the pool every navigation tool uses (four on a served db). A few agents
  scanning at once held all of it, and `find_definition`, `list_directory`,
  `read_file` and the rest waited behind them. Scans now reserve from a pool
  of their own on the same file (two connections, opened on first use, closed
  with the graph); a scan beyond that waits for another scan or its context,
  and navigation never waits on a scan.

- **`find_smells` runs every rule on the connection its views were installed on**
  (`mache-ee4375`). The canonical views and the materialized `v_test_nodes` /
  `v_doc_refs` tables are TEMP, so they exist only on the connection that
  created them. The server's graph pool holds four, and a preflight or a rule
  could land on another one: `no such table`, or a rule silently skipped as
  unsupported (seen intermittently in the LLO v0.30.0 parity check, #813). The
  MCP tool, the digest and the CLI now each open one scan, a reserved
  connection with the vocabulary installed once, and every runner takes that
  scan. The CLI no longer caps its pool at one connection to get the same
  effect.

- **Tests no longer leak leyline daemons, and stop them in under a second**
  (`mache-252d27`). Every test helper that gives a daemon a private home
  (`mcpharness.IsolatedHome`, the leyline package's `e2eHome`,
  `lltest.UseWritableTree`, `lltest.StartPinnedDaemon`) now stops the daemon
  it started before removing that home, and fails the test if any process
  still names the home afterwards (`internal/procscan`). `IsolatedHome`
  registered no stop at all, so the daemon a serve-mode test's background
  embedding trigger spawned led its own process group and outlived the test
  binary: one orphan per package per run, found as `/tmp/mh*` daemons with
  ppid 1 up to a day old. The leyline tests did stop theirs, but `t.Cleanup`
  is last-in-first-out and the stop was registered before the home's
  `os.RemoveAll`, so SIGTERM reached a daemon whose live db was already
  unlinked; the v0.29.0 daemon then spends 30s in a pool checkout before its
  final snapshot fails (measured 30.02s, against 0.04–0.48s with the
  directory intact), mache's 3s budget expires, and the stop ends in SIGKILL.
  Stopped first, the daemon exits in under half a second. The `tests/`
  install gate stops its `mache serve` with SIGTERM instead of SIGKILL, so the
  server runs its own daemon shutdown as it does under a supervisor.

- **Community IDs and git history are the same on every run and every
  machine** (`mache-82ded3`). `ConnectedComponents` sorted components by size
  alone with an unstable sort, and `get_communities`' full response re-sorted
  the detected communities the same way, so equal-sized communities (and the
  IDs a caller keys on) could swap between two calls on the same graph. Both
  now use one total order: larger first, ties on the smallest member; the
  handler no longer re-sorts. `buildProjection` inserts edges in sorted token
  order, and the two remaining map-order float sums are documented as safe
  only while weights are exact integers. `Modularity`'s doc now gives its real
  range, `[-1/2, 1)`, not `0 to 1`. Git ingestion (`mache mount repo/.git`)
  ran `git log --all`, so the records depended on which local branches,
  remote-tracking refs and stashes a machine happened to hold; it now walks
  `--first-parent HEAD` (or the revisions a caller passes) under
  `gitutil.IsolatedGitCommand`, which also switches off global and system
  config (`GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`) and replace
  refs (`GIT_NO_REPLACE_OBJECTS=1`), each of which changed what `git log`
  printed for the same commits. `HermeticGitCommand`'s clone and rev-parse
  callers keep the user's config, which is how a private remote is reachable.
  Commits reachable only through a merged branch are no longer ingested;
  name the branch or a range to get them.

- **Sheaf region hashes follow ley-line's region-hash contract, so
  `get_sheaf_status.defect` means something** (`mache-a0d487`). The daemon
  counts a restriction edge as a defect when `regionHash(a) XOR regionHash(b)`
  is not the edge's `boundary_hash`, and stops a cascade at a boundary only
  when it still is. mache hashed a region as SHA-256 over its member ids and
  set `boundary_hash` to SHA-256 over the shared tokens, which can never
  satisfy that, so every pushed edge was a defect from the first push and no
  boundary ever held. A region's hash is now the published fold
  (`leyline-schema` `vectors/sheaf-region-v1.json`, LLO
  `rs/ll-open/sheaf/src/region.rs`): BLAKE3 `derive_key` over the members'
  `node_hash` multiset under the parse's parserId, with `boundary_hash` the
  XOR of the two region hashes. The hashes come from the graph
  (`graph.ContentHasher`: `_meta.derived_from`'s parserId, `_ast` and
  `node_refs` node hashes, the latter for injected-language sites that have
  no `_ast` row). A topology whose member has no `node_hash` (a directory under
  `granularity=dir`, mache's own projection, an in-memory graph) is refused
  with the member named rather than pushed as a defect by construction, and
  the daemon is not dialed for a graph that records no parserId. Against the
  pinned v0.29.0 daemon a real parse now pushes with defect 0, re-announcing
  an unchanged region holds it at 0, and announcing a region whose member
  changed makes the daemon count the boundary. Known limit: that holds for
  one topology per daemon. A second `get_communities` granularity leaves the
  first one's restriction edges in the daemon, and those count as defects
  (`mache-3d14de`).

- **`mache build --schema` reuses a projection only under the same parser**
  (`mache-3465b9`). The reuse fingerprint named the pinned leyline version,
  which stays the same when the binary that runs does not
  (`MACHE_LEYLINE_BINARY`) or when its extraction rules change
  (`LLO_EXTRACTION_EPOCH`), so a projection derived by another parser was
  merged into. It now names the parse's `parserId` (`_meta.derived_from`),
  and a parse that records none (leyline before v0.26.0) is refused.

- **Every schema and smell rule in `examples/` is now exercised, and the
  broken ones are fixed** (`mache-eb26eb`). `examples_test.go` used to
  unmarshal the schemas and ingest four of them. It now projects every
  `*-schema.json` over a bundled sample through the path its documented
  command takes and walks the whole tree, failing on a `<no value>` name or
  leaf, an empty leaf, or a missing expected path; holds the preset copies
  (`go`, `python`, `cli`, `rust`, `terraform`, `mcp`, `mcp-registry`) equal
  to `schema/presets/`; and runs each `smell-rules/` rule through
  `find-smells --rules-dir` on a leyline build, asserting its one finding
  by file and line. Fixed: `llm-conversations` read `.item.*` from a sample
  that is not Venturi-wrapped (one `<no value>` directory); `bdr` declared
  `"table": "issues"`, which mache reads as a Venturi `record` column a
  beads db does not have, and now projects the bead JSONL contract
  (`rsry bead export --jsonl | jq -s .`) with nullable fields defaulted;
  `markdown` rendered `{{.record}}`, which no walker sets, and now projects
  sections and code blocks from `@scope`; `uncanonicalized_path_identity`
  named `r.container_node_id`, which `v_refs` does not expose, and failed
  with `no such column` on every build: it now joins on `referrer_node_id`;
  `rust` and `terraform` had drifted from their presets; `trivy-ghsa`'s
  usage named a `--format boltdb` the CLI does not have. Still open:
  `bdr-hierarchy` (`mache-fabfec`), the presets' `{{.index}}` names
  (`mache-fa8b02`), and `serve` dropping `include`s and misresolving a
  relative `--schema` for a JSON source (`mache-fe04ff`).

- **Stored file bytes are verified before mache serves them** (`mache-c1eb7a`,
  mirroring LLO's `ley-line-open-12d305`). leyline keeps every file's bytes in
  `source_blobs` under their BLAKE3 hash, and three mache readers served those
  bytes as stored: the base a write is built on, `read_file` of an unparsed
  file, and the parsed source the AST walker, the build cache and smell
  snippets read. Bytes changed under their hash would have been served as the
  file. Every read now goes through one verifier in `internal/lloschema` that
  rehashes the bytes and refuses a mismatch, naming the hash; bytes held as
  chunks are refused too, never served as an empty file. A tampered write base
  refuses the write instead of reading as "no base". A lint test fails if a
  new raw read of `blob_bytes` appears anywhere else.

- **A write no longer drops its own file's nodes on the watcher path**
  (`mache-7eb099`). The file watcher treated any rename or remove event on a
  source file as a delete. leyline's daemon applies a write by replacing the
  file, which raises those events on a path that still holds a file, so since
  writes went through propose (`mache-3a0fb9`) every `write_file` on the
  watcher path (`MACHE_NO_LEYLINE=1`) dropped the file's nodes and answered
  `ok_graph_stale`. Editors that save atomically hit the same thing. A path
  that still holds a file is now re-indexed as a change; only a path that is
  gone deletes its nodes.

- **Source text comes from the parse, never from the file on disk**
  (`mache-46c59d`). leyline leaves `_source.content` NULL and keeps the parsed
  bytes in `source_blobs` under `content_hash`. Three readers got this wrong:

  - The projection's walker read the file at `_source.path`, so a file edited
    after the parse was sliced with offsets from before the edit. That is what
    `mache serve`'s watcher re-projected on every edit, since the served parse
    is frozen until a reparse (`mache-018eee`); it now re-projects the parse
    consistently.
  - `mache push` (buildcache) read the same file into its chunks, beside
    offsets from the parse. A source the projection holds no bytes for is now
    an error, not silently left out of the cache entry.
  - `find_smells` snippets read only `_source.content`, so they were empty on
    every leyline-built db.
    All three now read the bytes the parse saw (`lloschema.SourceBytesExpr`).
    fixturedb writes `_source` the way leyline does (`source_blobs`, now in both
    schema mirrors, derived from the real binaries), which is why the tests had
    passed: the fixtures stored the bytes inline.

- **Stopping mache's leyline daemon no longer races the goroutine that reaps
  it** (`mache-144496`). Each daemon mache starts has one goroutine waiting on
  it; `StopManaged` also called `Wait` on the process itself and, when the
  daemon had already exited, `Release`, both racing that goroutine (a data
  race caught on CI under `-race`). It now signals the daemon and waits for
  that goroutine to report the reap, and returns only once the daemon is
  gone, not merely signalled.

- **A write through the mount fails when the validator cannot answer**
  (`mache-3a213e`). With the leyline daemon unreachable or too old, a save
  through a writable mount was kept as a draft and reported success, while
  the source file, and so every build, still had the old code; only the
  virtual `_diagnostics` file said otherwise. The write now returns an error
  to the writer and leaves no draft, so the mount keeps serving the source as
  it is on disk. A syntax error still drafts, as before.

### Documentation

- **Schema syntax reference** (`mache-4c6120`). `docs/reference/schema.md`
  documents every field `api/schema.go` accepts — `version`, `table`,
  `diagrams`, `file_sets`, `nodes`; `name`, `selector`, `refs`,
  `skip_self_match`, `language`, `include`, `children`, `files`; `name`,
  `content_template`, `content_source`, `attributes` — with the source kinds
  it applies to, then selectors and the template context per source kind
  (JSON engine, direct SQLite, leyline-parsed source), naming and dedup
  (`.from_<file>`, `.N`), file sets and include, and why data projections
  are read-only. `docs/reference/schema_test.go` fails when `api/schema.go`
  gains a field the page does not describe, and projects every schema
  snippet over the samples on the page, requiring the listed tree. Writing
  it surfaced five defects, each named where it applies: `attributes.mode`
  never applied (`mache-5689b3`), `version` never checked (`mache-56b800`),
  `table` ignored by the engine's `.db` path (`mache-56d7dc`), the direct
  path ignoring `selector`/`refs`/templated leaf names/`_parent`
  (`mache-56ff85`), and `{{.doc}}` rendering `<no value>` on an undocumented
  construct (`mache-5a1f21`). The projection helpers `examples_test.go`
  used move to `internal/projtest`, shared by both tests.
- **README and GETTING-STARTED match the build again** (`mache-f091d3`).
  Each claim was checked against the binary, `--help` and live tool output.
  The tool list is the 19 tools mache registers, with `semantic_search` marked
  unavailable on the pinned leyline; a directory source is frozen per session,
  not live; `_lsp` comes from `leyline lsp --merge-db`, not `leyline parse`;
  layouts and `find_callers` output show real shapes; `--control` takes a
  control block and does not reload the schema; FUSE runs through
  `leyline daemon --backend fuse`; `--infer` is opt-in and tries presets
  first; `serve --schema` on a directory is documented as ignored
  (`mache-eade2e`). README gains a commands and environment-variable
  reference (`MACHE_HOME`, `MACHE_NO_LEYLINE`, `MACHE_LEYLINE_BINARY`, ...).

## [v0.22.0] — 2026-10-15

### Changed

- **leyline is pinned to v0.20.5** (`mache-3451a1`, `mache-4eadcc`), up from
  v0.19.1. New parses are projection-v6, which mache now reads everywhere (see Added).
  `.db` files built by the previous pin stay readable, and node hashes are
  unchanged (IR `merkle-ast-v2`, extraction epoch 5), so a smell baseline
  taken on v0.19.1 still applies; mache's own gate passes on the new pin
  with no change to it.
  - **Control block VERSION 3.** leyline v0.20.1+ publishes the arena
    pointer under a seqlock: odd while a writer is changing it, even when it
    is whole. mache's control block speaks v3 only, reading with the seqlock
    and marking its own publishes, so a reader can no longer see half of one
    root and half of the next. A `.ctrl` written by an older leyline is
    refused with a message saying so; stop that daemon and let mache start
    the pinned one, which it caches separately per pin.
  - **A publisher killed mid-publish no longer wedges the control block**
    (`mache-4eadcc`, with ley-line-open-0a8c14). It left the seqlock odd, so
    readers waited forever. A publish now holds an exclusive lock on the
    `.ctrl` file while the sequence is odd. A reader that finds it odd and
    the lock free stops waiting: it answers with its own last consistent
    read, or, having none, "nothing published" (the zero root, which no
    consumer loads data under). It never answers with the torn payload, and
    the next publish repairs it. mache and the pinned leyline speak this together; a
    leyline from before the lock reads as a dead publisher mid-publish.
  - **The daemon's NFS server listens on loopback only** (v0.20.2); v0.19.1
    listened on all interfaces. It also shuts down gracefully on SIGTERM,
    unmounts on exit, and makes NFS writes durable at the client's
    fsync/close.

### Added

- **mache reads ley-line-open's projection-v6 databases** (`mache-90cb9f`).
  leyline v0.20.x writes nodes as integer ids with paths derived on demand,
  and mache's direct reader used to fail on every such `.db`. Listing
  directories, reading nodes and their content, source locations and
  callers now work on them, with the same answers as on a projection-v4
  `.db` of the same code; a file's entry in a listing also carries its size,
  which v6 records. A lookup costs the same however
  large the database is, checked against a 487k-node parse. Projecting
  source from such a `.db` (the AST walker behind `mache build`, `mount` and
  `serve`, and `--infer`'s schema inference) reads it too, with the same
  nodes, matches and calls as from projection-v4. So do definitions,
  references and callees (`find_definition`, `find_callers`, `find_callees`,
  `resolve_ref`, `search role=definition`, and the `kind` filter). Before,
  these silently came back empty on such a `.db`. `find_smells` reads it too:
  every built-in rule gives the same findings, content hashes included, as
  from projection-v4 of the same tree (`mache-2dc105`). Eight rules used to
  read meaning into node ids as paths; they now ask the vocabulary instead,
  which also makes `cyclomatic_complexity` and `duplicate_code` faster on
  projection-v4 (8 s to 1 s and 15 s to 5 s on mache's own `internal/`). An
  external rule that still reads ids as paths can say so (`PathShapedIDs`)
  and is refused on a projection-v6 `.db` rather than answering wrongly.
  `search role=reference`, `get_impact`, `get_dataflow`, the `callers/`
  entry in `list_directory` (which also looked callers up by a construct's
  kind rather than its symbol on every leyline projection), `mache build`'s
  language-coverage check, and serving a `.db` all read projection-v6 too.
  So do `callers/` and `_schema.json` over MCP (`mache-abaf17`, see Fixed).
  The LSP tools read
  projection-v6 too (`mache-b1f7b8`): `get_type_info`, `get_diagnostics` and
  `find_definition`'s `_lsp_defs` fallback, whether the tables are in the
  served `.db` or in the daemon's arena after a live enrich. On the pinned
  leyline, both tools had become errors instead of answers.
  `mache cache push` refuses a projection-v6 `.db` with an error naming
  `mache-e64f36`, instead of failing on a missing column. Its chunks carry
  projection-v4 `_ast`, and the cache is moving to LLO's own arena rather
  than learning v6.

### Fixed

- **`mache install` no longer takes down your running daemon when HOME is
  isolated** (`mache-658325`). Install restarts a running supervised daemon by
  unloading and reloading its launchd job, but it found the job by uid and the
  plist to reload it from by `$HOME`. Run with a scratch HOME (tests, CI, a
  clean-HOME install check), it unloaded the real daemon, failed to reload it
  ("could not reload the daemon job: exit status 5"), and left every MCP client
  refused. It now leaves the daemon untouched, with a warning, when the plist it
  would reload from is missing.

- **Markdown code spans and SQL in strings are found again on a
  projection-v6 `.db`** (`mache-0a5e4c`). leyline indexes references inside
  an injected language (a code span in markdown, SQL inside a Go string) but
  stores no node for them (`ley-line-open-260fcf`). projection-v4 named such
  an occurrence by a path of its own, and every lookup returned it; on v6 it
  has only a number, and mache dropped it, so `search`, callers, communities
  and diagrams lost them (10,281 of 153,695 references on mache's own parse),
  and `drift_doc_*` findings lost their `node_id`. Such an occurrence is now
  named as leyline's own daemon names it, `<file>#inj@<ordinal>`
  (`docs/adr/0004.md#inj@57`), and an id in that form resolves back. It is a
  reference, not a node: `read_file` cannot open it, as on v4.

- **`callers/` and `_schema.json` answer over MCP on a projection-v6 `.db`**
  (`mache-abaf17`). Serving a `.db` used to write them into it as rows first,
  and mache does not write into a v6 arena, so on one `list_directory`
  offered a construct's `callers/` that then listed as empty, and
  `_schema.json` was not found. MCP now answers both at runtime through the
  resolver the NFS mount already used, from either projection, and serving no
  longer writes callers, callees or the schema into the `.db` it is given
  (schema-declared content sources still are). Two consequences:

  - A `callers/` entry is named for the caller's node id
    (`a.go_function_declaration_1_block_call_expression`), as on the mount,
    and `read_file` on it reads that node.
  - `get_overview`'s `total_files` and `get_architecture`'s `file_count` and
    per-directory counts no longer count those virtual rows as code.

  The mount's `callers/` looked callers up by a construct's last path
  segment, which on a leyline projection is its kind (`function_declaration_0`),
  never its symbol, so it never appeared there; it now asks `node_defs`, as
  MCP does (`mache-cb4369`).

- **Saving through the NFS mount no longer zero-fills a file sent in pieces**
  (`mache-bc65f8`). The NFS library serves every write request as its own
  open, write and close, and mache emptied a `source` file on every open. So
  when a client sent one save as several requests, each request started from
  an empty buffer. The second one wrote zero bytes in place of everything
  before its offset, and that was saved over the function: the first part of
  the edit was lost. It was usually hidden because macOS sends small files in
  one request; large files or memory pressure split the save.

  mache now keeps the client's bytes for a file across those requests: a later
  piece continues from them, a truncate is remembered for the write that
  follows it, and a write that starts at the top still replaces the whole
  file. If something else changes the file in between, the next write works
  on the new content.

- **Stopping mache no longer orphans its leyline daemon** (`mache-25f49e`).
  An MCP client or editor that shut mache down could leave the managed daemon
  and its `mache serve --control` child running with no owner; 81 accumulated
  on one host. Three separate causes, each now fixed and tested:

  - **Shutdown during a cold start was ignored.** Starting the daemon held a
    lock through the whole wait for it to become ready (about 12 s on a
    150-file corpus with the v0.19.1 pin), and stopping it needed the same
    lock. So mache didn't respond to SIGTERM and was killed outright. The
    wait no longer holds the lock, so a stop reaches a daemon that is still
    starting.
  - **A daemon could be started after shutdown.** A background trigger starts
    the daemon once the graph has loaded. If the session closed first, there
    was nothing to stop, and the trigger then started a daemon the exiting
    process could never stop. Shutdown now refuses any later spawn.
  - **Closing stderr killed mache mid-shutdown.** MCP clients close mache's
    stdio pipes when stopping it, and Go kills a process that writes to a
    closed stderr. mache's first shutdown log line ended it before it could
    stop the daemon. `serve` and `mount` now survive a closed pipe.

  The release-parity gate now fails a run that leaves any process behind,
  names it, and shows the end of the server's log, which is how the second
  and third causes were found after the first was fixed.

### Added

- **A release gate that checks behavior, not just consistency**
  (`mache-5ea00b`). `task check` proves the tree agrees with itself; it cannot
  say what changed for someone upgrading. `tools/release-parity` serves a
  pinned corpus with the last release and with the candidate, sends both every
  call in a committed plan, and reports every difference in what they answer.

  - The plan must call every registered tool, or the run refuses to start.
  - Noise is measured, not guessed: each binary runs the plan three times, and
    only what varies between runs of the same binary is masked.
  - Each binary gets its own HOME, so neither reads the other's caches.

  Every difference must then be explained by an entry here, or it is a
  regression. Its first run found the `get_architecture` nondeterminism below,
  a swallowed daemon-startup error (`mache-aab4f0`), `serve --schema` being
  ignored for directories (`mache-860851`), a ley-line daemon panic on long
  socket paths (`ley-line-open-d923b7`), and 25 shipped beads with no entry
  in this file; the user-facing ones are now recorded below.

- **Orphaned leyline daemons are attributable** (`mache-967cff`). A successful
  daemon spawn writes `<socket>.owner.json` (pin, daemon pid, spawner pid,
  start time). `mache doctor` warns about an orphaned daemon (alive, but its
  spawner is gone) with its pid, age and pin, and reports a stale record (daemon
  gone, file left) as harmless. The record is provenance only: the daemon's own
  answer stays the authority on its version.

- **mache warns when a `.db` declares a projection it does not know**
  (`mache-cc631a`). Nothing read `_meta.projection_schema_version`, so a copied,
  cached, or differently-built db was accepted unchecked. The binary pin alone
  is not enough: a ley-line branch can report the same version string as a
  release while emitting a different schema. Opening a db now checks the shape
  the file itself declares, in one indexed lookup. It warns rather than
  refuses, because every bump so far has been readable.

- **`MACHE_LEYLINE_BINARY` reaches the gated tests** (`mache-cc1a70`). The
  override already moved `mache build` onto a candidate ley-line, but the
  pinned test gates kept testing the pin, or skipped. They now follow the
  override too, so mache can be validated against an unreleased ley-line before
  it is pinned. Naming an override that cannot be used fails instead of
  skipping.

- **A merge is gated on saying what it did** (`mache-55faa4`). 19 of the PRs
  merged between v0.21.1 and `9bbd8e6` touched `CHANGELOG.md` not at all, and
  what went missing was not trivia — the whole `mache doctor` command,
  `mache install`, the launchd reload fix, two leyline pin bumps. Nothing
  noticed, because nothing looked; `mache-4fdbfd` backfilled it weeks later by
  reconstructing intent from commit bodies.

  `scripts/changelog-entry-check.sh` now requires every bead id a commit names
  to appear under `## [Unreleased]`. When a change genuinely has no user-facing
  surface — test or CI hygiene, a package move — the author says so **in the
  commit message**:

  ```
  Changelog: none
  ```

  The trailer is the whole design. The obvious rule, "every `feat:`/`fix:`
  needs an entry", is wrong: three of those 19 should have had none, and one
  (`mache-3e78d2`, `fix(projcfg)`) has production-code scope with a test-only
  effect, so the scope cannot tell you. The author knows at the moment they
  commit and nobody does afterwards, so the trailer moves the judgement there
  and makes the omission deliberate and reviewable rather than silent.

  It runs in CI's `changes` job rather than `test` or `lint`, because it needs
  the commits a change adds and those jobs check out at `actions/checkout`'s
  default depth of 1 — where it could only skip or pass vacuously
  (`mache-ddf14b`). An unresolvable base is exit 2, distinct from the exit 1 a
  real violation uses, and says `fetch-depth: 0` in the remedy.

- **`task bench:cold` — the cold-path budget, measured** (`mache-2de6c0`). The
  question is someone who just downloaded mache pointing it at their code on a
  4-core/16 GB laptop; until that is measured on a pinned corpus with the
  numbers committed, "fast enough" is an opinion. The new target stages this
  repo at HEAD with `git archive` (tracked files only, identified by SHA),
  measures `leyline parse` and the schema-projected `mache build` separately —
  wall, peak RSS via the child's rusage, and artifact bytes including SQLite
  sidecars — and checks them against `testdata/snapshots/cold-budget.toml`.
  The three byte limits are hard; wall time is advisory and can never fail a
  run, because three runs on one machine in one hour spread 33-70 s while peak
  RSS moved under 5%. **The gate is RED by construction** and says so: peak RSS
  is 1.9x the budget and the leyline db 3.7x, both in the parse half that
  `mache-3688da` addresses. The projection db is inside budget at 78 MB.
  `internal/benchrun` is the shared measurement core the scale gate
  (`mache-543943`) will reuse.

- **Golden projection-parity gate** (`mache-c0537f`). `TestGoldenProjection`
  projects the hand-written `testdata/snapshots/small-go-golden` corpus through
  the go preset and diffs every writer table (`nodes`, `node_refs`, `node_defs`,
  `file_index`, `_index_coverage`) against
  `testdata/golden/projection/small-go-golden.tsv`, row by row. Byte-identity
  claims (`mache-95a33d`, the v4→v5 parity in `mache-3688da`) were checked by
  hand before; now they are a failing test with a `- `/`+ ` row summary, and
  `-update` prints exactly which rows a change added or removed.
  `TestProjectionInvariants` pins the semantic claims underneath (methods root,
  method→callee cross-ref, non-Go routing, lexical dedup order). The first run
  surfaced two projection defects the golden now pins: phantom
  `<paramtype>.<method>` nodes (`mache-91d903`) and orphan slashed-import nodes
  (`mache-94f571`).

- **Public schema resolution and schema-projected builds** (`mache-734971`).
  The new `schema` package owns bundled presets and contained file references.
  `build.ParseWithSchema` accepts a caller-provided topology, while
  `build.ParseWithSchemaRef` accepts a preset or schema path and retains the
  language metadata needed by the grammar-coverage guard. Both run the complete
  pinned-leyline → `ASTWalker` → `Engine` → SQLite pipeline without CGO. The
  CLI now delegates to this API instead of carrying a second projection recipe.

- **Nodes carry a source location, completing the browse ladder**
  (`mache-e57065`). `graph.Open` previously returned nodes whose `Origin` was
  nil, so a consumer could FIND a symbol and not open it — no line, no column,
  not even the byte range `SourceOrigin` is shaped to hold. `_ast` already had
  everything needed, keyed by the same `node_id` `LookupDef` returns, so this
  is mache-side plumbing with no ley-line-open change.

  `SourceOrigin` now carries both units, and the distinction matters: byte
  offsets pass through unchanged because write-back splices by byte, while
  `StartLine`/`StartCol`/`EndLine`/`EndCol` add the +1 that turns tree-sitter's
  0-based rows into what every editor, terminal and LLM context speaks. 1-based
  means `0` unambiguously signals unknown. A projection without `_ast`
  (standalone mache, no ley-line) yields a nil Origin rather than a
  zero-valued one.

- **`examples/publicapi` — an executable proof that the public API is
  sufficient on its own** (`mache-77cf75`). Every other test in this repo may
  import `internal/`, so none of them can answer "could an external consumer do
  this?". This one imports only `mache/build` and `mache/graph`, enforced by a
  lint that fails the build if that stops being true — and whose stated remedy
  is to promote what the example needed into the public API rather than add the
  import.

  It found two defects on its first run, in an API that had just been
  deliberately reviewed.

- **A growth-class gate on projection call extraction** (`mache-c0537f`). mache
  shipped an `O(nodes²)` projection regression through green CI
  (`mache-4f3840`); its fix was proven afterwards by a hand-built byte diff
  between two binaries, and nothing has stood between that path and a repeat
  since.

  The gate asserts a **count of SQL statements**, not a duration.
  `ExtractCalls` issues one query per registered call pattern, so the count is a
  property of the language and must not vary with how many calls a file
  contains — measured, it is **19 statements at 10, 100 and 500 calls**.
  Reintroducing a per-scope query loop takes it to 519 at 500 calls, which the
  gate reports with the numbers and the reason.

  A count rather than a time because wall-clock cannot separate "slower runner"
  from "wrong complexity class", and timing gates in this repo have receipts:
  `baselines.toml` pins a `wall_ms` needing manual bumps, and `mache-434ecc` is
  an open flake where a 50ms ticker missed an 80ms window under CI load.
  `docs/reference/projection-performance.md` records the fix as `n^2.02` →
  `n^0.92` and warns against quoting any single "N× faster" figure; a gate
  pinning one wall-time would be that same mistake in gate form.

  The sweep is per-**file** call count, not repo size — the quadratic was
  per-file, so a large repo of small files barely exercises it. New package
  `internal/sqlcount` provides the counter, calibrated by its own test against
  known statement counts.

- **`mache build` reuses the previous projection** (`mache-e7d9d0`). The parse
  was already incremental (`mache-80a851`); the projection was not, so a
  rebuild of an unchanged tree still re-projected every file. It now reuses the
  output db when an identical build wrote it — same schema, same mache version,
  same pinned leyline, checked against a fingerprint the build stamps — and
  re-projects only what changed. On mache itself a rebuild drops from 21.4 s to
  **2.35 s**, and touching one file costs 2.53 s.

  The correctness bar is byte-identity: an incrementally rebuilt projection
  must equal a cold build of the same tree, after an edit and after a delete.
  Four things had to change to get there. Files sharing a container root are
  re-projected together, because a container carries the context of whichever
  file wrote it LAST and skipping a subset changes the winner. A re-projected
  file is cleared BEFORE it projects, not at commit, because projection writes
  through to the store as it goes and the commit-time delete keys on the same
  ids — measured, a re-projected file kept 2 of its 24 refs. A file's previous
  construct directories are removed using the claims recovered from the index,
  not just this run's. And file-level refs, filed under a synthetic caller id
  that is not a node, plus the `_index_coverage` row, are removed with the file.

  **Behaviour change**: when a deleted file owned a bare construct id, the
  surviving file now takes it, matching a cold build. `mache-31abc0` pinned the
  opposite for reference stability. Determinism won — otherwise two people with
  identical source get different graphs depending on their edit history.

- **`resolve_ref` mounts resolved sub-graphs so other MCP tools can query
  them, and gains a `gomod:` scheme** (`mache-bdcd2b`, `mache-be0b9f`,
  ADR-0016 steps 2–3). Previously `makeResolveRefHandler` discarded its
  `graph.Graph` parameter entirely and returned flat filesystem metadata; a
  Terraform `mod:./modules/vpc` reference or a Go `gomod:` import path now
  resolves via `internal/resolve`'s `Registry` (`LocalPathResolver` /
  `GoModResolver`) and mounts the result under a `resolve/<hash>` prefix
  returned as `graph_path` — `list_directory`, `find_definition`, and
  `find_callers` on a `*lazyGraph` session route into it transparently
  (`find_definition`/`find_callers` federate base graph + mounts; a
  single-source serve's root identity is unchanged, since resolve mounts
  live in a side `CompositeGraph`, not the served graph itself). Mounting
  is idempotent and coalesced (`singleflight`) per resolved target.
  `LocalPathResolver` reuses `graph.Build`/`graph.Open` exactly like
  `GoModResolver` — no separate `ingest.Engine` ingestion path.

- **`resolve/` — the public facade for `internal/resolve`**, mirroring
  `graph.Open`/`graph.Build`'s pattern: `Registry`, `Resolver`,
  `GoModResolver`, `LocalPathResolver` re-exported via type aliases so an
  external Go consumer can resolve a `gomod:`/`mod:` locator to a queryable
  `graph.Graph` without importing `internal/resolve` (which Go's `internal/`
  visibility rule makes otherwise unreachable outside this module).

- **`internal/resolve` — the first two beads of ADR-0016's cross-language
  reference resolver, and a new companion ADR-0025 for how resolver
  bodies work** (`mache-e6d582`). ADR-0016 (Proposed since May) defines an
  open scheme registry for cross-language locators (`mod:`, `npm:`,
  `gomod:`, ...) but nothing in its 5-bead implementation sequence had
  landed. Ships `Resolver`/`Registry` (`mache-bd97d9`, exactly per its
  spec) plus `GoModResolver` — a `gomod:` resolver that shells out to `go list -json` (Go's own module-resolution tool, not a hand-rolled
  `go.mod`/semver parser) and, once it names the resolved package's
  directory, indexes it with this session's own `graph.Build` +
  `graph.Open` facades. ADR-0025 documents the general pattern this
  establishes for future ecosystem schemes (`npm:`, `cargo:`, ...): shell
  out to that ecosystem's own JSON-emitting resolution tool, don't
  reimplement its manifest/lockfile semantics.

- **`graph.Build` — produce a `.db` without shelling out to the `mache`
  CLI** (`mache-3edd21`). `graph.Open` (below) fixed *querying* an
  already-built `.db` as a library, but *producing* one still required the
  CLI: `cmd/build.go`'s leyline resolution/auto-download and `leyline parse`
  invocation weren't exposed anywhere in the public `graph`/`ingest`
  packages. `graph.Build(source, output)` is the library equivalent of
  `mache build <source> <output>` with no `--schema` flag — the common case,
  and what `Open` expects (a raw leyline-parsed `.db`). It resolves the
  pinned leyline binary the same way every mache entry point does
  (PATH-if-pin-matching, else the version-namespaced cache, else
  SHA-verified auto-download). Deliberately scoped to that: the `--schema`
  re-projection path (`Engine`+`ASTWalker` over a custom `api.Topology`) and
  the CLI's `_mache_meta` provenance stamping (which identifies the mache
  *binary*, meaningless for a library caller) stay CLI-only.

- **`graph.Open` — a facade that makes the public `graph` package actually
  work as a library** (`mache-04972b`). Loading a mache `.db` via
  `graph.MemoryStore` + `graph.ImportSQLite` left `LookupDef` returning `[]`
  and `QueryRefs` erroring "refsDB not initialized": `ImportSQLite` only
  replicates the plain node tree and never touches the `node_defs`/
  `node_refs` tables a mache-produced `.db` carries. `graph.Open(dbPath)`
  wraps the same `SQLiteGraph` backend mache's own CLI already uses for a
  `.db` source — it reads `node_defs`/`node_refs` directly off the file, so
  `LookupDef`/`QueryRefs`/`GetCallers` work immediately with no
  import/populate step. `graph.SQLiteGraph` and the full-signature
  `graph.OpenSQLiteGraph` are also now exported for callers who need a
  custom schema or renderer. `ImportSQLite`'s doc comment now states its
  limitation explicitly.

- **`mache init` registers a per-project token so shared-daemon sessions
  resolve without depending on MCP `roots/list`** (`mache-6ec106`). The
  canonical setup — one shared HTTP daemon, `mache init` registering a bare
  `http://localhost:7532/mcp` in every client — depends entirely on the
  connecting client answering a server-initiated `roots/list` request.
  `roots/list` requires the client to keep a channel open for server-pushed
  messages; many real MCP HTTP clients are plain request/response and never
  open one, so for them root discovery isn't slow, it's structurally
  undeliverable — confirmed against `mache-76c919`'s history (~15
  reproductions from Codex across ~10 repos, zero successful `ListRoots`
  resolutions) and reproduced directly with a raw HTTP client that never
  declares MCP roots support.

  `mache init` now writes `?project=<token>` into the URL it registers,
  where the token is `BLAKE3(local-machine-salt ‖ absolute-project-path)` —
  deterministic (re-running `mache init` reproduces the same token instead
  of orphaning already-registered client configs) but salted so a remote
  attacker can't just hash a guessed path and get a hit. The daemon resolves
  `?project=` by looking the token up in its own local registry
  (`~/.mache/projects.json`, written only by `mache init`) — it never
  accepts or trusts a caller-supplied path directly, so a guessed or stale
  token produces a registry miss, not a disclosure. An unrecognized token
  gets a distinct, actionable error naming `mache init` rather than the
  generic "workspace root unavailable" diagnostic.

- **`mache doctor` — a health surface for a setup that previously had none**
  (`mache-4ae285`, `mache-956488`). The incident that prompted it presented as
  three unrelated symptoms — empty sheaf cache, `get_overview` timing out,
  `leyline parse` killed — with one cause: stale daemons squatting the shared
  arena plus an unregistered workspace. Diagnosis took `launchctl`, `lsof` and
  log archaeology because nothing in mache could say so.

  `doctor` now runs nine checks — `binary`, `daemon`, `crash-loop`,
  `version-skew`, `leyline-pin`, `arena`, `project`, `client-token`,
  `readiness` — and names a remediation for each failure. `daemon` is a real
  MCP `initialize`, not a TCP connect, because a stale daemon holds the port
  just fine; `leyline-pin` resolves at the exact pin **without** downloading,
  because a diagnostic reports the world, it does not change it. Three-valued,
  so only `fail` sets the
  exit code and it works as a gate as well as a report; `--json` for agents;
  every probe bounded, because a diagnostic that can hang is worse than none
  when the thing being diagnosed is a timeout.

  Readiness is separate from liveness on purpose. The HTTP layer answers
  `initialize` before any graph exists — per-session graphs build lazily — so a
  daemon whose graph build is wedged passes the handshake perfectly and serves
  nothing. Readiness issues a real `get_overview`, the one tool that must touch
  the session's graph to answer at all, and classifies the reply:
  `serving` / `building` (transient, warn) / `not-serving` (fail) / `unknown`.

- **Community detection at file and directory granularity** (`mache-a4eeb0`).
  Bounded, correct community detection still could not answer "how should
  `cmd/` be split", because the projection ran over every AST node and the
  largest communities came out as CHANGELOG sections and test-function bodies.

  The filesystem hierarchy was already in the ids
  (`cmd/serve.go/function_declaration_1/block/…`), so file and dir cells are a
  prefix operation on data mache already holds — no re-ingestion, no second
  index, language-agnostic by construction. `get_communities` gains
  `granularity` (`construct|file|dir`) and `scope`. Per-token dedup is
  load-bearing: 40 references inside one file are one occurrence of that file,
  and without it chatty files reintroduce at cell level exactly the hub
  distortion fan-in pruning removed at token level.

- **`graph.LookupDefNodes` closes the ids-vs-nodes asymmetry** (`mache-b094fa`).
  `LookupDef` returned ids while `GetCallers`/`GetCallees` returned nodes, so
  every consumer wanting nodes from a token lookup wrote the same conversion
  loop. `LookupDef` is deliberately unchanged — ids are the right answer when
  the caller only needs identity — and the new variant is exposed as
  `graph.DefsNodeLookuper` alongside the other capability interfaces. A
  definition whose node cannot be loaded is skipped rather than failing the
  call: `node_defs` can outlive a node during an incremental reparse.

- **Go imports are projected as `gomod:` tokens** (`mache-da2a40`), which is
  what makes the `gomod:` resolver above reachable from an ordinary
  `mache build --schema go` projection.

### Changed

- **The ley-line pin moved to v0.15.1 and then to v0.19.1** (`mache-ae82ac`,
  `mache-9331aa`). The v0.19.1 pin is what this release ships.

- **Dependencies** (`mache-1e2caa`, `mache-2d261e`, `mache-8bf5fa`,
  `mache-3dbaad`): the dependabot batches since v0.21.1, including mcp-go 1.1.x,
  hcl 2.25.0, modernc sqlite, ojg, go-task 3.54.0 and go-billy 5.9.2.

- **Graph reads compile each SQL statement once, not once per call**
  (`mache-3063fb`). Every `NodesTableReader` read — `GetNode`, `ListChildren`,
  `ListChildStats`, `ReadContent`, `GetCallers` — passed a query string to
  `database/sql`, which re-parsed and re-planned it on every call. Those are
  the operations an NFS `READDIR`/`LOOKUP` storm or an MCP `list_directory`
  walk hammers. Each statement is now prepared lazily on first use and reused
  for the life of the graph, and `SQLiteGraph.Close` / `WritableGraph.Close`
  release them. The statements are lazy so that a db with no `node_refs` still
  fails only on `GetCallers`, as before.

  `internal/sqlcount` now counts prepares as well as queries. The new gate
  (`graph/nodes_table_prepare_test.go`) asserts zero compiles across 10, 100
  and 1000 calls of each operation after warm-up. It is a count rather than a
  timing, so it has no flake surface.

- **The LLO schema boundary is its own package** (`mache-be17ce`).
  `internal/lloschema` now owns the translation from ley-line-open's physical
  schema to mache's stable vocabulary — `v_ast`, `v_nodes`, `v_defs`, `v_refs`,
  and the `TableHasColumn` probe they are built on.

  It lived in `internal/smells`, which imports `graph` — so `graph` could not
  install the canonical views without a cycle. That is the actual reason the Go
  readers still spell out LLO's physical column names while the smell rules no
  longer do, and why `projection-v6` broke them. `lloschema` declares its own
  single-method `Querier` instead of importing `graph.RefsQuerier`, so the
  dependency is legal in the direction that was needed; it is a **leaf** among
  the extracted packages, verified: its only mache-internal dependency is
  `internal/lsp`.

  Views derived for a particular rule's question — `v_test_nodes`,
  `v_vendored_files`, `v_doc_refs` — stay with the rules. That split is what
  took the 247-line `EnsureCanonicalViews` apart along a real seam rather than
  a line count.

  `internal/mcpserve` stopped importing the smell engine entirely as a result:
  it was reaching into it only for a schema probe.

- **`v_defs` and `v_refs` work on projection-v6** (`mache-be17ce`). They probed
  every *additive* column LLO has ever added — `node_hash`, `canonical_kind`,
  `qualifier`, the spans — but assumed `node_defs.node_id` exists. v6 renamed
  it to `nid`, and `container_node_id` to `container_nid`, so both views failed
  outright there while `v_ast`/`v_nodes` were fine. Identity is now resolved by
  probe, like everything else, and aliased back to the stable name.

- **One definition of the canonical views, not two** (`mache-be17ce`).
  `SQLiteWriter` baked a static, mention-only `v_defs`/`v_refs` into every
  database it created, while `smells.EnsureCanonicalViews` installed TEMP views
  of the same names — probed against what the producer actually wrote — that
  shadowed them. Two definitions of the same view names with different shapes,
  the persistent one permanently stale and reachable only by a reader that
  forgot to install the real ones.

  The writer now installs **no views**, and the dead `ingest.EnsureCanonicalViews`
  goes with them: it had no production caller, and its own test said it existed
  "so Step 4 can adopt it" — a step that never happened.

  Databases written before this still carry the persistent pair, and the
  shadowing that keeps them correct stays covered by a fixture now explicitly
  modelling *history* rather than current output. The conformance test asserts
  the inverse of what it used to: that the writer creates none of those views.
  Re-introducing one would otherwise be **silent** — shadowed for every reader
  that installs the TEMP pair, and wrong only for one that does not.

- **Smell rules read ley-line-open's schema through views, not column names**
  (`mache-be17ce`). **Custom rules must do the same**: read `v_ast`, `v_nodes`,
  `v_defs` and `v_refs` rather than `_ast`, `nodes`, `node_defs` or
  `node_refs`, and name the view in `Requires`. `examples/smell-rules/` is
  updated to match.

  LLO's projection-v6 (release v0.20.0) renames `_ast.node_id` to `nid`,
  replaces `_ast.node_kind` with a `kind_id` into `kinds`, drops `source_id` in
  favour of `nid >> 24`, and replaces `nodes.id`/`name`/`parent_id` with
  `nid`/`name_id`/`parent_nid`. All fourteen built-in rules named those columns
  directly, so a producer release rewrote every one of them.

  The views are not a compatibility shim — rendering the old path-string id
  back out of v6 would reinstate the ~1 GB of path text across six b-trees that
  v6 exists to delete. What is stable is the **vocabulary**: `node_id` is a
  path string on v4 and an integer on v6, and consumers treat it as opaque.
  `source_id` stays the repo-relative source path on both, because rules scope
  and report by it.

  Proven to change no rule's meaning rather than argued: both rule sets over
  one identical tree, every rule, no baseline — **6,682 findings each side,
  sorted and diffed, empty in both directions**.

  `v_refs` also gains `node_id`, the occurrence itself, distinct from
  `referrer_node_id`, which resolves through the container to the enclosing
  definition.

- **A source file is projected from its db section in three statements, not
  fifty-five** (`mache-40ce82`). The cold path spent 90% of its SQLite time in
  per-construct statements: every registered call pattern ran its own
  `LIKE`-prefixed recursive query, every `extract` re-read `_source`, and every
  file-level walk re-fetched the file's rows. `ASTWalker` now loads a file's
  whole `nodes ⋈ _ast` section once (`fileIndex`, ordered by `start_byte`,
  indexed by id/kind/parent) and evaluates every pattern, context extract,
  doc-comment scan and package lookup against it in memory. Per Go file that
  is one section load, one `_source` read and one `_imports` read — exactly
  three statements, independent of how many constructs the file holds
  (`TestProjectSourceFile_StatementCountIsTheSection`: 10 constructs and 500
  are both 3; non-Go is 2; before, 55 / 1035 / 27). `queryCallPattern` and its
  `LIKE` escape are gone; `ExtractCalls*` and `ExtractQualifiedCalls*` share
  one evaluator, whose qualifier and value-position rules are pinned by unit
  tests. The golden projection is byte-unchanged.

- **Leyline pin bumped v0.18.2 → v0.19.0, adopting `projection-v4`**
  (`mache-bc6ca3`). `nodes.parent_id` is now a GENERATED column derived from the
  row's own `id` and `name`; `node_defs`/`node_refs` carry their own
  `node_kind` and span columns so a range no longer requires a join against
  `_ast`; `_ast` gains `blob_ord`. Reads are unaffected and nothing was removed,
  but an INSERT or UPDATE that merely NAMES a generated column is rejected at
  PREPARE time — so mache probes the shape and adapts its column list rather
  than assuming. The probe is deliberately at runtime rather than keyed on the
  projection version, because ley-line-open plans to return `parent_id` to a
  stored integer FK in a later break.

  `internal/fixturedb`'s mirror was re-derived from the released binary, and
  now stores the DDL with SQL comments stripped: upstream documents columns
  inline and those comments contain backticks, which cannot appear in a Go raw
  string literal. `normalizeDDL` already discarded comments on both sides, so
  the conformance guarantee is unchanged.

  `fixturedb` additionally refuses a `Where{Name}` or `Where{Parent}` that
  contradicts the construct's id. Under a stored `parent_id` such a fixture was
  merely odd; under a derived one it silently takes a parent nobody wrote, and
  six smell rules join on `parent_id`.

- **BREAKING: `internal/graph` and `internal/resolve` are now the public
  `graph` and `resolve` packages, and the type-alias facades are gone**
  (`mache-9a89cd`). The facades were curating the wrong axis. A
  `type X = internal.X` alias is a TOTAL re-export — every exported method
  comes with it — so they provided no encapsulation, while the interfaces a
  consumer actually needs (defs lookup, refs query, db path, schema) stayed
  unexported in `cmd/`. What they did cost was documentation: because the
  real types lived in an `internal/` package that pkg.go.dev will not render,
  `go doc ./graph Node` printed

  ```
  type Node = ig.Node
  ```

  and nothing else — no fields, no methods. `SQLiteGraph` was sharper still,
  its doc comment advertising "LookupDef/QueryRefs/GetCallers query the db's
  own tables directly" while hiding every one of those signatures. The public
  API was undocumentable as built, which defeats the purpose of the `resolve/`
  facade (ADR-0016), whose entire reason to exist is external consumption.

  Migration is an import-path rewrite; no symbol names changed:

  ```
  github.com/agentic-research/mache/internal/graph   -> .../graph
  github.com/agentic-research/mache/internal/resolve -> .../resolve
  ```

- **BREAKING: `graph.Build` moved to the new `build` package as
  `build.Parse`.** Merging `internal/graph` into `graph` would otherwise close
  an import cycle — `graph/build.go` imports `internal/leyline`, which imports
  the graph package for `Node`/`CommunityResult`/`DetectCommunities`. `Build`
  touches no graph types (it shells out to `leyline parse`), so it belongs
  with build orchestration rather than the graph data structures. Breaking the
  cycle by inverting leyline's dependency would have meant duplicating those
  types, and by injecting the resolver through a package var would have meant
  action at a distance.

  ```
  graph.Build(src, out)  ->  build.Parse(src, out)
  ```

- **Leyline pin bumped v0.13.0 → v0.15.1.** Adopts three upstream releases
  (v0.14.0 "the signing train": DSSE/in-toto envelope, wasm32 artifacts,
  `leyline self install/update`; v0.15.0 "execution/v1": tier ceilings, the
  confinement manifest + attested digest; v0.15.1: fixes the v0.15.0
  confinement digest so it actually commits to the policy). None of it
  touches the \_ast/node_refs projection mache consumes — `ir_schema_version`
  (merkle-ast-v2) and `wire_format_major` (1) are unchanged across the gap,
  and the fixture DDL conformance test
  (`TestLeylineSchema_MatchesPinnedBinary`) is byte-identical against the new
  binary, so no `.db` rebuild is required. Two smell-baseline entries moved
  in the safe direction (false positives removed): `duplicate_code` in
  `cmd/serve_test.go` (33 → 31) and `untested_function` on
  `internal/leyline/daemon_source.go` (1 → 0, since `SetDaemonSource`/
  `DaemonSource` are in fact exercised by `cmd/serve_lsp_enrich_test.go` — a
  cross-package test-linkage case v0.13.0 missed).

- **Leyline pin bumped v0.15.1 → v0.18.0** (`mache-18caf3`), and again to
  **v0.19.1** (`mache-233902`) — the pin the current release ships. Both v0.18.0
  changes mache consumes were filed from mache, and both had to land with the
  pin because pin matching is exact. `--cdc-target source-blobs`
  replaces the bare `--cdc` default, which was measured at **+468 MB / +21%
  index for 2.06 MB of dedup** because all 421,424 nodes fall below the 8 KiB
  chunking floor; whole-file chunking is cost-neutral at +0.35%. And
  `--reset-arena` replaces mache's hand-rolled file removal — the flag failed
  even on a fresh arena before v0.18.0 (`ley-line-open-e37e03`, filed from
  here). Which files a warm start can recover from is leyline's business, and
  that set has grown across releases.

  Pin-bump checks recorded rather than assumed: no IR lineage boundary crossed
  (`merkle-ast-v2` at both ends, so existing `.db` artifacts stay valid),
  compat floor unmoved, producer DDL byte-identical on re-derivation, smell
  baseline unmoved.

- **`task install` delegates to `mache install`** (`mache-4421f7`). The task
  overwrote `~/.local/bin/mache` with `cp` **while the supervised daemon was
  executing that file**, then asked launchd to kickstart it; the relaunch
  failed and the MCP daemon stayed dead on `:7532`. mache's own installer
  already did this correctly — `copyExecutable` writes a temp file beside the
  destination and `os.Rename`s it, so the old inode survives for anyone holding
  it open — and its doc comment warns about exactly the primitive the Taskfile
  reimplemented. The glue was not merely duplicative, it was worse than the
  first-party implementation it bypassed. The separate `codesign` step was
  redundant (`task build` runs the identical command on the same bytes) and is
  gone with it.

- **The legacy LSP defs/refs clone is collapsed** (`mache-4a92cf`) — the
  largest duplicated block in production code, now one implementation.

### Fixed

- **The file watcher indexes files that were already in a new directory**
  (`mache-538c51`). When a directory appeared, the watcher started watching it
  but never reported what was already inside. A file written right after
  `mkdir`, or a whole directory moved in (`mv`, `git checkout` of a new
  package, unpacking an archive), produced no event of its own, so it was
  missing from the index until something touched it again. A new directory's
  existing source files are now reported through the same debounce as any
  other change. The test that hid this behind a 500 ms sleep, and still
  flaked on macOS CI, now writes immediately and passes 50 runs in a row. A
  second test moves a pre-populated directory in and fails every time without
  the fix.

- **`get_communities` and `get_architecture` answer on real repositories, and
  the answer is right** (`mache-92fe87`). `get_architecture` refused anything
  with more than 5000 reference tokens, and `get_communities` with
  `summary=true` returned 2.4 MB. The cap measured tokens, but the cost is pairs
  of nodes sharing a token. Worse, a few hub tokens (`t` in Go tests alone was
  49M pairs) joined thousands of unrelated nodes, so the communities were wrong
  as well as slow.

  Tokens above a fan-in cap (default 100) are now pruned. On mache's own tree
  that keeps 98.5% of tokens and removes 99.2% of the work: 32.5 s became
  215 ms, and modularity went from 0.543 to 0.985. `max_fan_in` and `limit` are
  parameters. When the pair budget forces a tighter cap, the answer reports
  `effective_max_fan_in` and the pruned tokens rather than refusing. Sheaf
  regions are built from these communities, so cascading invalidation now
  follows meaningful boundaries too.

- **`get_architecture` returns the same answer to the same call**
  (`mache-5e2cf4`). It ranked `most_referenced` and `key_abstractions` from Go
  maps with no tie-break and then kept the top 20, so ties came out in a
  different order every call, and a tie at the cut changed which symbols were
  returned at all. Ties now break on the symbol name.

- **`mache daemon restart` no longer races launchd's drain** (`mache-96465d`).
  The reload bootstrapped the new job before the old label had left the launchd
  domain. It now waits for the old job to be gone (bounded by the plist's 45 s
  `ExitTimeOut`), in both the daemon verbs and the install-time restart, and a
  stuck drain fails loudly naming that step. The plist now bakes `HOME`, so
  launchd cannot start the daemon against a different home than the one it was
  installed for. A hermetic real-launchd E2E (`task test:launchd-e2e`) found the
  race on its first run.

- **Recovered correctness repairs** (`mache-595c96`, `mache-c5e114`):

  - project identity paths are canonicalized (`mache-0e4773`);
  - the `current_root` coherence contract is corrected (`mache-0df550`);
  - `find_definition` preserves workspace-resolution failures instead of
    hiding them, and retries a transient roots discovery;
  - an unavailable graph's error reaches the caller instead of being replaced.

- **No false "stale daemon" warning about a daemon on the pinned binary**
  (`mache-d446a4`). Since the v0.19.1 pin, mache warned "reachable leyline
  daemon reports 0.18.1 but mache pins v0.19.1, stop the stale daemon" about
  daemons running exactly the pinned binary, including the one it had just
  spawned itself, and `mache doctor` reported 0.18.1 as the serving version.
  mache read a `version` key the daemon never sends, then fell back to
  `schema_version`. That is the public schema-client contract, which LLO
  versions separately (v0.19.1 and v0.20.1 both report 0.18.1). The check now
  compares the daemon's `binary_version` to the pin, and a daemon that doesn't
  report one is left unjudged. The tests had passed because their fake daemon
  answered in a shape no real daemon uses; it now answers in the real one.

- **`mache build` publishes its output in one step** (`mache-21c210`). Both
  build paths used to write the output db in place:

  - The raw path removed the file and then copied over it.
  - A schema build removed the file and projected into it, or rewrote rows
    inside it when reusing a previous projection.
  - `_mache_meta` was stamped afterwards, as a second write into a file
    readers might already have open.

  A server or mount opening the db mid-build could find it missing or
  half-written. Because the projection writer runs `journal_mode=MEMORY`, a
  crash mid-build left the output corrupt.

  The finished, stamped database is now built at a private path beside the
  output and renamed into place. Readers see the previous db or the new one,
  and a failed build leaves the previous one intact. A reader that already has
  the db open keeps the file it opened until it reopens.

  The new primitive is `internal/fsutil.Publish`. It refuses to publish while
  the producer has left anything beside the file, such as an uncheckpointed
  `-wal`, because renaming the main file alone would lose committed writes.
  `projcfg.WriteFileAtomic` and `cmd`'s `copyFile` now live in the same package
  instead of being separate copies.

  For library callers, `build.ParseWithSchema` and `build.ParseWithSchemaRef`
  publish the same way. A new `build.WithFinalize` option runs a function on
  the finished database before it is published. `build.Parse` is unchanged: it
  hands the output path straight to `leyline parse`, which writes sidecars
  beside it.

- **The temp-parse cleanup leaked leyline's capnp sidecars, and the reaper
  could not see them** (`mache-8178a5`, following its own fix). Verified in the
  wild rather than assumed: after the reaper shipped, one machine still held
  **804 orphaned files, 150 MB** — and **zero** `.db` files among them.

  Two bugs compounding. The temp-parse cleanup removed the db, `-wal` and
  `-shm` but not the three `.capnp` sidecars, so **every successful parse**
  leaked them. And because the sidecars key on the db's *stem*, a sweep
  globbing `*.db` could never reach one whose db was already gone — which,
  thanks to the first bug, was all of them.

  Every deletion path now goes through one list of what an entry is, shared by
  the temp cleanup, `parseCacheEntry.discard` and the reaper; three
  hand-maintained copies is what let them disagree. The sweep also matches the
  sidecar patterns directly, so a db-less orphan is reachable. The cleanup is a
  named function rather than an inline closure specifically so its contract can
  be tested — nothing asserted it before, which is how the leak stayed
  invisible until a disk filled.

  Measured after: 804 orphans → 18, all from the last few minutes, none older
  than the 24 h cutoff.

- **mache no longer fills the disk** (`mache-8178a5`). Measured on a developer
  machine: **over 100 GB** across two leaks, a 926 GB volume down to 1.8 GiB
  free, and `task check` failing outright with `no space left on device`.

  `$TMPDIR/mache-leyline-*.db` — **7,247 files**. `AutoInvokeLeylineParse`
  falls back to a temp db whenever the parse cache is unavailable, which is
  every `go test`, since the hermeticity guard deliberately refuses the real
  `~/.mache` there. Its cleanup is a returned closure, so a panic, a failed
  assertion or a caller that forgets leaks ~1.8 GB, and nothing ever swept
  them.

  `~/.mache/parse` — **64 GB across 38 entries**. The cache had no eviction,
  and the key includes the source root, so every distinct tree minted a
  permanent entry.

  Both are now swept at parse time: orphaned temp dbs older than 24 h are
  removed, and the parse cache is held to a 10 GiB budget, evicting
  least-recently-used entries and **skipping any an another process holds a
  lock on**. Sidecars count and are removed with their db — the `.ast.capnp`
  beside an entry is routinely larger than the `.db` itself, so budgeting on
  the db alone undercounts by most of an entry. Both bounds are overridable
  with `MACHE_TEMP_DB_MAX_AGE` and `MACHE_PARSE_CACHE_MAX_BYTES`.

- **The smell gate stopped re-parsing the whole tree on every run**
  (`mache-8178a5`). `smells:run` extracted `git archive HEAD` into a fresh
  `mktemp -d`, and the parse cache keys on the source root — so every run
  minted a new ~1.8 GB entry that could never be hit. 100% miss *and* 1.8 GB
  retained, per invocation; this is what filled the volume.

  It now extracts to a fixed path keyed by the resolved repo root. Measured on
  this tree, the parse step went from **15,572 ms to 41 ms**, and the run
  reuses its cache entry instead of adding one. `rm -rf` still precedes each
  extraction so a file deleted since the last run cannot linger — leyline keys
  on content hash, so that costs nothing (`0 parsed, N unchanged` either way).

  The directory stays **outside** the repo. An extracted copy placed anywhere
  under `$PWD` is walked by every repo-scanning lint — `decomp_invariants`,
  the regexp ratchet, the LLO boundary, removed-symbols — which then report
  the copy's contents as new violations; a first attempt under `.task/` failed
  four of them. The key is the `pwd -P` repo path, so two checkouts never
  share an extraction and a symlinked checkout agrees with its real one.

- **A clean checkout is actually clean** (`mache-7bc00f`). `git status` on main
  reported four untracked paths that must never be committed: `.mache.json`
  (written by `mache init`, whose `.claude/` half was already ignored and which
  has never been tracked in any branch), `claude-resume.txt` and
  `codex-resume.txt` (the same artifact as the `/resume.txt` the ignore list
  already names), and `__pycache__/` beside the tracked Python in
  `benchmarks/cost-quality/`. Each was already covered by a convention this
  repo had written down; only the rules were missing.

  This matters more than tidiness: the standing rule here is never
  `git add -A`, and that rule is only as safe as the ignore list beneath it.
  `TestGitignore_CoversGeneratedAndPerClonePaths` now fails if any of the four
  stops being ignored, and a second test runs `git check-ignore --no-index`
  over every tracked file so a rule cannot grow broad enough to swallow
  something the repo ships. `--no-index` is load-bearing — without it
  `check-ignore` stays silent about tracked paths and the guard passes
  vacuously, which is how adding `*.go` to `.gitignore` went undetected on the
  first attempt. It found two files that are both tracked and ignored, where
  the rule has therefore never done anything; they are named in a ratchet and
  filed as `mache-8b6a8a`.

- **A developer's global Git hooks no longer reach into mache's test
  repositories** (`mache-0fd9aa`). `HermeticGitCommand` dropped Git's
  repository-local environment variables but left `core.hooksPath` alone, so a
  global hooks directory ran inside the temp repositories tests build. rsry
  installs one whose commit-msg hook rejects any message without a bead
  reference, and it failed seven tests in `internal/mcpserve` on
  `git commit -m "init"` — invisible to CI, which has no such hook, and
  indistinguishable from a real failure locally. Hooks are wrong for every
  call site regardless: these are read-only queries and throwaway clones, none
  of them a commit the developer authored.

- **An incremental re-index reaps a deleted file's constructs** (`mache-31abc0`).
  An incremental pass walks the files that are PRESENT, so a deleted file was
  never visited and nothing removed what it had projected. The graph kept
  serving a function that was no longer in the source, `find_definition`
  returned a construct for deleted code, and `dead_code` and
  `duplicate_definitions` kept counting it. `cmd/mount.go` is the only
  production caller of the file-index skip, so it had this. Any path the index
  knows and the walk did not see is now removed: the leaves by path, the
  construct DIRECTORIES by ID — they carry no `source_file`, so nothing can
  reach them by path — and the `file_index` row too, or the path stays "known"
  and every later build repeats the decision. A surviving file keeps the ID it
  already has; the reap is not an excuse to re-derive the assignment, because
  renaming would break every reference an agent already holds.

- **An incremental re-index can no longer overwrite a skipped file's construct**
  (`mache-7a7919`). `claimConstructID` starts from an empty map on every
  `Ingest`, so a file the incremental pass SKIPPED had no claims represented,
  and a changed file rendering the same construct name took the bare ID the
  skipped file still owned in the output db. Two files both declaring `shared`
  projected as `fns/shared` and `fns/shared.from_b_rs` on a full build; on an
  incremental pass that skipped the first, the second claimed `fns/shared` —
  and merged into the existing index db that write REPLACED the first file's
  function with the second's body, leaving `fns/shared.from_b_rs` pointing at
  content that was no longer anywhere. After editing one file,
  `find_definition` on the other's function returned the wrong body.
  `cmd/mount.go` is the only production caller of the file-index skip and it
  merges into the existing db, so it had this. `LoadFileIndex` now recovers
  each file's claimed IDs from the previous projection — a construct directory
  carries no `source_file`, so the owner is recovered through its leaf's parent
  — and a skipped file's claims are seeded before anything projects. This is
  the prerequisite for wiring the skip into build and serve (`mache-e7d9d0`),
  which is where the remaining warm-path cost is.

- **Rebuilds reuse the parse instead of redoing it** (`mache-80a851`). leyline
  re-parses an unchanged tree in 35 ms against 16.6 s cold, by diffing the tree
  against what its output db already holds. mache never got that path: it
  parsed into a fresh `os.CreateTemp` file on every invocation and deleted it
  afterwards, so leyline had nothing to diff and re-parsed everything, every
  time — every `mache build` and every `mache serve` start was a full cold
  rebuild by construction. The parse db is now persistent, keyed by resolved
  source root AND pinned leyline version, under `~/.mache/parse`. On mache
  itself a rebuild of an unchanged tree drops from 36.2 s to 13.2 s and from
  3.62 GB peak to 1.03 GB, which is inside the cold-path memory envelope —
  the blowup is the 1.87 GB SQLite insert, and on an unchanged tree it does
  not run. A second process on the same project fails the lock and takes the
  old private-temp path, so it is never worse than before. `task bench:cold`
  gains a warm arm reporting both.

  This also removed a second parse implementation: `build/schema.go` had its
  own `parseToTemp`, a near-verbatim copy of `AutoInvokeLeylineParse` down to
  the temp-file pattern and the `-wal`/`-shm` cleanup. It was why the cache
  did nothing for `mache build --schema` at first — the shared function grew
  the cache and the copy never called it.

- **C# records are projected, positional parameters included** (`mache-daacc3`).
  `record` has been a first-class C# type declaration since C# 9 and is
  idiomatic for DTOs and value types, but the preset had no container for it. A
  record's members projected while the record itself did not exist, so an agent
  that found `methods/Point.Manhattan` and looked for the type declaring it
  found nothing, and `get_overview` showed a codebase with no record types in
  it. `records/` now holds both `record` and `record struct`. A record's
  positional parameters are its properties — the compiler generates an
  init-only property per parameter, and they carry no `property_declaration`
  node — so `record Point(int X, int Y)` now yields `properties/Point.X` and
  `properties/Point.Y` rather than nothing.

- **A re-ingested file keeps its node IDs, and leaves no husks**
  (`mache-399c25`). Two defects compounded on the live-refresh path. `claimedIDs`
  was reset only in `Ingest`, so `ReIngestFile` found the file's OWN previous IDs
  taken and suffixed around them: one no-op re-ingest turned `fns/alpha` into
  `fns/alpha` plus `fns/alpha.from_lib_rs`, and after a rename the construct was
  still projected under the name it had first — the new token appeared nowhere in
  the graph. Meanwhile `ReplaceFileNodes` could not remove a construct DIRECTORY
  at all: it finds nodes through the file index, which only carries nodes with an
  `Origin`, and a directory has none. So the leaf was swapped out and the
  directory it hung under was left behind, empty, one per edit. Claims are now
  tracked per source file and released on re-ingest, `DeleteNodes` removes nodes
  by ID for the cases the file index cannot reach, and everything a file had is
  cleared BEFORE it is projected again rather than at commit time — with stable
  IDs, deleting at commit would strip the children, defs and refs projection had
  just written. `$` containers never claim an ID, so the directory shared by
  every file in a package is untouched.

- **C# and Ruby methods say which type declares them** (`mache-34c926`). Every
  class-based preset qualifies a method by its declaring type except these two.
  C# projected `methods/<name>` flat, so an interface method and its
  implementation collided: `ILookup.Lookup` and `Catalog.Lookup` became
  `methods/Lookup` and `methods/Lookup.from_Catalog_cs`, a filename suffix that
  distinguishes nothing when both are in one file. Properties collided the same
  way. Both are now `<Type>.<name>`, matching the go and rust presets, for
  classes, interfaces and structs alike. Ruby's top-level `methods/` container
  matched `method` nodes ANYWHERE, including inside a class body, so every
  class method was projected twice — once correctly under its class and once
  colliding by bare name at the top level. Five methods produced seven nodes.
  The top-level container is now scoped to program-level defs, and `modules/`
  gained the `methods/` container that `classes/` already had, so a module's
  methods are still reachable. Ruby also gains fixture coverage.

- **Go methods on generic receivers are methods again** (`mache-51571b`). The
  go preset's `methods/` block had two receiver shapes,
  `(pointer_type (type_identifier))` and a bare `(type_identifier)`. A generic
  receiver parses as `pointer_type → generic_type → type_identifier`, which
  neither shape reached, so every method on a generic type was projected
  NOWHERE — not under `methods/`, not under `functions/`, with no routing
  warning and no diagnostic. `dead_code`, `find_callers` and
  `untested_function` could not see them at all. Two selectors now cover the
  generic shapes, listed ahead of the bare ones because sibling schema nodes
  are an ordered choice. The receiver is the type's name, not its
  instantiation: `Stack.Push`, never `Stack[T].Push`.

- **A rendered name is one node-ID segment; slashed imports are reachable
  again** (`mache-94f571`). A schema name template is free to render a `/` —
  every non-stdlib Go import path, every relative JS import — and the ID was
  joined without escaping it. `SQLiteWriter.AddNode` derives `parent_id` and
  `name` from the LAST `/`, so `main/imports/"golden/store"` was written with
  the parent `main/imports/"golden`, which is not a node: `ListChildren` is
  `WHERE parent_id = ?`, so `list_directory` and a mount both skipped it while
  `node_defs` still listed its token. 1 such node on the `small-go-golden`
  corpus, 1967 on mache itself — every import of a slashed path. Names are now
  percent-encoded into a single segment (`"golden%2Fstore"`), `%` first so the
  mapping stays injective. The definition TOKEN is unchanged, so `search` and
  the smell rules still match the import as it is written in the source.
  `TestProjectionInvariant_EveryParentIsANode` pins reachability on both
  corpora.

- **Rust methods are receiver-qualified; `functions/` holds free functions
  only** (`mache-c777ef`). The rust preset selected every `function_item` in a
  file as `functions/<name>`, so `fn new` in twenty impls collapsed into one
  node plus `.from_<file>` suffixes, and an `impl` block's methods were only
  reachable through the block. Impl and trait methods now project as
  `methods/<Receiver>.<name>` with the method's own body — `Cell.new` for
  `impl<T> Cell<T>`, `Point.new` for `impl geometry::Point`, `Grid.into_iter`
  for `impl IntoIterator for &'a Grid`, `[u8].hash32` for an un-nameable
  receiver — and `functions/` holds free, module-level and nested functions
  only. `implementations/` stays an index by receiver, now with no generic
  arguments in its names. On ley-line-open's rs/ (320 files) that is 77
  distinct `methods/*.new` against 77 `fn new` in the parse (1 before); on the
  `medium-rust-rosary` corpus every one of 2538 `function_item` nodes is
  projected exactly once (1881 functions + 657 methods), which
  `TestRustPreset_EveryFunctionItemProjectedOnce` now pins.

  Two engine changes carry it. Selectors accept tree-sitter's `(_)` wildcard
  step (`(impl_item type: (_ type: (type_identifier) @receiver))` reaches a
  receiver through whatever wraps it), and an inner-`@scope` selector whose
  scope path reaches nothing is no longer a match — it used to fall back to
  the outer node, projecting a function-less module as `functions/<mod>`.
  Sibling schema nodes are now an ordered choice per construct: the first to
  match a scope node under a parent owns it, so a preset can list receiver
  shapes most-specific-first with a `(_)` catch-all that never re-projects
  what the specific shapes named. No shipped preset had overlapping siblings
  before, so no other projection changes (the golden gate agrees).

- **`duplicate_definitions` judges one population** (`mache-117c0a`). The rule
  counted a token's copies over every definition in the db but only reported
  the non-vendored, non-generated ones, so a vendored corpus that happened to
  define `New` made the only owned `func New(` in the repo — `fixturedb.New` —
  a "duplicate" with no visible second copy. The count and the report now share
  a single `judged_defs` set, with the vendored/generated exclusions applied
  once, before counting (the `mache-f41b43` principle: an exclusion applies to
  the population a rule judges, not to its output). Pinned by
  `TestVendoredFixtures_CannotMakeAnOwnedDefinitionLookDuplicated`; the old
  query fails it. The baseline is unchanged.

- **A build no longer holds every file's walker cache, or the whole corpus,
  until it finishes** (`mache-95a33d`). Projecting mache's own 929 files
  peaked at 1.7 GB RSS; 650 MB of that was the `ASTWalker`'s per-file caches
  (index, source, language, package, address-ref, call-token), retained for
  the walker's lifetime although nothing reads them once a file is projected —
  serve-time callee extraction builds its own walkers. `processSourceFileResult`
  now evicts a file's caches as soon as its nodes are written; peak drops to
  1.06 GB at no wall-clock cost with a byte-identical projection.

  The second half was older: the parallel Phase 1 worker pool still read every
  source file's bytes into memory, a vestige of in-process tree-sitter, and
  after ADR-0012 nothing consumed them. The pool is gone — the walk resolves
  paths, the results are sorted exactly as before, the projection runs
  sequentially as it already did — and `parsedSourceFile` no longer has a
  `content` field to fill. Two gates: one asserts zero retained cache entries
  after `Ingest`; the other makes the source unreadable between ley-line parse
  and mache projection and requires the projection to succeed anyway.

  This is the mache half of the cold-path budget (`mache-93e84b` tracks the
  leyline half, projection-v5). A laptop should not need a workstation's memory
  to index a medium repo.

- **`DeleteFileNodes` no longer scans the whole graph per file** (`mache-088304`).
  `node_refs` and `node_defs` are keyed `(token, node_id)`, so deleting a
  file's rows BY `node_id` had no index and planned as a full `SCAN` of a
  table that grows with every file ingested — O(files × refs) on every build.
  Measured on a fresh build of this repo (929 files), where every one of those
  deletes was a no-op: 7.25 s, 34% of the whole schema projection, which drops
  from 22.5 s to 15.4 s with `idx_refs_node` / `idx_defs_node` in place. The
  same statements serve the incremental path, so re-parsing ONE changed file
  in a large repo paid the same scan. A plan-shape test now asserts that no
  statement `DeleteFileNodes` runs plans as a `SCAN` — the complexity class is
  pinned machine-independently, where a timing gate would only have flaked.

- **A `go.work`/`go.mod` directive mismatch now fails first, and says what it
  is** (`mache-49b87e`). When the two disagree, every `go` command aborts before
  doing anything, so the gate surfaced it as a wall of unrelated red checks —
  lint, smells, install-verify, server-json-drift, test on both runners — none
  of them the cause. The real message appeared once, in the first line of a log
  behind an aggregator job, and read exactly like infrastructure flake. It was
  misdiagnosed as leyline-provisioning flake before anyone read that far.

  The mismatch arrives unassisted: a dependency requiring a patch-level Go
  version raises ours when bumped, and dependabot edits `go.mod` and `go.sum`
  only — it has no concept of a workspace file.

  `task check` and `task ci` now run the check first. It is a script rather
  than a test because the condition stops `go test` from running at all, and
  detection is delegated to `go list -m` rather than reimplemented: Go orders
  `1.26` *before* `1.26.0`, which is neither string nor `sort -V` ordering, and
  the toolchain is the only authority on its own rule.

- **Rust `implementations/<Type>` is an index, not a 12KB blob** (`mache-c777ef`).
  The node selected `impl_item` and emitted `{{.scope}}` — the entire impl
  block. Measured on ley-line's `rs/`: 43 such nodes holding **95,249 bytes**,
  the largest 12,670 on its own. A 12KB "construct" defeats construct-granular
  retrieval, since reading it costs more than reading most whole files, and it
  bought nothing: every method body inside is already captured individually
  under `functions/`. The index of which types have impls stays; the body goes.

- **`task build` now rebuilds when a preset schema changes**. `sources:` listed
  three of the four `//go:embed`ed assets, omitting `schema/presets/*.json`, so
  editing a shipped schema left a **stale binary** that silently projected with
  the old one — an edit that appears to do nothing. The Taskfile already carried
  a comment asking for this list to be kept in sync after `mache-46af85` hit the
  same failure with smell rules; it is now enforced by a test that fails when
  any embed is unlisted.

- **Engine `_file_level:` sentinels no longer leak into consumer-facing
  aggregations** (`mache-8f6abf`). `RefsMap()` feeds community detection,
  architecture layering and `mache pack`, and it returned the engine's
  file-level bookkeeping rows alongside real references. Those ids name no
  construct anyone can open or refactor, and they carry an absolute path, so
  they are not even portable.

  Measured on a schema-projected build of mache's own `cmd/`: 1,939 of 15,073
  reference rows were sentinels, and `mache pack` reported **1,026 unique
  reference tokens where only 629 were real** — 39% of its headline number was
  bookkeeping. They also crowded the top-refs list, displacing real module
  dependencies with sentinel-backed tokens.

  Worse, it depended on the producer: `leylinegraph` filtered them in SQL while
  `SQLiteGraph` and `MemoryStore` did not, so the same API returned different
  data depending on which backend wrote the `.db`. Filtering now happens once at
  the `RefsMap` boundary on every backend, and a token left empty by the removal
  is dropped rather than surviving as a real-looking node with no edges.

  The rows stay in `node_refs` — `dead_code` reads them directly and needs them.
  This is consumer-side only, exactly as scoped.

- **A skipped smell rule is no longer invisible** (`mache-ddf14b`). A rule whose
  required tables are absent skips rather than aborting the run — correct, since
  it cannot invent `_ast`. But it then reported zero findings, and zero findings
  is byte-identical to a rule that ran and found nothing: the ratchet printed
  `0 NEW`, the gate went green, and it had assessed strictly less than it
  claimed. A disabled linter, arrived at politely.

  The gate now states what it did not assess, on both the pass and fail paths:

  ```
  smell ratchet: 0 NEW finding(s) above baseline
    SKIPPED 5 of 14 rules — not assessed: duplicate_code (needs _ast); …
    DEGRADED this producer emits no _ast.node_hash, so the baseline is keyed by
             PATH: moving a file reads as new debt
  ```

  The second line is the compounding case: a backend without `_ast` loses
  hash-keyed baselines *and* drops rules at the same time, and reporting only
  one leaves the other unexplained. Observed live, that line is what accounts
  for four "NEW findings" that are really a keying mismatch.

  Baselines now record which rules could not run when they were written
  (`rules_skipped`), so losing a rule that contributed to the baseline fails
  with `COVERAGE REGRESSION` rather than passing green — the baseline's counts
  include that rule's findings, so "no new debt" is not a claim such a run can
  make. A baseline written before this records nothing; that is treated as
  unknown coverage, reported but not failed, so no existing repo breaks on
  upgrade. Regenerating restores the stronger check.

  SARIF gained the same signal via
  `runs[].invocations[].toolExecutionNotifications`, so code-scanning cannot
  show a green run for an analysis that never happened.

- **`god_file` and `fan_out_skew` thresholds are absolute, not corpus-relative**
  (`mache-ce0bcd`). Both fired at `n > 3 x the project mean`, which made every
  file's verdict a function of every *other* file — and inverted the incentive
  the rules exist to create. Measured on mache's own corpus: deleting the
  biggest god file, **splitting one into five (the canonical fix)**, or adding a
  well-factored 15-file package each lowered the mean, lowered the bar, and
  started failing the gate on three files the change never touched. The only
  action that behaved correctly was adding a *large* file. Three files sat 0.10
  definitions under the bar, and two new five-definition files anywhere in the
  repo flipped all three on.

  A relative bar also cannot be held steady by a committed ratchet baseline:
  every regeneration silently re-draws which files are grandfathered.

  Both rules now use an absolute `DefaultMinMetric` (30 and 35), calibrated to
  reproduce mache's existing findings **exactly** — 13 and 59, byte-identical
  sets — so no baseline regeneration is needed. Tune per project with
  `--min-metric` or a rules-dir override. This also retires two earlier patches
  that existed only to keep the mean honest (markdown spans, `mache-50e939`;
  vendored corpus, `mache-f41b43`) and a third defect nobody had caught:
  `fan_out_skew` computed its mean over 5,039 callers while reporting on only
  2,420, so test-code fan-out set the bar for production code.

- **The smell ratchet no longer launders debt through a file move**
  (`mache-dd45a3`). The committed baseline was keyed `(rule_id, source_id)`,
  and a path is not an identity: moving a file vacated its entry and re-filed
  every finding under a path with no allowance, so a pure `git mv` failed the
  gate on debt it did not add. Measured on a fixture — three grandfathered
  `dead_code` findings moved between directories produced six NEW findings.

  Baseline schema v2 keys construct-level findings on `_ast.node_hash`, the
  BLAKE3 merkle address of the node's content, which is path-independent by
  construction. The same move now produces zero new debt, while a genuinely
  new function in the moved file still fails on exactly that function.

  File-level rules (`god_file`, `long_file`) stay path-keyed deliberately: a
  file's hash covers its whole content, so any edit changes it, and keying
  them that way would drop grandfathering the moment anyone touched the file.

  **Migration is automatic and needs no action.** v1 baselines still load and
  still gate, path-keyed exactly as before; `task smells:baseline` writes v2.
  A migration that invalidated existing entries would have failed the gate on
  the first refactor after upgrading — the very bug being fixed.

  One direction does not work, and cannot be made to: a mache older than this
  release reading a v2 baseline. Unknown fields unmarshal to nothing, so it
  collapses hash-keyed entries onto their path and invents failures on
  grandfathered debt. Regenerate and upgrade together. Going forward a binary
  now refuses a baseline newer than it understands, with a message saying so,
  so the next schema bump cannot repeat this.

- **Nested source files retain registered address references**
  (`mache-498bc3`). Mache previously computed leyline's correct root-relative
  source ID and then reduced the address-ref lookup to a basename, so
  `mache build --schema go` populated `gomod:` only for root files and nested
  Terraform `mod:` / `env:` refs disappeared for the same reason. The exact
  `_source.id` now flows through the registry. Production-path regressions
  cover both nested Go and Terraform files; no ley-line-open change was needed.

- **Terraform address references now reach Mache's caller graph**
  (`mache-91beb0`). Mache pins the official ley-line-open `v0.18.2` binaries
  and their four platform SHA-256 digests. That release repairs the HCL
  extraction dispatcher, so `leyline parse` serializes `env:` variable and
  `mod:` module-source tokens into `node_refs` instead of producing a complete
  `_ast` with an empty reference table. The paired Apache-2.0 Go schema client
  is `v0.18.1`, matching the binary's unchanged public-schema handshake; wire
  major `1`, compatibility floor `v0.6.0`, and `merkle-ast-v2` lineage are
  unchanged. A real released-binary regression now proves those rows survive
  through `find_callers`.

- **The root listed itself as its own child, so a recursive browse never
  terminated** (`mache-77cf75`). ley-line writes a root node whose `id` and
  `parent_id` are both empty, and `NodesTableReader`'s root query matched it —
  `ListChildren("")` returned `""`, and listing that returned the root listing
  again. `ListChildStats` carried the identical query and the identical bug,
  which is worse than a duplicate: the two walks would have had to disagree for
  anyone to notice. Both now exclude the root row.

- **The `/health`/landing-page fallback told operators to fix root
  resolution with `?repo=<repo-url>`, which cannot work for a local
  checkout** (`mache-6ec106`). `?repo=` is a hosted-mode escape hatch that
  clones a remote HTTPS URL — it doesn't accept a local path, and `mache init` itself never registers a `?repo=` URL. The message now leads with
  the bare URL `mache init` actually writes and names the real recoveries:
  `mache init` (automatic, per-project) or `--path <dir>` (manual,
  single-project).

- **A daemon restart reloads the launchd job instead of kickstarting it — the
  kernel was SIGKILLing every new binary** (`mache-706d8f`). Caught live with a
  crash report: `SIGKILL (Code Signature Invalid)` / `CODESIGNING code 4 — "Launch Constraint Violation"`. launchd pins a job's code identity at
  bootstrap; mache is ad-hoc signed, so identity is effectively the CDHash and
  changes on **every** build, and `kickstart -k` after the binary is replaced
  relaunches it under the old pinned identity. The observed 10 s / 43 s / 112 s
  restart gaps were launchd throttle-looping the respawn, not a slow start.

  darwin start and restart are now a reload — bootout, bootstrap, kickstart —
  so launchd re-reads the replaced binary and re-pins its identity. Each detail
  verified live: bootout tolerates failure ("not loaded" is the state bootstrap
  wants), the trailing kickstart is required (`RunAtLoad` does not fire on
  bootstrap), and `stop` keeps plain SIGTERM (bootout without a following
  bootstrap would strand `mache daemon start`). Two earlier diagnoses are
  buried by name: Gatekeeper first-exec assessment (the "measurement"
  re-signed identical content — a cache hit) and SSE streams holding the drain
  hostage (restarting with a live stream held took 1 s).

- **`doctor` version-skew stops recommending the one command guaranteed to
  fail** (`mache-3ec977`). The check fired correctly and then printed
  `launchctl kickstart -k …` — which, because version skew *means* the binary
  was replaced, hit the launch-constraint SIGKILL above every single time. It
  now names `mache daemon restart`, which owns the correct bootout → bootstrap
  → kickstart → verify sequence and is platform-neutral where the raw
  `launchctl` line was darwin-only. The test asserts both halves, so the old
  advice cannot come back.

- **`doctor` no longer exits 1 on a healthy tree** (`mache-69dd78`). Project
  registration was reported as `fail` with "MCP tools here will fail to resolve
  a workspace root". That prediction is false for the client most people use:
  the daemon asks the connecting client for its workspace root over
  `roots/list` and only falls back to the `?project=` token when the client
  cannot answer. Registration is an optimization, not a prerequisite. Worse, a
  git worktree is its own absolute path, so the check fired **per branch** and
  sent people to run `mache init` in every worktree to silence a failure that
  was not happening — the diagnostic manufactured the chore it then reported.

- **`find_smells` says when it truncated the result** (`mache-2b1ea7`). Every
  rule query got `LIMIT <limit>` and the response then reported
  `Total: len(findings)` — the length of the *truncated* slice — so a caller
  could not tell "this repo has 200 findings" from "here are the first 200 of
  some larger number". Measured on mache's own 862-file tree at the default cap
  of 200: `cyclomatic_complexity` 3,980 → reported as 200 (20× under),
  `magic_int_in_comparison` 1,430 → 200, `duplicate_code` 340 → 200. The
  response gains a `truncated` field and the markdown report says so in its
  heading. The ratchet gate was never affected — `task smells` passes
  `--limit 100000` — so the baseline was captured against the full set.

- **Staleness detects deleted and renamed files** (`mache-6c9e1d`). The report
  counted only files whose mtime postdates the build. A deleted file is not in
  the walk at all, and a rename was doubly invisible because `mv` preserves
  mtimes. Both leave the index serving nodes for code that no longer exists —
  the worse half of drift, reported as fresh. Detection is exact rather than
  heuristic: the `.db` records every file it indexed (`nodes.source_file`), so
  indexed-but-missing-on-disk is a fact. `BuiltAt` now also prefers the
  producer's own `_meta.parse_time` over the db file's mtime, so a copied or
  transported `.db` keeps its true build time.

- **`find_callees` returns something on a leyline projection** (`mache-cb8fb9`).
  It returned nothing for *every* construct on mache's primary backend. The
  reported cause — leyline's `nodes` table has no `props` column, disabling the
  scoped extractor — was real but incomplete: the fallback then looked for a
  child node named `source` before consulting `node_refs`, and a leyline
  construct's children are parse-tree nodes (`block`, `identifier`,
  `parameter_list`). No `source` leaf exists, so it returned nil **before**
  reaching the fallback that would have answered. It now reads the container
  edge leyline already writes at parse time — `node_refs.container_node_id` is
  the enclosing definition — so nothing is derived that the producer had not
  already computed.

  The same change serializes project-registry writes. The registry is a
  read-modify-write over one JSON file and session resolution runs concurrently
  in a shared daemon: measured at 50 goroutines registering 50 distinct roots,
  **1–3 survived** — a 94–98% silent loss, worst under exactly the burst the
  feature targets. Fixed with two locks, because there are two writers: a mutex
  for goroutines in one daemon and an flock because `mache init`,
  `serve --http` and every `serve --stdio` subprocess are separate processes
  sharing `~/.mache/projects.json`. The lock lives on a dedicated `.lock` file,
  since `writeFileAtomic` replaces the registry by rename and a lock held on it
  would end up on an unlinked inode.

- **The shared arena is invalidated when the spawn configuration changes**
  (`mache-e3e19f`). mache served every project from one fixed `~/.mache` arena,
  so a second project hit leyline's warm-start refusal and daemon-backed
  features quietly went dark. The same change makes capability forwarding
  provable: `lazyGraph` never forwarded `DBPath`, so serve-mode `find_callers`
  lost its `_lsp_refs` supplement and MCP `find_smells` read a smaller ref set
  than the CLI that generates the baseline. All ten opt-in interfaces are now
  compile-time assertions.

- **Pin drift is reported where daemons are actually adopted** (`mache-233902`).
  `warnOnPinDrift` existed and was correct; it was wired to a single caller
  (`cmd/serve.go`) while adoption happens in `DiscoverOrStart`, which
  `validate.go`, `trigger.go`, `serve_lsp.go` and two serve handlers all reach.
  The write-back path validated source against an adopted grammar with no
  warning at all. The probe moves to the adoption point behind a `sync.Once`,
  because `DiscoverOrStart` is called per operation and an unguarded probe
  would add a socket round-trip to every call.

- **Flamegraph failures fail, instead of rendering reassurance**
  (`mache-77e389`). The task discarded both stderr streams and treated an empty
  result as proof of a specific benign cause — it wrote an SVG saying the tool
  was "too fast for the 100 Hz sampler". A corrupt profile, a bad flag or a
  missing `stackcollapse` therefore produced an artifact affirmatively telling
  the reader nothing was wrong, while the task exited 0 and `INDEX.md` linked
  it. The whole point of the artifact is to be evidence, and that failure mode
  manufactured reassuring evidence out of a failure. The discriminator is now
  the tool's exit status, not the emptiness of its output — measured on
  go1.26.2: a corrupt profile exits 2 with `unrecognized profile format`, while
  a valid profile holding zero samples exits 0. A failed render leaves **no**
  artifact, so nothing can link to a file claiming success.

- **Releases are created as a draft, populated, then published**
  (`mache-9ba2ed`). `release.yml` used `softprops/action-gh-release` without
  `draft: true`, which creates and publishes the release *before* uploading any
  asset. That is merely untidy today and becomes unrecoverable the moment tag
  protection is enabled: an immutable release rejects new assets and refuses to
  change state, and the protected tag cannot be recut — leaving a published,
  permanently empty release. Not hypothetical; signet lost v0.3.0-rc.3 exactly
  this way. Draft-then-publish is right regardless: a partial upload failure
  leaves an unpublished draft rather than a half-populated release, and
  publication becomes a deliberate act instead of a side effect of ordering.

## [v0.21.1] — 2026-08-03

### Fixed

- **`find-smells` re-materialized its canonical setup once per rule instead
  of once per invocation, dominating runtime on large repos.**
  `ensureCanonicalViews` builds `v_test_nodes` / `v_doc_refs` as real
  `CREATE TEMP TABLE ... AS SELECT`, not lazy views, specifically so their
  cost is paid once per `find-smells` invocation — but it ran from inside
  `runSmellRule`, which both the CLI's `--rule '*'` loop and the MCP digest
  builder called once *per matched rule*, silently re-paying the full
  materialization cost 9-14x per run. Measured as a 5-8x regression in a
  downstream repo's CI after adopting this find-smells action version (27
  prior successful runs at 49-205s vs. 4 successful runs at 466-521s after);
  reproduced locally (81s → 13.8s for one `--rule '*' --tags=gate` run on a
  971MB leyline `.db`, SARIF output verified byte-identical before/after).
  Setup now runs once via `ensureSmellQueryContext`, called before both
  multi-rule loops; the single-rule-per-call MCP `find_smells` handler is
  unaffected. (`mache-808b0b`)

## [v0.21.0] — 2026-07-31

### Added

- **`mache install` / `mache uninstall` — provisioning that ships inside the
  binary.** Until now provisioning lived only in the Taskfile, so it required a
  repo checkout: a user who installed from a release asset or a package manager
  had a binary that could not provision its own REQUIRED backend. leyline has
  been mache's sole parser since ADR-0012 step 4, so that gap is the difference
  between an installed mache and a working one. `mache install` copies the
  running binary into a bin directory (default `~/.local/bin`, the same place
  `task install` uses) and provisions the exact pinned ley-line-open release
  through `leyline.EnsureCachedBinary`, which SHA-verifies the download and
  writes only the version-namespaced cache path — the unversioned
  `~/.mache/bin/leyline` stays never-written (`mache-0acdf6`), and leyline is
  never placed on PATH by copy, symlink or shim, since that recreates the
  "which version does bare `leyline` mean" question the pin exists to answer.
  Your shell rc is not touched: the `export PATH=…` line is printed, and
  `--update-rc` is an explicit opt-in that writes one idempotent marked block
  `uninstall --update-rc` can remove again. Both commands refuse a
  Homebrew-managed mache rather than fighting brew's manifest — the exact
  shadowing that cost an afternoon in `mache-6ec106`. `--dry-run` reports every
  change without making one. (`mache-19326d`)

- **`task install:verify` — an install gate that verifies a real installation
  instead of assuming one.** Every other gate in this repo exercises the source
  tree; nothing checked an artifact a user could actually have (`mache-4d7f2c`).
  The new target drives an *installed binary* by fork/exec and MCP-over-the-wire
  and asserts on content, not exit codes: the leyline the binary resolves is the
  pin — proven against a deliberately stale leyline planted first on PATH, the
  measured `mache-19326d` skew; the version it reports is one this tree could
  have produced, down to the built commit being an ancestor of HEAD; and
  `find_definition` / `get_overview` / `list_directory` / `find_smells` return
  the *expected values* for a fixture the binary projects itself. Runnable
  locally, wired into `task check`, `task ci` and a CI job that invokes the same
  target. `task install:verify:docker` adds the clean-HOME leg — no `~/.mache`,
  no checkout, no Taskfile — against the published image, which is
  `mache-19326d`'s acceptance criterion and the one condition a dev box cannot
  honestly simulate; it also pins the image's `serve`-baked `ENTRYPOINT`, so
  `docker run IMAGE version` silently booting a server (`mache-504adc`) is a
  stated expectation rather than a surprise. The docker leg skips when no daemon
  or image is reachable, so it never reddens CI on a box without docker; set
  `MACHE_VERIFY_REQUIRE_DOCKER=1` to make those skips failures.
  (`mache-19326d`, `mache-4d7f2c`, `mache-504adc`)

- **`mache leyline path` and `mache leyline exec` — invoke the pinned leyline
  without depending on PATH.** mache resolves leyline through one pin-checked
  chokepoint and caches it version-namespaced under `~/.mache/bin`, which is not
  on PATH. A human or agent typing bare `leyline` got none of that. Measured on
  a machine that had run `task install`: `~/.local/bin/leyline` reported 0.10.3
  while the pin was v0.13.0, so `leyline cdc enable --db x.db` ran a 0.10.3
  parser against a `.db` mache built with 0.13.0 — invisible, since both
  binaries are named `leyline` and neither announces the mismatch. `mache leyline path` prints the resolved absolute path and nothing else
  (`$(mache leyline path) cdc enable --db x.db`); `mache leyline exec -- <args>`
  proxies straight through, forwarding args, stdio and exit status. Neither
  mutates PATH, shell rc, or the unversioned `~/.mache/bin/leyline` path, which
  stays never-written (`mache-0acdf6`). (`mache-19326d`)

- **Doc-vs-CLI drift gate.** Every `mache …` invocation in a shell block of
  `README.md`, `GETTING-STARTED.md`, `examples/README.md` and `docs/*.md` is now
  resolved against the live cobra command tree: the subcommand must exist, its
  flags must exist on the command they are attached to, and the positional count
  must satisfy that command's `cobra.Args`. Documented `docker run` lines are
  checked against the real `ENTRYPOINT`/`CMD` of the image they name, since args
  append to ENTRYPOINT and replace CMD. Ground truth is `rootCmd.Commands()`,
  pflag's registry, `apko.yaml` and `Dockerfile.release` — no hardcoded command
  list and no scrape of `--help`. Same shape as the existing README-vs-registry
  and image-tag-vs-buildinfo pins. It proves a documented command parses, not
  that it succeeds. (`mache-d55457`, `mache-504adc`)

- **`mache daemon restart` — re-exec the supervised daemon so a new binary is
  actually served.** Replacing the binary on disk does not restart a supervisor
  that is already running: it keeps serving the inode it exec'd. Measured right
  after the v0.20.0 release — the installed binary reported `0.20.0` while the
  daemon on `localhost:7532` answered `initialize` as `0.19.0-10-g1c3d812`, so
  every MCP session was served pre-release code (including the P0 construct
  loss that release fixed) with nothing reporting the skew. Now invoked
  automatically by both install paths (`mache install` and `task install`), and
  available on its own for anyone who replaced the binary another way.

  It is **restart-if-running, never start**. `launchctl kickstart` is a start
  verb — `man launchctl`: "run the specified service immediately, regardless of
  its configured launch conditions" — and `-k` only adds kill-first when an
  instance is already up, so the darwin path is gated on the job actually
  reporting `state = running`. Installing a binary must not conjure a daemon on
  a machine whose owner never ran `mache init --global`; that decision belongs
  to `init`. Linux needs no equivalent guard: `systemctl try-restart` is
  restart-only by contract. (`mache-e418ce`)

### Fixed

- **Four documented invocations that do not exist.** `examples/README.md`
  documented `mache mount <source> --schema <s> <mnt>`; there is no `mount`
  subcommand — mounting is the root command, so the source belongs in `--data`
  and the mountpoint is the single positional (`mache-d55457`).
  `GETTING-STARTED.md` documented `mache serve --schema … -d ./src`, but `serve`
  has no `-d`; the source is its positional. `docs/README.md` referred to
  `mache push` / `mache pull` rather than `mache cache push` / `mache cache pull`. `README.md` referred to a `mache mount` subcommand in prose twice.
  All four were found by the new gate.

- **The published image had no documented invocation.** `ghcr.io/agentic-research/mache`
  bakes `serve` into its `ENTRYPOINT`, so `docker run IMAGE serve --stdio …`
  expands to `mache serve serve …` and fails with `accepts at most 1 arg(s), received 2`. The README now shows the correct form for it, verified by running
  it against the real published image. The nearby distroless `mache:<version>`
  line was already correct — that image (built by `task image` from `apko.yaml`)
  has a bare `mache` entrypoint, and the two must not be conflated.
  (`mache-504adc`)

- **`.mcp.json` registered the transport the README says never to register.**
  The checked-in Claude Code template at the repo root declared
  `"type": "stdio"` with `args: ["serve", "--stdio", "."]`, while README.md
  states — citing ADR-0022 — that HTTP is canonical and `--stdio` "is never
  registered for editor use". `.mcp.json` **is** an editor registration, so the
  one artifact a new user consumes contradicted the guidance three lines into
  the README. It predates the transport canonicalization (`mache-60dc86`) and
  was never updated. The replacement is not hand-authored: it is byte-identical
  to what `mache init` itself writes via `httpServerEntry()`, so the template
  and the generated registration now agree by construction. `mache serve --stdio` remains supported for CI and sandbox use.

- **`task build` skipped rebuilds after a rebase, then told you to run it.**
  The build injects `GIT_COMMIT`/`GIT_VERSION` through ldflags — real build
  inputs that no `sources:` pattern can express, since a rebase or
  `commit --amend` changes the embedded stamp while every listed file stays
  byte-identical. Task reported "up to date" and left a binary stamped with a
  commit the tree could no longer reach, which `install:verify` then correctly
  diagnosed while prescribing `task build` — a no-op in exactly that situation.
  Now gated on a `status:` check comparing the binary's embedded commit to
  HEAD. Same class as `mache-46af85` (go:embed assets missing from `sources:`),
  one input further out: there the input was a file, here it is the git
  position itself.

- **The sheaf e2e tests leaked a daemon per run.** `leyline daemon` spawns
  `mache serve --control` as a child, and the tests signalled only the direct
  process, orphaning the grandchild — 84 had accumulated on one machine (~1.1 GB
  resident) and each `go test -run Sheaf` added two more. They share
  `~/.mache/default.arena`, a documented source of smell-count jitter, so a
  leaked daemon silently perturbs later gate results. Fixed with the existing
  `setProcessGroup`/`signalProcessGroup` seam, and the structural gate that was
  written for this class (`mache-823d91`) now scans the package's test files
  rather than `socket.go` alone — it had been unable to see the sites where the
  leak actually recurred. (`mache-e797ce`)

## [v0.20.0] — 2026-07-30

### ⚠️ Action required before upgrading

- **Rebuild any persisted `.db` built before ley-line-open v0.11.0.** Do not
  reuse it. mache now pins leyline v0.13.0, and v0.11.0 raised
  `IR_SCHEMA_VERSION` from `merkle-ast-v1` to `merkle-ast-v2` — giving
  `function_signature_item` the `canonical_kind` it lacked rewrote every Rust
  trait signature's `node_hash`, because the preimage hashes
  `canonical_kind(raw).unwrap_or(raw)`.

  **Sources are byte-identical across that change**, so nothing mache has can
  detect it: cache lockfiles hash raw source bytes and the parse skip is
  mtime+size. A `.db` built by a pre-0.11 leyline and served afterwards carries
  v1 addresses while the binary computes v2, silently. Most paths write a fresh
  temp `.db` per parse, so the exposed case is specifically
  `mache build -o x.db` followed later by `mache serve x.db`
  (`mache-438104`).

  `.db` files now record which leyline produced them — `_mache_meta` carries
  `leyline_pin`, `leyline_version`, and `leyline_source` — so this is
  answerable from the artifact rather than by inference.

  The later bumps in this release do **not** add a second rebuild trigger:
  v0.11.3 → v0.12.1 → v0.13.0 were each verified by measurement to hold
  `ir_schema_version` at `merkle-ast-v2` and `extraction_epoch` at `4`. Only
  `injection_epoch` moves (v0.13.0's markdown inline grammar), which is
  correctly scoped and forces no re-parse. The v0.11.0 boundary above is the
  only one in this release that invalidates a persisted `.db`.

### Fixed

- **Constructs were silently dropped on name collision** (`mache-c725e9`, P0).
  Two constructs whose schema name rendered the same string took the same node
  ID, and the last write won; the earlier ones vanished with no error and no
  diagnostic. On ley-line-open's Rust workspace **3,597 of 4,137 functions
  reached the projection — 540 lost**. On mache's own source, 1 of 10
  `func init()` in `cmd/` survived, and `cmd/mount.go`'s init — the one
  registering `--schema`/`--data`/`--control` — was absent from mache's own
  graph entirely.

  The dedup guard existed but was unreachable: it gated on
  `store.GetNode(id).Children`, and `SQLiteWriter.GetNode` never populates
  `Children`. It was live on `MemoryStore` and dead on the build path. Claimed
  IDs are now tracked in the engine rather than read back from a store, so
  collision detection no longer depends on which backend is written to.
  Post-fix the projection returns **4,137 — exactly the `_ast` ground truth**.

- **`nodes.record` was declared `JSON`, which gives it NUMERIC affinity**
  (`mache-4b8a42`). SQLite picks affinity by substring-matching the declared
  type; `JSON` matches none, so it fell through to NUMERIC and rewrote any
  text that parses as a number (`'007'` → `7`, `'1.10'` → `1.1`). Ingest was
  immune by accident — it binds `[]byte`, and BLOBs bypass the conversion —
  but write-back through the mount binds a string and did not.

- **Rust test code was judged as production API** (`mache-c7d56d`). Go states
  test-ness in the file name; Rust states it in an attribute and colocates it
  in the production file, so no path predicate can see it. On ley-line-open/rs,
  46% of files carry `#[cfg(test)]`. `fan_out_skew` dropped 176 → 86 findings
  (51% were test helpers, which legitimately call many things to build
  fixtures) and `duplicate_definitions` 654 → 414.

- **Rust dead-code findings from Cargo layout** (`mache-8ecfd7`). `tests/`,
  `benches/`, and `examples/` are separate crates whose entry points the
  harness invokes; every function in them read as dead. 2,524 → 1,986.

- **Children were discarded on the build path when re-fetching a node**
  (`mache-e3d9bb`). `processNode` re-read a node to "preserve Children +
  Properties", but those have different contracts: `Properties` round-trips
  through the `props` column on every store, `Children` does not round-trip
  through `GetNode` on any SQLite-backed one. The line dropped children the
  recursion had just added — on the build path only, since `MemoryStore`
  returns the live node and answers correctly.

  Children now have **one accessor**. `ListChildren` is correct on every
  backend: `SQLiteWriter` implements it against `parent_id` (its previous
  `return nil, nil // Not used during ingest` read like a constraint and was
  not one — rows are readable inside their own open transaction), and
  `bufferingTarget` unions the file nodes it defers for the later swap. No
  production code reads `GetNode().Children` any more.

  This also normalised the **error contract**, which the field disagreement was
  masking: `MemoryStore.ListChildren` returns `ErrNotFound` for a missing node
  while `SQLiteWriter` returns an empty set, so the backends disagreed about
  whether *asking* is an error, not just about the answer.

- **`mache serve`'s auto-leyline log described a path that no longer exists**
  (`mache-6dda39`). It claimed the fallback used `SitterWalker`, removed in
  v0.18.0, and pointed at `MACHE_NO_LEYLINE=1` as "the in-process watcher path"
  without saying that path now needs `leyline` to pre-parse — while the same
  flag disables downloading it. The message states the precondition and names
  the pinned version.

- **`fan_out_skew`'s corpus-wide mean was diluted by markdown refs**
  (`mache-50e939`). ley-line-open v0.13.0's markdown backtick fix
  (`ley-line-open-ea1e42`) gives code spans real `node_refs` rows, but a
  doc citation has no enclosing function — `container_node_id` is NULL,
  so `referrer_node_id` falls back to the span's own unique node_id and
  each becomes a singleton fan-out-1 referrer group. Measured on mache's
  own repo: the mean dropped 9.79 → 5.08 once markdown refs existed,
  lowering the 3× threshold for every real function and producing ~300
  false positives that reflected a diluted mean, not a complexity change.
  Fixed by scoping the mean to referrer_node_ids that resolve to a real
  `nodes` row (markdown code spans never get one) rather than every raw
  `v_refs` referrer.

### Changed

- **`nodes.record` is now TEXT in every writer, and holds TEXT.** Both the
  declared type and the bound value changed. Ingest previously bound `[]byte`
  (stored BLOB) while write-back bound a string (stored TEXT), and SQLite never
  considers a BLOB equal to a TEXT value — so `WHERE record = ?` matched only
  nodes that had been written back and silently missed every ingested one
  (`mache-6bed54`). **`typeof(record)` flips `blob` → `text` for existing
  ingested rows**; content bytes are unchanged, and anything diffing `.db`
  files bytewise or asserting on `typeof` will see it.

- **The leyline binary cache is namespaced by pinned version**
  (`mache-0acdf6`). It was one unversioned path, so every mache build on a
  machine treated that file as its own and they overwrote each other — observed
  going v0.10.4 → v0.10.2 → v0.10.4 within a single session while different
  builds ran. Since LLO ships `_ast` schema changes in patch releases, the
  graph shape silently depended on which mache last touched the cache.
  `~/.mache/bin/leyline-v0.11.3` and `-v0.10.3` now coexist.

- **Node properties moved to a dedicated `props` column** (`mache-90b89b`).
  `Node.Properties` was `map[string][]byte`, and `encoding/json` renders
  `[]byte` as base64 — so a projection stored
  `{"imports":"eyJmbXQiOiJmbXQifQ==","lang":"Z28="}` where it meant
  `{"imports":{"fmt":"fmt"},"lang":"go"}`, double-encoding `imports` (already
  JSON) and inflating the record 2.3x. The costly part was not the size but
  that `json_extract(record,'$.lang')` returned `Z28=`, putting `lang`/`pkg`/
  `imports` out of reach of every SQL consumer and smell rule. They are now
  real nested JSON in their own column: `json_extract(props,'$.lang')` returns
  `go`, and nested fields like `$.imports.fmt` resolve.

- **`record` means two things instead of three.** It held a source data record
  *or* inline rendered content *or* serialized properties; the third is gone.
  The `CASE WHEN kind = NodeKindDir` guard in `NodesTableReader` is deleted —
  it existed only to stop a `GetNode` shipping a file's whole body, and `props`
  never holds content, so the separation is structural now.

- **`Node.Properties` is `map[string]json.RawMessage`.** Access it through
  `PropString`/`PropRaw` and their setters, re-exported from the public `graph`
  package for external consumers.

- **Node properties moved to a dedicated `props` column** (`mache-90b89b`).
  `Node.Properties` was `map[string][]byte`, and `encoding/json` renders
  `[]byte` as base64 — so a projection stored
  `{"imports":"eyJmbXQiOiJmbXQifQ==","lang":"Z28="}` where it meant
  `{"imports":{"fmt":"fmt"},"lang":"go"}`, double-encoding `imports` (already
  JSON) and inflating the record 2.3x. The costly part was not the size but
  that `json_extract(record,'$.lang')` returned `Z28=`, putting `lang`/`pkg`/
  `imports` out of reach of every SQL consumer and smell rule. They are now
  real nested JSON in their own column: `json_extract(props,'$.lang')` returns
  `go`, and nested fields like `$.imports.fmt` resolve.

- **`record` means two things instead of three.** It held a source data record
  *or* inline rendered content *or* serialized properties; the third is gone.
  The `CASE WHEN kind = NodeKindDir` guard in `NodesTableReader` is deleted —
  it existed only to stop a `GetNode` shipping a file's whole body, and `props`
  never holds content, so the separation is structural now.

- **`Node.Properties` is `map[string]json.RawMessage`.** Access it through
  `PropString`/`PropRaw` and their setters, re-exported from the public `graph`
  package for external consumers.

- **leyline pin: v0.12.1 → v0.13.0** (`mache-438104`). Verified by
  measurement, not release notes: `_meta.ir_schema_version` and
  `extraction_epoch` unchanged (`merkle-ast-v2`, `4`); only
  `injection_epoch` shifted, correctly scoped to markdown's inline grammar
  now running where it didn't before. **No `.db` rebuild required for this
  bump.**

### Added

- **The LLO data-plane boundary is enforced** (`mache-e64f36`). mache is the
  control plane — smell rules, queries, code intelligence, the MCP surface —
  and ley-line-open is the data plane. A ratchet test fails when a file outside
  a written allowlist writes an LLO-owned table, so "mache does not do
  data-plane work" is checkable rather than folklore. Three files are
  allowlisted with reasons; the set may only shrink.

- **`TAG=vX.Y.Z task leyline:pin-bump`** rewrites the four platform SHA-256
  digests, the pinned version, the pin test, and `server.json`'s
  `minimum-version` in one step, and fails closed if a release does not carry
  all four platform assets. It deliberately refuses to write the doc block or
  decide the lineage question.

- **`drift_doc_dead_symbol_reference` is real** (`mache-eb2bf3`), replacing
  the `WHERE 1=0` placeholder now that ley-line-open v0.13.0 gives
  markdown backtick spans `node_refs` rows. Scoped to Rust paths
  (`token LIKE '%::%'`) for v1 — Go has no `::` syntax, sidestepping the
  open `ley-line-open-651909` (Go package-level consts emit no defs)
  entirely rather than false-positiving on it. Two known false-positive
  classes are documented on the rule rather than filtered with a fragile
  allowlist: external-library citations, and Rust enum-variant/struct-field
  access (extraction doesn't index those as defs). Not tagged `gate`:
  advisory only.

### Removed

- **Reading node properties out of `record`.** A `.db` written by mache before
  this change is refused on open with an error naming `mache build` as the fix.
  Files produced by `leyline parse` are unaffected: they never carried
  properties, and refusing them would break mache's primary input.

## [v0.19.0] — 2026-07-22

### Changed

- **`server.json` now describes tiers, not an optional dependency.** The
  `_meta…/tools` block split tools into `standalone` (15) vs
  `requires-ley-line-open` (3) — but nothing has been standalone since v0.18.0
  made `leyline parse` the sole source parser. Tools are now grouped by the
  ley-line-open artifact they need: `base` (14), `lsp` (2), `embeddings` (1),
  `any` (1). `optional-deps` becomes `required-deps`, and its version floor is
  now **derived** from the pin mache actually verifies (`leyline.BinaryVersion`)
  instead of a separately-maintained string that had drifted to `0.4.5` against
  a `v0.8.0` pin. Consumers reading the `_meta` block should expect the new keys.
- **`task image` tags from `internal/buildinfo/version.txt`.** It hardcoded
  `mache:0.8.0` — ten releases stale — so `task image` produced a
  wrongly-tagged artifact and the documented `docker run` line referenced an
  image that was never published.

### Fixed

- **Node `Properties` survive to serve time.** `SQLiteWriter` persists a dir
  node's `Properties` (`lang` / `pkg` / `imports`) into the nodes-table
  `record` column, and the build-time reader restored them — but
  `NodesTableReader.GetNode` (the **serve** path) never selected `record`, so
  every construct read from a `.db` silently lost them. Qualified-callee
  resolution had been papering over this with a regex that scraped Go `import`
  statements out of context text. The `record` fetch is guarded SQL-side
  (`CASE WHEN kind = dir`) so file-node content is never shipped just to answer
  a `GetNode`.
- **Phantom `json_extract` columns in the scan query.** Field paths were pulled
  from name templates with a regex over the raw string, so a literal dot in
  surrounding text (`report.txt {{.id}}`) produced a bogus `$.txt` column that
  always resolved NULL. Templates are now parsed and only genuine field
  references are collected.
- **Dot imports are no longer mis-resolved.** The deleted import regex could not
  capture `.` in its alias group, so `. "os"` silently degraded into a normal
  `os` import.

### Internal

- Regex removed from every place it was doing heuristical matching: the two
  leyline test helpers now call the production `leyline.ResolveBinary`, and two
  production regexes were replaced with structural matching (a digit check for
  ISO date prefixes; `text/template` parsing for field references). The two that
  remain are justified in place — one compiles a regex supplied by the schema
  author in a tree-sitter `#match?` predicate (the regex *is* the contract).
  A `go/ast`-based ratchet fails any new `regexp` import that lacks a reason.
- New repo invariants, all auto-running under `task test` → `task ci` →
  pre-push: dependency usage-surface analysis (fails on a new minimal-surface
  dependency without a justification; `task deps:surface` prints the report),
  README-vs-registry tool-matrix pinning, and image-tag-vs-buildinfo pinning.
- **`.golangci.yml` is now committed.** `task lint` previously ran on whatever
  the installed golangci-lint defaulted to. The set is pinned explicitly and
  gains `bodyclose`, `misspell`, `unconvert`, `wastedassign`, `copyloopvar`.
- `task fmt` now also formats changed markdown, so the pre-commit `mdformat`
  hook stops rewriting files out from under a commit.

### Removed

- **Dead `leyline_fs` CGO FFI surface** (`internal/leyline/client.go`,
  `internal/leyline/doc.go`). It was gated behind the `//go:build leyline` tag,
  compiled by no build/CI/task, referenced by nothing, and hardcoded a cgo path
  into the **private** `ley-line` repo (`../../../ley-line/rs/crates/fs/…`) — a
  path that no longer exists there (the `fs` crate now lives in public
  ley-line-open at `rs/ll-open/fs/`, which publishes `libleyline_fs`). This was
  the last reference to the private ley-line repo in mache and completes
  ADR-0006 Thread 4 ("delete `internal/leyline/client.go`"). mache consumes
  leyline purely as a subprocess/daemon over its UDS socket; the release binary
  was already pure-Go and pulled zero symbols from `libleyline_fs`, so there is
  no behavior change. Docs (README / ARCHITECTURE / ROADMAP), `release.yml`, and
  `melange.yaml` comments that described the FFI as a "kept dev-only surface"
  are updated accordingly.

## [v0.18.0] — 2026-07-21

The CGO-removal wave, part two — and the end of it: the in-process tree-sitter
backend is gone, ley-line is the sole source parser, and the released binaries
are built `CGO_ENABLED=0`. Removing the in-process projector exposed an
O(nodes²) blowup in the pure-Go `ASTWalker` and a silently-dead `find_callees`
on the serve path; both are fixed and verified here.

### Changed

- **Pure Go — in-process CGO tree-sitter removed** (ADR-0012 step 4). Every
  source path (`build` / `serve` / `mount` / `infer` / testfixtures) routes
  through `leyline parse` → `_ast` → the pure-Go `ASTWalker`. `SitterWalker`,
  `sitter_flatten`, the 28 vendored grammar bindings and the `go-tree-sitter`
  dependency are deleted (−428K lines of generated `parser.c` alone), and the
  release builds `CGO_ENABLED=0`. The pinned leyline parses 27 of 28 registry
  languages (all but cue, which has no compatible grammar crate); a schema
  coverage guard reports the gap loudly. The `leyline_fs` FFI stays behind its
  separate `//go:build leyline` tag. (`mache-37ae8b`, #533)

### Fixed

- **O(nodes²) projection blowup → O(nodes)** — porting SitterWalker's in-memory
  tree walk to per-node SQL made every child lookup re-scan all same-kind nodes
  in the file, so a whole-repo projection took >3 min (and hung ~20 min in
  testfixtures). Fixed with a per-file in-memory node index, once-per-file
  call/ref extraction, and build-only read tuning (mmap). **cmd/ 4m22s → 3.1s
  (~78×); whole repo >3 min → ~10s**, with output proven byte-identical to the
  pre-fix baseline (0 differing rows across `nodes`/`node_refs`/`node_defs`).
  (`mache-4f3840`)
- **`find_callees` silently returned nothing on serve/mount** — the call
  extractor fed the *graph node id* into `_ast` as `source_id`, matching zero
  rows every time; test coverage hid it behind a regex stand-in. Restored via a
  scoped+qualified `_ast` query, with the construct's `_ast` scope persisted at
  projection time, plus a `node_refs` fallback so it also works on a
  schema-built `.db` served without an `_ast` table. (`mache-fd9982`,
  `mache-6fbaf1`)
- **Read-connection tuning no longer mutates served databases** — the
  single-connection + `locking_mode=EXCLUSIVE` tuning is scoped to the one-shot
  build that owns its temp db; it previously clobbered the served graph's pool
  and held a process-lifetime file lock. (`mache-010123`)
- **Whole-file extraction surfaces DB errors instead of caching partials** — a
  transient failure could permanently empty a file's callees/refs with no
  signal. (`mache-015f5c`, `mache-6ff371`)
- **ASTWalker caches invalidated on re-ingest**, and the unsynchronized
  `childSeen` map is now mutex-guarded against concurrent `ReIngestFile`.
  (`mache-018eee`, `mache-024e9c`, `mache-706757`)

### Internal

- CI provisions the pinned leyline before tests, so the sole-parser projection
  tests run instead of silently skipping. (`mache-01c467`)
- Whole-repo E2E fixtures retiered out of the `-race` unit run (they blew the
  20-minute budget under the race detector) and run non-race in the integration
  workflow. (`mache-4f3840`)
- `modernc.org/sqlite` 1.53.0 → 1.54.0. (#532)

## [v0.17.0] — 2026-07-14

The CGO-removal wave, part one: the structural smell gate runs entirely on the
leyline `_ast` projection, schema builds and FCA inference no longer need the
in-process tree-sitter backend, and the leyline binary pin is exact.

### Changed

- **Exact leyline pin (correctness fix)** — `leylineVersionMatchesPin` now
  requires exact `major.minor.patch`. Previously the patch floated, so a stale
  PATH leyline (e.g. 0.7.3) satisfied the v0.7.5 pin and silently produced dbs
  missing `container_node_id`/`canonical_kind`, zeroing `fan_out_skew`/
  `untested_function` locally while CI saw them. LLO patch releases can change
  the emitted `_ast` schema, so the patch does not float. (`mache-608a3c`, #523)
- **Single leyline smell gate** — `task smells` builds the tracked tree via the
  pinned leyline and runs all `gate`-tagged rules against one unified
  `docs/smell-baseline.json`; the pure-Go tree-sitter gate and
  `smell-baseline-ast.json` are retired. `untested_function` ported to the
  leyline projection (caller resolution via `container_node_id`, Go-convention
  scope, fixture-corpus exclusion; 757→8 on mache) and `dead_code` excludes
  `testdata/`/`test_data/` corpus (321→16). (`mache-608a3c`/`mache-ba24f3`, #523)
- **`--schema` works on the leyline backend** — `mache build --schema X`
  projects via the pure-Go Engine+ASTWalker over the leyline parse (parity-gate
  proven byte-identical to the in-process projection). A coverage guard makes
  unparseable schema languages LOUD: hard error on `--backend=leyline` (naming
  the language and the tree-sitter escape hatch), warning on auto — including
  preset refs like `--schema sql`. (`mache-73b885`, #524)
- **FCA inference from `_ast`** — `mache infer` and mount `--infer` leyline-parse
  once and infer per language from the `_ast` tables (`FlattenASTDB`/
  `InferFromASTDB`); `sitter.NewParser` is gone from both paths. Record and
  topology parity with the tree-sitter path is test-pinned. (`mache-73b885`, #524)
- **README repositioned** — mache is a schema-driven engine that projects
  structured data into a navigable graph; code intelligence is the flagship
  application. Tool count corrected to eighteen. (`mache-fe558b`, #521)

### Added

- **`examples/smell-rules/` starter kit** — copyable rules + a newcomer README
  covering the rule JSON shape, builtin/overlay composition, baseline bootstrap,
  a complete workflow snippet, and the ratchet model. (`mache-fe3a4a`, #522)
- `TestFindSmellsAction_TaskfileParity` pins the composite-action ↔ Taskfile
  gate contract, including the deliberate divergences that reconverge when the
  action's default `mache-version` bumps to this release. (`mache-fe3a4a`/#522,
  `mache-608a3c`/#523)

### Fixed

- **Composite action `schema` input was silently ignored** on ≥ v0.13.0 — the
  auto backend prefers leyline, which (pre-#524) did not honor build-time
  schemas. The action forces `--backend tree-sitter` when `schema` is set;
  with this release's schema-on-leyline that forcing becomes unnecessary and
  is removed in the action reconvergence follow-up. (`mache-fe3a4a`, #522)

## [v0.16.2] — 2026-07-08

`server.json`'s OCI package now follows the ADR-0041 ecosystem contract; this
release also ships deterministic community detection and watcher-driven sheaf
cache invalidation.

### Changed

- **`server.json` `packages[].oci` → ADR-0041 canonical form** — `identifier` is
  the tagless image name (`ghcr.io/agentic-research/mache`) with `version` = the
  git tag (`v0.16.2`). cloister's resolver resolves tag→digest and pins
  `identifier@digest`. Supersedes v0.16.1's tag-in-identifier shape, which
  ADR-0041 rejected. (`mache-39e443`)

### Added

- **Deterministic community detection** — connected-components post-split, O(E)
  modularity, and sorted tie-breaks, so `get_communities` returns identical
  partitions run-to-run (the sheaf cache key is now stable). (`mache-e1fa1f`,
  `mache-ff7e31`)
- **Watcher-driven sheaf invalidation** — mache consumes LLO v0.6+'s
  `daemon.sheaf.invalidate` events (region-scoped `current_root`/`generation`
  payload) to flush MCP-tool caches incrementally instead of polling; the dead
  legacy `sheaf.invalidate` subscription was dropped. (`mache-e4c4ea`,
  `mache-30c634`)

## [v0.16.1] — 2026-07-08

### Fixed

- **`server.json` OCI tag drift** — `packages[].oci` declared
  `identifier: ghcr.io/agentic-research/mache` + `version: 0.16.0` while the
  image is tagged `:v0.16.0`, so a resolver reading `identifier:version` hit a
  nonexistent `:0.16.0`. (Reshaped to the ADR-0041 form in v0.16.2.)
  (`mache-03745c`)

## [v0.16.0] — 2026-07-08

Smell rules become data, and mache's gates start enforcing.

### Added

- **Gate-preflight lint** (`internal/lint`, `tools/gate-preflight`) — flags
  Taskfile gate tasks that invoke an external tool without a preflight guard
  (`command -v` / `preconditions:` / `go install` / artifact check), so a
  missing tool fails loud instead of silently no-opping a gate. Wired as
  `gates:preflight` into `check` + `ci`. (`mache-f0e96a`)

### Changed

- **Smell rules externalized to embedded JSON** — the 14 builtin rules moved
  from Go struct literals to `cmd/rules/*.json`, loaded via `//go:embed`. Rules
  are now data (same SQL, byte-identical findings vs baseline); external
  `MACHE_SMELL_RULES_DIR` rules still append/override. (`mache-b0b979`)
- **`find-smells.yml` now enforces** — runs `task smells` on PRs and fails on new
  findings vs `docs/smell-baseline.json` (was advisory / never-fail).

## [v0.15.0] — 2026-07-08

The merkle IR release: mache reads ley-line-open's content-addressed AST.

### Added

- **`node_hash` reader passthrough** — `v_defs`/`v_refs` expose the merkle
  `node_hash` additively (probe-guarded; `NULL` on standalone dbs, so existing
  output is byte-identical), plus a one-to-many fan-out guard (a deduped subtree
  appears at many occurrences; resolution stays per-occurrence, never keyed on
  `node_hash`). (`mache-ff9a9d`, `mache-ffabd1`)

### Changed

- **Pinned leyline v0.5.7 → v0.6.0** — the merkle-AST IR producer:
  content-addressed `node_hash` + deduped `node_content` replace the old
  location-keyed `symbol_id`/`symbols`/`fact_edges` (identical subtrees store
  once). `go.mod` `leyline-schema` + `leylineBinaryVersion` both move to 0.6,
  kept in lockstep by the version-parity gate. (`mache-3f0d59`)

### Fixed

- **De-flaked `TestProvenance_RecordAndReport`** under `-race` — the version
  probe's 2s exec timeout was starved by full-suite contention; extracted to an
  overridable `probeTimeout` (prod behavior unchanged). (`mache-3a0da5`)

## [v0.14.0] — 2026-07-04

The "OCI distribution" release. mache now self-publishes a container image and
declares where it's sourced from, so downstream (cloister et al.) resolve a
version-pinned artifact instead of a hand-maintained, drift-prone tag.

### Added

- **Published OCI image** `ghcr.io/agentic-research/mache` — a leyline-bundled,
  multi-arch (linux/amd64 + linux/arm64) image built + pushed + cosign-signed
  (keyless) on every release tag. Containers get the full 10-rule LLO analysis
  with zero runtime download. Base is `ubuntu:24.04` (glibc 2.39 — leyline
  requires it; the old `debian:bookworm-slim` shipped 2.36 and leyline aborted
  at runtime). Tooling-native entrypoint (`mache serve`; config via mounted
  `.mache.json` + `MACHE_*`). `task image:verify` + a release-job runtime smoke
  guard the base/glibc contract.
- **`server.json` `packages[].oci`** — mache declares its own image source
  (`registryType: oci`, `identifier`, `version`), version single-sourced from
  `version.txt` so it can't drift from the pushed tag. Aligns with cloister
  ADR-0038.

### Changed

- **Docs:** corrected the `find_smells` rule count (9 → 14: 10 code-structure +
  3 doc-drift + 1 test) and added an OCI-distribution note.

## [v0.13.0] — 2026-07-04

`mache build` now provisions leyline (LLO) itself, so the full 10-rule
`find_smells` set and accurate cross-references are available anywhere mache
runs — no separate leyline install. This makes the W6.1 `find-smells` composite
action (and any consumer) get LLO for free on a plain CI runner.

### Added

- **`mache build` auto-downloads leyline.** `mache serve` already fetched the
  pinned ley-line-open binary when absent; the build path now does too, via a
  shared `leyline.ResolveBinary` (PATH → `~/.mache/bin/leyline` → download).
  Default `--backend auto` prefers leyline, downloading if needed, and falls
  back to in-process tree-sitter only when leyline is genuinely unavailable
  (offline, or `MACHE_NO_LEYLINE=1`). The binary caches to `~/.mache/bin`.

### Changed

- **`docs:lint` is now a CI gate.** The docs-freshness check (`covers-version`
  vs the latest CHANGELOG, mache language-count claims) runs in CI, not just
  local `task check` — closing the local==CI gap that let v0.12.0 ship with
  stale doc markers. Only version/lang-count mismatches fail; `last-verified`
  age is warn-only.

## [v0.12.0] — 2026-07-03

The "distribution" release (analysis-substrate → W6). v0.11.0 made the
structural-smell **ratchet gate** work on mache's own tree; v0.12.0 makes it
consumable by *any* repo. Two pieces: `find-smells` can now emit **SARIF**, and
a **reusable composite GitHub Action** wraps the whole gate so downstream repos
adopt it with one `uses:` line — no Go toolchain, no build-from-source.

### Added

- **`mache find-smells --format sarif`.** Emits a single SARIF 2.1.0 document
  over all rules (`driver.rules[]` + flat `results[]`, 1-based regions,
  repo-relative URIs) for upload to GitHub code-scanning. Built by rendering a
  values map through mache's existing `internal/template` engine via an
  embedded template — no SARIF library, no hand-built JSON.
- **`.github/actions/find-smells` reusable composite action.** Any repo runs the
  ratchet gate via
  `uses: agentic-research/mache/.github/actions/find-smells@<sha>`: it downloads
  the pinned prebuilt `mache-linux-amd64` release binary (CGO=1, ships
  tree-sitter), fails loud if no baseline is committed, builds the index,
  uploads SARIF **before** gating (so findings reach code-scanning even on a
  failing run), writes a markdown job summary, then enforces the ratchet last.
  Inputs: `mache-version`, `schema`, `baseline`, `fail-on-new`, `upload-sarif`.

### Changed

- **`scripts/actions-pin-lint.sh`** no-argument default now also scans
  `.github/actions/`, so composite-action `uses:` refs are SHA-pin-gated by
  `TestActionsPinLint_RepoIsClean` the same as workflow refs.

### Fixed

- **`server.json`** regenerated to match `version.txt` (was left stale at 0.10.0
  after the v0.11.0 tag), so `task check` / `gen:server-json:check` pass on a
  clean tree.

## [v0.11.0] — 2026-07-03

The "analysis-substrate ratchet" release. The headline is a working local-first
structural-smell **gate**: `mache find-smells --baseline` plus a `task smells`
target ratchet mache's own codebase so *new* structural debt fails CI while
existing debt is grandfathered — local, git hooks, and CI run the identical
command. Also lands the consumer half of the ley-line wire-compat handshake,
executable version-parity enforcement, and a fix that restores `cat context` on
mounted `.db` files. (v0.9.0 and v0.10.0 shipped as tags but were never
back-filled in this changelog; this entry resumes it.)

### Added

- **Count-based smell ratchet — `mache find-smells --baseline` / `--write-baseline`.**
  A ratcheting gate over `find_smells` output: the committed baseline records
  findings-per-`(rule_id, source_id)`, and the gate fails only on findings
  *above* baseline (new debt) while the baseline may shrink freely. Counts, not
  line numbers, are recorded, so the gate is stable across incidental line
  shifts. `--baseline` gates and overrides `--fail-on` (exit 1 iff any
  `(rule, file)` exceeds baseline, printing the new debt); `--write-baseline`
  regenerates the committed file; `--baseline-root` relativizes `source_id` so
  the baseline is machine/CI-portable. A glob/`*` run now skips rules whose
  tables are absent instead of aborting. (#476, #477 — mache-491b9f, mache-4d155c)
- **`task smells` — local-first repo gate on real source.** Builds a tree-sitter
  `.db` of mache's own codebase and runs `find-smells --rule '*' --baseline`, so
  the same command gates locally, in git hooks, and in CI (taskfile-CI-parity).
  `docs/smell-baseline.json` grandfathers current debt. The prior dogfood target
  is now `task smells:dogfood`; `task smells:baseline` regenerates. Wired into
  `check` + `ci` and the CI lint job. (#478 — mache-4da90e)
- **`task actions:lint` — SHA-pin gate for GitHub Actions.** Flags any workflow
  `uses:` ref whose `@`-suffix isn't a 40-hex SHA (and any `docker://` ref not
  pinned to `@sha256:<64-hex>`); local `./` refs are exempt. Makes the "all
  actions SHA-pinned" supply-chain invariant executable. Wired into `check` +
  `ci` and the CI lint job, with Go tests guarding the repo's own workflows.
  (#470 — mache-b8900d)
- **Startup ley-line wire-compat handshake.** If a ley-line daemon is already
  reachable, mache queries its `leyline_version` op and refuses to serve on a
  structural `wire_format_major` mismatch, or when this build's schema-client is
  older than the daemon's `compat_min`. It never auto-starts a daemon to probe,
  and no-ops when none is reachable or the daemon predates the op. Closes the
  consumer half of the handshake guarding the silent parse-returns-0 drift that
  bit v0.4.2→v0.4.3. (#474 — mache-8kif)

### Changed

- **Configurable ley-line daemon start timeout + crash-vs-timeout diagnostics.**
  Auto-started daemons were failing with a hardcoded "socket did not appear
  within 5s" on cold starts. The timeout is now configurable via
  `MACHE_LEYLINE_START_TIMEOUT` (Go duration or bare seconds), default raised
  5s → 15s, and a daemon that *crashes* on startup returns immediately with
  "exited during startup: <status>" instead of waiting out the timeout; the
  timeout error names the contended arena. (#468 — mache-0a1ded)

### Fixed

- **`cat context` now works on a mounted/built `.db`.** The `context` virtual
  file (imports + types visible to a construct's scope) was silently empty for
  every construct on a `.db`-backed mount: `node.Context` is populated at ingest
  and worked in `MemoryStore`, but the SQLite path had no `context` column,
  never persisted it, and never selected it on read. The nodes table now carries
  a `context BLOB`, both `GetNode` read paths select it (guarded by a new
  `graph.ColumnExists` so older / ley-line-produced tables degrade to empty
  rather than erroring; incremental builds `ALTER` it in), and the writer
  round-trips it through the two-pass write. (#467 — mache-b8fe72)

### Internal

- **Executable ley-line schema/binary version-parity gate.** A test fails CI on
  a `major.minor` mismatch between the `go.mod` `leyline-schema` client pin and
  the `leylineBinaryVersion` daemon-binary const (the wire format; patch may
  float) — making executable the invariant a comment + a human previously
  enforced. Complements the runtime handshake above. (#469 — mache-b8af69)
- **Watcher FD-leak test hardened.** `TestWatcher_TargetIgnored` now asserts the
  FD-level invariant directly — `WatchList()` excludes `target/`, `dist/`,
  `build/` — instead of only counting callbacks, so a refactor that keeps the
  callback filter but drops the `SkipDir` skip can no longer pass while
  reintroducing the 129K-FD leak. (#473 — mache-336016)
- **`docs:lint` fixed on main** — required frontmatter added to the dated
  smell-debt-baseline snapshot that had reddened the gate. (#466 — mache-89e322)
- Dependabot / toolchain bumps: `modernc.org/sqlite` 1.52.0→1.53.0,
  `mark3labs/mcp-go` 0.55.0→0.55.1, `ley-line-open/clients/go/leyline-schema`,
  `actions/checkout` 6→7, `actions/setup-go` 6.4.0→6.5.0,
  `golangci/golangci-lint-action` 9.2.1→9.3.0, `softprops/action-gh-release`
  3.0.0→3.0.1. (#457–#462, #472)

### Documentation

- **Daemon-lifecycle docs point at the shipped supervisor.** The
  connection-refused gotcha in GETTING-STARTED now points at the
  `mache init --global` keepalive supervisor (launchd/systemd, shipped v0.10.0)
  instead of describing it as unbuilt. (#466 — mache-823d91)
- **ART analysis-substrate scoping spec + done-state.** Design docs for the
  analysis-substrate decade: the "everything is a projection of one
  capnp-schema'd substrate" thesis, the W0–W6 decomposition, the local-first
  gate done-state, and the successor dependency-reduction decade. (#471, #475)

## [v0.8.0] — 2026-05-09

The "constellation wave" release. T2.4 wire-format alignment with
ley-line-open v0.2.0, the full ADR-0013 fidelity-poset canonical-view
landing, ADR-0014 architectural framing, and a substantial e2e harness +
perf hygiene pass.

### ⚠ Breaking changes

- **Substrate identity is `current_root`, not `generation`.** Both
  `.ctrl` (control block) and `.arena` headers bump VERSION 1 → 2.
  Pre-v2 files are rejected with a clear error rather than silently
  misinterpreted. Pairs with **ley-line-open v0.2.0** — these must
  ship together; mixing v0.7.x mache with v0.2.0 ley-line-open (or vice versa)
  fails loudly on first read. (#365, mache-1afff0)

  Public Go API changes:

  - `Controller.GetGeneration() uint64` → `GetCurrentRoot() [32]byte`
  - `Controller.SetArena(path, size, generation)` →
    `SetArena(path, size)` + new `SetArenaWithRoot(path, size, root)`
  - `ArenaHeader` adds `DataSize uint64`; readers can hash
    `buf[..DataSize]` against `current_root` without parsing
    payload-format internals.

- **Hot-swap polling predicate is now `currentRoot != lastRoot`**, not
  monotonic-generation comparison. Mache writers now compute
  `blake3.Sum256(payload)` and publish via `SetArenaWithRoot`.

### Added

- **ADR-0013 fidelity poset for refs/defs.** Canonical views
  `v_defs` / `v_refs` with `(mention ⊑ binding ⊑ reachability)` ordering;
  consumer rules query producer-agnostically. Higher-fidelity producers
  (LSP, future SSA) project DOWN at write time.
  (#339, #340, #341, #346, #347, #348)
- **Capnp event-log readthrough.** `${db}.bindings.capnp` is now the
  cross-runtime contract for binding refs; `find_smells` consumes the
  capnp pass directly. SQL `_lsp_refs` consumers retired in favor of
  the canonical event log. (#353, #354, #356, #357, #358)
- **`find_smells` qualifier-aware `fan_out_skew`** via T8.7
  `BindingRecord.qualifier`. (#358, mache-6c0d07)
- **e2e MCP-tool harness** with per-tool latency + alloc profile,
  CPU + heap pprof capture per tool, and `task profile-tools-pprof` /
  `task flamegraphs`. (#360, #361, mache-6b6da6 phases 1–2)
- **`MemoryStore.{Defs,Refs}Map` snapshot memoization.** Heap
  e2e profiling identified these two as dominant allocators in
  `get_impact` (52% heap delta), `get_overview` (32%), and others.
  Memoized snapshots invalidated on `AddDef` / `AddRef` /
  `DeleteFileNodes`. (#362, mache-6b6da6 phase 3)
- **ADR-0014** documenting mache's role in the wider ART constellation
  as a structural-observation **consumer/projector** of ley-line-open's capnp
  event-log canonical encoding (Σ-anchored). The `.db` projection is
  derivative; the event log is the contract. (#364)
- **Falsifiability harnesses.** Skip-list ablation experiment +
  π\_{1→0} projection round-trip. (#349, #350, #351, #352,
  mache-3509aa, mache-354464)

### Changed

- **`cmd build` defaults to `--backend=auto`** which now prefers
  ley-line when present on PATH (per ADR-0012 step 3b). The in-process
  CGO tree-sitter path is still available via `--backend=tree-sitter`
  but is on the deprecation runway. (#317, #318)
- **Drop suffix-then-LIKE fallback in `serve_lsp`** now that
  `_lsp_refs.referrer_node_id` and `_lsp_refs.ref_token` are populated
  by ley-line-open. (#348, mache-346d2b)
- **`find_smells` `dead_code` skip-list precise retreat** after
  Falsifiability A confirmed gopls-indexed methods aren't newly
  flagged. (#351)
- New deps: `github.com/zeebo/blake3` (pure Go, no CGO) for substrate
  root publishing on the writer side.

### Documentation

- **ADR-0013** — refs/defs canonical schema (fidelity poset). (#339)
- **ADR-0014** — mache in the constellation. (#364)
- **ADR-0012 status update** — steps 1–3 shipped, step 4 (CGO removal)
  gated on `mache-33dc5f` (ley-line-open release-bundling). (#316)
- **README + ARCHITECTURE** capture T8 canonical views + capnp event
  log + e2e harness + cache memoization. (#359, #363)

### Internal

- Dead-code removal pass: `ingest.GetLanguage`, `Inferrer.InferFromSQLiteJSON`,
  `ArenaFlusher.LastError`, `SocketClient.Enrich`, `DetectLanguageFromExt`,
  `formatRegistry`, `.query/` virtual dir. (#319, #320, #321, #322,
  #323, #324)
- Test contract pins: `ArenaHeader` serialization, `SchemaUsesTreeSitter`
  dispatch, validate-package public API, `LoadFileIndex` cache,
  `NewDefaultResolver` chain shape, `GetGitHints`, `BuildContext`.
  (#330, #331, #332, #333, #334, #335, #336, #337)
- CI scheduler-tolerance fixes for arena flusher coalesce + watcher
  subdirectory tests. (#325, #329)
- Dependabot bumps: `mark3labs/mcp-go` 0.49→0.52, `modernc.org/sqlite`
  1.49.1→1.50, `fsnotify` 1.9→1.10.1, `mvdan.cc/gofumpt` 0.9.2→0.10,
  `go-git/go-billy/v5` 5.8→5.9. (#326, #327, #328, #342, #343, #344, #345)

### Not in this release (queued for next)

- **CGO tree-sitter removal** (mache-36d961, ADR-0012 step 4). Gated on
  `mache-33dc5f` (release-bundling the ley-line-open `leyline` binary so mache
  can hard-fail when leyline isn't available, instead of falling back
  to in-process CGO). The migration inventory is filed on
  `mache-37ae8b` and is shovel-ready: 16 production sources to delete,
  10 test files to delete-or-migrate, single `//go:build leyline` tag
  to invert, BLAKE3 dep already landed.
- **Schema-driven read modes** for `read_file` (`mode=signatures`,
  `mode=map`, `mode=diff`) — bead `mache-qzsk`. The current_root
  primitive shipped here gives `mode=diff` a usable snapshot identity
  to anchor on.

### Coordination

This release is paired with **ley-line-open v0.2.0**. Old mache
reading new arenas — or vice versa — fails with a clear version-mismatch
error rather than corrupting reads. Tag together; release-note the
break in both repos.

[v0.12.0]: https://github.com/agentic-research/mache/compare/v0.11.0...v0.12.0
[v0.13.0]: https://github.com/agentic-research/mache/compare/v0.12.0...v0.13.0
[v0.14.0]: https://github.com/agentic-research/mache/compare/v0.13.0...v0.14.0
[v0.8.0]: https://github.com/agentic-research/mache/compare/v0.7.0...v0.8.0
