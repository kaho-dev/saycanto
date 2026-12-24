package dictionary

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// senseRankPenalty is the Zipf-point cost per position the matching meaning sits down an entry's list.
const (
	senseRankPenaltyZipf = 0.3
	senseRankPenalty     = "0.3" // the same value, for SQL
)

// commonFilterSQL returns the WHERE fragment that keeps only common entries
// (Zipf >= freqCommonThreshold), qualified with the given column alias ("e." or "").
func commonFilterSQL(alias string) string {
	return fmt.Sprintf("%sfreq >= %g", alias, freqCommonThreshold)
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS entries (
	id TEXT PRIMARY KEY,
	english_json TEXT NOT NULL,
	jyutping TEXT NOT NULL,
	traditional TEXT NOT NULL,
	simplified TEXT NOT NULL,
	part_of_speech TEXT NOT NULL DEFAULT '',
	register TEXT NOT NULL DEFAULT '',
	classifier TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	examples_json TEXT NOT NULL DEFAULT '[]',
	source TEXT NOT NULL DEFAULT '',
	gloss_keys TEXT NOT NULL DEFAULT '',
	gloss_words TEXT NOT NULL DEFAULT '',
	freq REAL NOT NULL DEFAULT 0,
	word_types TEXT NOT NULL DEFAULT ''
);

CREATE VIRTUAL TABLE IF NOT EXISTS entries_fts USING fts5(
	id UNINDEXED,
	english_text,
	jyutping,
	traditional,
	simplified,
	tokenize = 'unicode61'
);
`

// SQLiteRepository implements Repository using an embedded SQLite FTS5 database.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository creates a SQLiteRepository backed by the given *sql.DB.
func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// InitSchema creates the dictionary tables and FTS5 virtual table if needed,
// and adds columns introduced after a database was first built.
func InitSchema(db *sql.DB) error {
	if _, err := db.Exec(schemaSQL); err != nil {
		return err
	}
	// Columns added after the first release. gloss_keys / gloss_words are filled by
	// InsertEntries, so an upgraded database needs a re-import for best search ranking.
	for _, col := range []struct{ name, def string }{
		{"source", "TEXT NOT NULL DEFAULT ''"},
		{"gloss_keys", "TEXT NOT NULL DEFAULT ''"},
		{"gloss_words", "TEXT NOT NULL DEFAULT ''"},
		{"freq", "REAL NOT NULL DEFAULT 0"},
		{"word_types", "TEXT NOT NULL DEFAULT ''"},
	} {
		if err := addColumnIfMissing(db, "entries", col.name, col.def); err != nil {
			return err
		}
	}
	return nil
}

func addColumnIfMissing(db *sql.DB, table, column, definition string) error {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, column, definition))
	return err
}

// InsertEntries inserts or replaces entries and rebuilds their FTS5 index rows.
func InsertEntries(ctx context.Context, db *sql.DB, entries []Entry) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM entries_fts; DELETE FROM entries;`); err != nil {
		return err
	}

	stmtEntry, err := tx.PrepareContext(ctx, `
		INSERT INTO entries (id, english_json, jyutping, traditional, simplified, part_of_speech, register, classifier, notes, examples_json, source, gloss_keys, gloss_words, freq, word_types)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmtEntry.Close()

	stmtFTS, err := tx.PrepareContext(ctx, `
		INSERT INTO entries_fts (id, english_text, jyutping, traditional, simplified)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmtFTS.Close()

	for _, e := range entries {
		engBytes, err := json.Marshal(e.English)
		if err != nil {
			return err
		}
		ex := e.Examples
		if ex == nil {
			ex = []Example{}
		}
		exBytes, err := json.Marshal(ex)
		if err != nil {
			return err
		}

		if _, err := stmtEntry.ExecContext(
			ctx, e.ID, string(engBytes), e.Jyutping, e.Traditional, e.Simplified,
			e.PartOfSpeech, e.Register, e.Classifier, e.Notes, string(exBytes), e.Source,
			glossKeys(e.English), glossWords(e.English), e.Frequency, joinWordTypes(e.WordTypes),
		); err != nil {
			return err
		}

		if _, err := stmtFTS.ExecContext(
			ctx, e.ID, strings.Join(e.English, " "), e.Jyutping, e.Traditional, e.Simplified,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Search queries entries_fts using FTS5 prefix matching and joins with entries.
func (r *SQLiteRepository) Search(ctx context.Context, q SearchQuery) ([]Entry, error) {
	ftsExpr := buildFTSQuery(q.Query)
	if q.WordType != "" && !q.JyutpingPrefix {
		// Filtered lists use whole words, like CountTypes, so the list matches the chip's count.
		ftsExpr = buildFTSWholeWordQuery(q.Query)
	}
	if ftsExpr == "" {
		return []Entry{}, nil
	}
	ftsExpr = withBaseForm(ftsExpr, q.BaseForm)

	var args []any
	args = append(args, ftsExpr)

	querySQL := `
		SELECT e.id, e.english_json, e.jyutping, e.traditional, e.simplified,
		       e.part_of_speech, e.register, e.classifier, e.notes, e.examples_json, e.source, e.freq, e.word_types
		FROM entries_fts f
		JOIN entries e ON e.id = f.id
		WHERE entries_fts MATCH ?
	`
	if q.Register != "" {
		querySQL += ` AND (e.register = ? OR e.register = 'both')`
		args = append(args, q.Register)
	}
	if q.WordType != "" {
		querySQL += ` AND instr(e.word_types, '|' || ? || '|') > 0`
		args = append(args, q.WordType)
	}
	if q.Common {
		querySQL += ` AND ` + commonFilterSQL("e.")
	}
	// Ranking tiers:
	//   0 exact: the query equals one meaning (gloss key), the whole Jyutping, or the headword;
	//   1 reading: tone-less Jyutping (q.Reading) is the whole Jyutping apart from its tones,
	//     or base form: q.BaseForm equals one meaning (the two are never both set);
	//   2 whole words: every query word appears as a whole word in the glosses or Jyutping;
	//   3 the rest (prefix matches such as "butt" for "but").
	// Within a tier: hand-curated entries first. Among exact and reading matches, how common the word is decides,
	// lowered by how far down the entry's meanings the match is (see senseIndexSQL).
	// Among looser matches relevance decides first, so a common word that merely mentions the
	// query does not jump ahead. Register is the last tie-break.
	// bm25 weights follow the FTS column order: id (unindexed), english_text, jyutping, traditional, simplified.
	headword := strings.TrimSpace(q.Query)
	key := exactKey(q.Query)
	exactSQL := `(instr(e.gloss_keys, '|' || ? || '|') > 0 OR lower(e.jyutping) = ? OR e.traditional = ? OR e.simplified = ?)`
	exactArgs := []any{key, key, headword, headword}
	// 0-based position of the matching meaning in the entry ("if" is meaning #0 of 若果 but
	// about #16 of 要). Each step down costs senseRankPenalty Zipf points, so a word whose main
	// meaning matches beats a very common word where that meaning is buried.
	senseIndexSQL := `(CASE WHEN instr(e.gloss_keys, '|' || ? || '|') > 0 THEN
		length(substr(e.gloss_keys, 1, instr(e.gloss_keys, '|' || ? || '|')))
		- length(replace(substr(e.gloss_keys, 1, instr(e.gloss_keys, '|' || ? || '|')), '|', '')) - 1
		ELSE 0 END)`
	args = append(args, exactArgs...)

	readingSQL := "0"
	var readingArgs []any
	if q.Reading != "" {
		// Reading holds only a-z and spaces, so the pattern has no other wildcards.
		readingSQL = `lower(e.jyutping) GLOB ?`
		readingArgs = []any{strings.ReplaceAll(q.Reading, " ", "[1-6] ") + "[1-6]"}
		args = append(args, readingArgs...)
	}
	// The sense position in the second tier is that of the word matched there.
	secondKey := key
	if q.BaseForm != "" {
		readingSQL = `instr(e.gloss_keys, '|' || ? || '|') > 0`
		readingArgs = []any{q.BaseForm}
		args = append(args, readingArgs...)
		secondKey = q.BaseForm
	}

	wholeSQL := "0"
	words := queryWords(q.Query)
	slices.Sort(words) // each word needs testing only once
	if words = slices.Compact(words); len(words) > 0 {
		conds := make([]string, len(words))
		for i, w := range words {
			conds[i] = `(instr(e.gloss_words, ?) > 0 OR instr(' ' || lower(e.jyutping) || ' ', ?) > 0)`
			padded := " " + w + " "
			args = append(args, padded, padded)
		}
		wholeSQL = "(" + strings.Join(conds, " AND ") + ")"
	}
	if q.BaseForm != "" {
		wholeSQL = `(` + wholeSQL + ` OR instr(e.gloss_words, ?) > 0 OR instr(' ' || lower(e.jyutping) || ' ', ?) > 0)`
		padded := " " + q.BaseForm + " "
		args = append(args, padded, padded)
	}

	querySQL += `
		ORDER BY
			CASE WHEN ` + exactSQL + ` THEN 0 WHEN ` + readingSQL + ` THEN 1 WHEN ` + wholeSQL + ` THEN 2 ELSE 3 END,
			CASE WHEN e.source = 'custom' THEN 0 ELSE 1 END,
			CASE WHEN ` + exactSQL + ` THEN -(e.freq - ` + senseRankPenalty + ` * ` + senseIndexSQL + `)
				WHEN ` + readingSQL + ` THEN -(e.freq - ` + senseRankPenalty + ` * ` + senseIndexSQL + `) ELSE 0 END,
			bm25(entries_fts, 0.0, 10.0, 5.0, 2.0, 2.0),
			e.freq DESC,
			CASE WHEN e.register = 'spoken' THEN 0 WHEN e.register = 'both' THEN 1 ELSE 2 END
		LIMIT ?
	`
	args = append(args, exactArgs...)
	args = append(args, key, key, key)
	args = append(args, readingArgs...)
	args = append(args, secondKey, secondKey, secondKey)
	args = append(args, q.Limit)

	rows, err := r.db.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, err
	}
	entries, err := scanEntries(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}

	// Character-in-word fallback for Han queries: a lone character only FTS-prefix
	// matches words that start with it, so learners searching 該 miss 唔該 and 應該.
	// Below any exact/prefix matches, add words that merely contain the character.
	if isHanOnly(q.Query) && len(entries) < q.Limit {
		exclude := make(map[string]bool, len(entries))
		for _, e := range entries {
			exclude[e.ID] = true
		}
		extra, err := r.searchContained(ctx, q, exclude, q.Limit-len(entries))
		if err != nil {
			return nil, err
		}
		entries = append(entries, extra...)
	}
	return entries, nil
}

// wildcardHit is a confirmed wildcard match and what it is ranked by.
type wildcardHit struct {
	id            string
	tier, curated int // 0 sorts first: whole meaning or reading; hand-curated
	score         float64
	register      int
}

// SearchWildcard scans the rows a parameterized, escaped LIKE lets through, confirms
// each with matchWildcard, counts them, and loads only the best q.Limit in full.
func (r *SQLiteRepository) SearchWildcard(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
	querySQL := `
		SELECT e.id, f.english_text, e.jyutping, e.gloss_keys, e.source, e.freq, e.register, e.word_types
		FROM entries_fts f
		JOIN entries e ON e.id = f.id
		WHERE (f.english_text LIKE ? ESCAPE '\' OR f.jyutping LIKE ? ESCAPE '\')
	`
	like := "%" + q.WildcardPattern + "%"
	args := []any{like, like}
	if q.Register != "" {
		querySQL += ` AND (e.register = ? OR e.register = 'both')`
		args = append(args, q.Register)
	}
	if q.Common {
		querySQL += ` AND ` + commonFilterSQL("e.")
	}
	rows, err := r.db.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, TypeCounts{}, fmt.Errorf("querying wildcard candidates: %w", err)
	}
	defer rows.Close()

	pattern := []rune(normalizeForExactMatch(q.Query))
	var buf []rune // reused for every field, so a broad scan does not allocate per row
	matches := func(text string, whole bool) bool {
		buf = buf[:0]
		for _, c := range text {
			buf = append(buf, unicode.ToLower(c))
		}
		return matchWildcard(pattern, buf, whole)
	}
	counts := TypeCounts{ByType: map[string]int{}}
	var hits []wildcardHit
	for rows.Next() {
		var id, english, jyutping, keys, source, register, wordTypes string
		var freq float64
		if err := rows.Scan(&id, &english, &jyutping, &keys, &source, &freq, &register, &wordTypes); err != nil {
			return nil, TypeCounts{}, fmt.Errorf("scanning wildcard candidate: %w", err)
		}
		hit := wildcardHit{id: id, curated: 1, score: freq, register: 2}
		keyAt := slices.IndexFunc(strings.Split(strings.Trim(keys, "|"), "|"), func(k string) bool {
			return matches(k, true)
		})
		if keyAt >= 0 {
			hit.score -= senseRankPenaltyZipf * float64(keyAt)
		} else if !matches(jyutping, true) {
			if !matches(english, false) && !matches(jyutping, false) {
				continue
			}
			hit.tier = 1
		}
		if source == SourceCustom {
			hit.curated = 0
		}
		switch register {
		case "spoken":
			hit.register = 0
		case "both":
			hit.register = 1
		}

		types := splitWordTypes(wordTypes)
		counts.Total++
		for _, t := range types {
			counts.ByType[t]++
		}
		if len(types) == 0 {
			counts.Untyped++
		}
		if q.WordType == "" || slices.Contains(types, q.WordType) {
			hits = append(hits, hit)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, TypeCounts{}, fmt.Errorf("reading wildcard candidates: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, TypeCounts{}, fmt.Errorf("closing wildcard candidates: %w", err)
	}

	slices.SortFunc(hits, func(a, b wildcardHit) int {
		return cmp.Or(
			cmp.Compare(a.tier, b.tier),
			cmp.Compare(a.curated, b.curated),
			cmp.Compare(b.score, a.score),
			cmp.Compare(a.register, b.register),
			cmp.Compare(a.id, b.id),
		)
	})
	entries, err := r.loadHits(ctx, hits[:min(len(hits), q.Limit)])
	if err != nil {
		return nil, TypeCounts{}, err
	}
	return entries, counts, nil
}

// loadHits loads the hits in full with one query, in the order given. One query per
// hit would wait for a pool connection each time, while holding a wildcard slot.
func (r *SQLiteRepository) loadHits(ctx context.Context, hits []wildcardHit) ([]Entry, error) {
	if len(hits) == 0 {
		return nil, nil
	}
	ids := make([]any, len(hits))
	for i, hit := range hits {
		ids[i] = hit.id
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, english_json, jyutping, traditional, simplified,
		       part_of_speech, register, classifier, notes, examples_json, source, freq, word_types
		FROM entries
		WHERE id IN (?`+strings.Repeat(", ?", len(ids)-1)+`)
	`, ids...)
	if err != nil {
		return nil, fmt.Errorf("querying wildcard matches: %w", err)
	}
	defer rows.Close()

	found, err := scanEntries(rows)
	if err != nil {
		return nil, fmt.Errorf("reading wildcard matches: %w", err)
	}
	byID := make(map[string]Entry, len(found))
	for _, e := range found {
		byID[e.ID] = e
	}
	entries := make([]Entry, len(hits))
	for i, hit := range hits {
		entry, ok := byID[hit.id]
		if !ok {
			return nil, fmt.Errorf("loading wildcard match %s: %w", hit.id, ErrNotFound)
		}
		entries[i] = entry
	}
	return entries, nil
}

// searchContained returns entries whose traditional or simplified headword contains
// the query as a substring. It is the bounded character-in-word fallback for Han
// queries, run only below exact/prefix matches, so any ID already returned is skipped.
func (r *SQLiteRepository) searchContained(ctx context.Context, q SearchQuery, exclude map[string]bool, limit int) ([]Entry, error) {
	querySQL := `
		SELECT id, english_json, jyutping, traditional, simplified,
		       part_of_speech, register, classifier, notes, examples_json, source, freq, word_types
		FROM entries
		WHERE (instr(traditional, ?) > 0 OR instr(simplified, ?) > 0)
	`
	args := []any{q.Query, q.Query}
	if q.Register != "" {
		querySQL += ` AND (register = ? OR register = 'both')`
		args = append(args, q.Register)
	}
	if q.WordType != "" {
		querySQL += ` AND instr(word_types, '|' || ? || '|') > 0`
		args = append(args, q.WordType)
	}
	if q.Common {
		querySQL += ` AND ` + commonFilterSQL("")
	}
	querySQL += `
		ORDER BY
			CASE WHEN source = 'custom' THEN 0 ELSE 1 END,
			freq DESC,
			CASE WHEN register = 'spoken' THEN 0 WHEN register = 'both' THEN 1 ELSE 2 END,
			id ASC
		LIMIT ?
	`
	args = append(args, limit+len(exclude))

	rows, err := r.db.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Entry
	for rows.Next() && len(out) < limit {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		if exclude[e.ID] {
			continue
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns a paginated slice of dictionary entries and the total matching entry count.
func (r *SQLiteRepository) List(ctx context.Context, q ListQuery) ([]Entry, int, error) {
	var conds []string
	var countArgs []any
	if q.Register != "" {
		conds = append(conds, `(register = ? OR register = 'both')`)
		countArgs = append(countArgs, q.Register)
	}
	if q.WordType != "" {
		conds = append(conds, `instr(word_types, '|' || ? || '|') > 0`)
		countArgs = append(countArgs, q.WordType)
	}
	whereClause := ""
	if len(conds) > 0 {
		whereClause = ` WHERE ` + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries`+whereClause, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	querySQL := `
		SELECT id, english_json, jyutping, traditional, simplified,
		       part_of_speech, register, classifier, notes, examples_json, source, freq, word_types
		FROM entries` + whereClause + `
		ORDER BY
			CASE WHEN source = 'custom' THEN 0 ELSE 1 END,
			CASE WHEN register = 'spoken' THEN 0 WHEN register = 'both' THEN 1 ELSE 2 END,
			id ASC
		LIMIT ? OFFSET ?
	`
	args := append(countArgs, q.Limit, q.Offset)

	rows, err := r.db.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries, err := scanEntries(rows)
	if err != nil {
		return nil, 0, err
	}
	return entries, total, nil
}

func scanEntries(rows *sql.Rows) ([]Entry, error) {
	var results []Entry
	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, entry)
	}
	return results, rows.Err()
}

// GetByID fetches a single entry by its unique ID.
func (r *SQLiteRepository) GetByID(ctx context.Context, id string) (*Entry, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, english_json, jyutping, traditional, simplified,
		       part_of_speech, register, classifier, notes, examples_json, source, freq, word_types
		FROM entries
		WHERE id = ?
	`, id)

	entry, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &entry, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntry(s rowScanner) (Entry, error) {
	var e Entry
	var engJSON, exJSON, wordTypes string
	err := s.Scan(
		&e.ID, &engJSON, &e.Jyutping, &e.Traditional, &e.Simplified,
		&e.PartOfSpeech, &e.Register, &e.Classifier, &e.Notes, &exJSON, &e.Source, &e.Frequency, &wordTypes,
	)
	if err != nil {
		return Entry{}, err
	}
	if err := json.Unmarshal([]byte(engJSON), &e.English); err != nil {
		return Entry{}, fmt.Errorf("unmarshal english: %w", err)
	}
	if err := json.Unmarshal([]byte(exJSON), &e.Examples); err != nil {
		return Entry{}, fmt.Errorf("unmarshal examples: %w", err)
	}
	e.WordTypes = splitWordTypes(wordTypes)
	e.FrequencyBand = frequencyBand(e.Frequency)
	return e, nil
}

// Word types are stored as "|noun|verb|" so one type can be matched with instr().
func joinWordTypes(types []string) string {
	if len(types) == 0 {
		return ""
	}
	return "|" + strings.Join(types, "|") + "|"
}

func splitWordTypes(stored string) []string {
	trimmed := strings.Trim(stored, "|")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "|")
}

// CountTypes counts the query's whole-word matches per word type in one pass. Prefix-only
// matches ("some" for "so") are left out: they would make the counts meaningless.
func (r *SQLiteRepository) CountTypes(ctx context.Context, q SearchQuery) (TypeCounts, error) {
	counts := TypeCounts{ByType: map[string]int{}}
	cols := make([]string, 0, len(WordTypes)+2)
	for _, t := range WordTypes { // fixed internal list, safe to inline
		cols = append(cols, `COALESCE(SUM(instr(e.word_types, '|`+t+`|') > 0), 0)`)
	}
	cols = append(cols, `COALESCE(SUM(e.word_types = ''), 0)`, `COUNT(*)`)

	var querySQL string
	var args []any
	if isHanOnly(q.Query) {
		// Han queries count containment matches, matching the Search fallback, so
		// total and type counts agree with the entries returned.
		querySQL = `SELECT ` + strings.Join(cols, ", ") + `
			FROM entries e
			WHERE (instr(e.traditional, ?) > 0 OR instr(e.simplified, ?) > 0)`
		args = []any{q.Query, q.Query}
	} else {
		ftsExpr := buildFTSWholeWordQuery(q.Query)
		if q.JyutpingPrefix {
			// Tone-less Jyutping must prefix-match the stored toned forms ("m" -> "m4").
			ftsExpr = buildFTSQuery(q.Query)
		}
		if ftsExpr == "" {
			return counts, nil
		}
		ftsExpr = withBaseForm(ftsExpr, q.BaseForm)
		querySQL = `SELECT ` + strings.Join(cols, ", ") + `
			FROM entries_fts f JOIN entries e ON e.id = f.id
			WHERE entries_fts MATCH ?`
		args = []any{ftsExpr}
	}
	if q.Register != "" {
		querySQL += ` AND (e.register = ? OR e.register = 'both')`
		args = append(args, q.Register)
	}
	if q.Common {
		querySQL += ` AND ` + commonFilterSQL("e.")
	}
	values := make([]int, len(WordTypes)+2)
	dest := make([]any, len(values))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := r.db.QueryRowContext(ctx, querySQL, args...).Scan(dest...); err != nil {
		return TypeCounts{}, err
	}
	for i, t := range WordTypes {
		if values[i] > 0 {
			counts.ByType[t] = values[i]
		}
	}
	counts.Untyped = values[len(WordTypes)]
	counts.Total = values[len(WordTypes)+1]
	return counts, nil
}

// CountMeanings counts in one query the entries that have each word as a whole meaning
// and anywhere in their meanings.
func (r *SQLiteRepository) CountMeanings(ctx context.Context, words []string) ([]MeaningCount, error) {
	counts := make([]MeaningCount, len(words))
	if len(words) == 0 {
		return counts, nil
	}
	var cols, terms []string
	var args, dest []any
	for i, w := range words {
		cols = append(cols, `COALESCE(SUM(instr(e.gloss_keys, ?) > 0), 0)`, `COALESCE(SUM(instr(e.gloss_words, ?) > 0), 0)`)
		args = append(args, "|"+w+"|", " "+w+" ")
		dest = append(dest, &counts[i].Exact, &counts[i].Mentions)
		terms = append(terms, `"`+strings.ReplaceAll(w, `"`, `""`)+`"`)
	}
	args = append(args, "english_text : ("+strings.Join(terms, " OR ")+")")
	querySQL := `SELECT ` + strings.Join(cols, ", ") + `
		FROM entries_fts f JOIN entries e ON e.id = f.id
		WHERE entries_fts MATCH ?`
	if err := r.db.QueryRowContext(ctx, querySQL, args...).Scan(dest...); err != nil {
		return nil, fmt.Errorf("counting meanings: %w", err)
	}
	return counts, nil
}

// withBaseForm also matches base, as a whole word so that "man" cannot find "man4".
func withBaseForm(ftsExpr, base string) string {
	if base == "" {
		return ftsExpr
	}
	return "(" + ftsExpr + `) OR "` + base + `"`
}

// normalizeForExactMatch lowercases and collapses whitespace so "  Thank   You " equals "thank you".
func normalizeForExactMatch(raw string) string {
	return strings.ToLower(strings.Join(strings.Fields(raw), " "))
}

// buildFTSQuery turns a search into FTS5 prefix terms: "goi" finds goi1, "wat" finds water.
func buildFTSQuery(raw string) string {
	return buildFTS(raw, false)
}

// buildFTSWholeWordQuery matches whole English/Jyutping words only ("so" does not find "some").
// Chinese tokens stay prefix terms, because the index stores a run of characters as one token.
func buildFTSWholeWordQuery(raw string) string {
	return buildFTS(raw, true)
}

// ftsTokens splits a search into the words matched against the index, treating
// FTS5 syntax characters as separators.
func ftsTokens(raw string) []string {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case '"', '*', ':', '-', '(', ')', '^':
			return ' '
		default:
			return r
		}
	}, strings.TrimSpace(raw))
	return strings.Fields(cleaned)
}

// Limits on the words of one search. Words are compared by indexKey.
const (
	maxShortPrefixWords = 5 // short words match whole when there are more than this
	maxWordRepeats      = 3 // further copies of a word are left out
)

func buildFTS(raw string, wholeASCIIWords bool) string {
	tokens := ftsTokens(raw)
	if len(tokens) == 0 {
		return ""
	}
	keys := make([]string, len(tokens))
	short := 0
	for i, t := range tokens {
		keys[i] = indexKey(t)
		if endsShort(keys[i]) {
			short++
		}
	}
	terms := make([]string, 0, len(tokens))
	copies := make(map[string]int, len(tokens))
	for i, t := range tokens {
		if keys[i] != "" { // punctuation alone is not a word
			if copies[keys[i]]++; copies[keys[i]] > maxWordRepeats {
				continue
			}
		}
		if wholeASCIIWords && isASCII(t) || short > maxShortPrefixWords && endsShort(keys[i]) {
			terms = append(terms, fmt.Sprintf(`"%s"`, t))
		} else {
			terms = append(terms, fmt.Sprintf(`"%s"*`, t))
		}
	}
	return strings.Join(terms, " ")
}

// endsShort reports whether the last word of an index key is a single character
// of a script other than Han.
func endsShort(key string) bool {
	last := key[strings.LastIndexByte(key, ' ')+1:]
	r, size := utf8.DecodeRuneInString(last)
	return size > 0 && size == len(last) && !isIdeograph(r)
}

// isHanOnly reports whether s is a non-empty run of Han ideographs. Only such
// queries use the character-in-word LIKE fallback, so English and Jyutping
// queries keep their exact FTS behaviour.
func isHanOnly(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return false
	}
	for _, r := range trimmed {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}

func isASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return false
		}
	}
	return true
}
