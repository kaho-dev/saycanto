package dictionary

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 50
	maxSearchChars     = 200
	maxSearchWords     = 25
)

// Service defines business operations for the dictionary feature.
type Service interface {
	Search(ctx context.Context, q SearchQuery) (SearchResult, error)
	GetByID(ctx context.Context, id string) (*Entry, error)
	ListWords(ctx context.Context, q ListQuery) (ListResult, error)
}

type serviceImpl struct {
	repo      Repository
	wildcards *scanGate
}

// NewService constructs a dictionary Service with an injected Repository.
func NewService(repo Repository) Service {
	return &serviceImpl{repo: repo, wildcards: newScanGate(maxConcurrentWildcardScans, wildcardSlotWait)}
}

// Search normalizes the query, enforces limits, and delegates to the repository.
// Search text holding a NUL character, and ordinary (non-wildcard) search text over
// maxSearchChars characters or maxSearchWords words, is rejected with ErrInvalidInput.
func (s *serviceImpl) Search(ctx context.Context, q SearchQuery) (SearchResult, error) {
	if strings.ContainsRune(q.Query, 0) {
		return SearchResult{}, fmt.Errorf("%w: search text cannot contain a NUL character", ErrInvalidInput)
	}
	trimmed := strings.TrimSpace(q.Query)
	if trimmed == "" {
		return SearchResult{Query: "", Total: 0, Entries: []Entry{}, TypeCounts: map[string]int{}}, nil
	}

	register, err := normalizeRegister(q.Register)
	if err != nil {
		return SearchResult{}, err
	}

	wordType, err := normalizeWordType(q.WordType)
	if err != nil {
		return SearchResult{}, err
	}

	limit := clampLimit(q.Limit)

	// Explicit wildcards (*, ?) take a separate path over the stored
	// English/Jyutping text. Han, wildcard-free queries and questions fall through.
	if isWildcardQuery(trimmed) {
		// The length bound applies to what was typed; star runs are then collapsed
		// once, for both the LIKE prefilter and the matcher.
		collapsed := starRunRe.ReplaceAllString(normalizeForExactMatch(trimmed), "*")
		pattern, ok := translateWildcard(collapsed)
		if !ok || len(trimmed) > maxWildcardPatternLen {
			return SearchResult{}, ErrInvalidPattern
		}
		return s.searchWildcard(ctx, trimmed, collapsed, pattern, register, wordType, limit, q.Common)
	}

	if utf8.RuneCountInString(trimmed) > maxSearchChars || len(ftsTokens(trimmed)) > maxSearchWords {
		return SearchResult{}, fmt.Errorf("%w: search text can be at most %d characters and %d words",
			ErrInvalidInput, maxSearchChars, maxSearchWords)
	}

	// Compact and tone-less Jyutping ("mgoi", "m4goi1", "m goi", "nei hou") is
	// normalised to spaced syllables and matched with prefix FTS so tone-less
	// syllables find their stored toned forms. English queries are left alone.
	normalized, jyutpingPrefix, isJyutping := classifyJyutping(trimmed)
	// The word limit also applies to the split form; past it, search only as typed.
	if len(strings.Fields(normalized)) > maxSearchWords {
		normalized, jyutpingPrefix, isJyutping = trimmed, false, false
	}

	base, err := s.baseForm(ctx, exactKey(trimmed), isJyutping)
	if err != nil {
		return SearchResult{}, err
	}
	if base != "" {
		return s.searchForms(ctx, SearchQuery{
			Query:    trimmed,
			Register: register,
			WordType: wordType,
			Limit:    limit,
			Common:   q.Common,
			BaseForm: base,
		})
	}

	// Jyutping with no tone at all also ranks words read exactly that way.
	reading := ""
	if isJyutping && !hasToneDigit(normalized) {
		reading = normalized
	}

	// Search the query exactly as typed first, so normal English queries behave
	// exactly as before. Only when nothing matches do we retry with the spaced
	// Jyutping form.
	effectiveQuery := trimmed
	entries, err := s.repo.Search(ctx, SearchQuery{
		Query:    trimmed,
		Register: register,
		WordType: wordType,
		Limit:    limit,
		Common:   q.Common,
		Reading:  reading,
	})
	if err != nil {
		return SearchResult{}, err
	}
	// Without a type filter, a Jyutping form that differs only in case and spacing
	// is the same search again. With one, the retry switches to prefixes.
	sameAsTyped := strings.EqualFold(normalized, strings.Join(strings.Fields(trimmed), " "))
	retry := len(entries) == 0 && isJyutping && (wordType != "" || !sameAsTyped)
	// Spaced words that had to be split further are counted as typed, unless retried.
	partsSplit := isJyutping && !sameAsTyped && len(strings.Fields(trimmed)) > 1
	// With a type filter the first search matches whole words, so the count does too.
	countPrefix := jyutpingPrefix && !partsSplit && wordType == ""
	if retry && partsSplit && (register != "" || wordType != "" || q.Common) {
		// Words the dictionary has, only not under these filters, are not Jyutping.
		// They are matched as prefixes, like the unfiltered search for them.
		typed, err := s.repo.CountTypes(ctx, SearchQuery{Query: trimmed, JyutpingPrefix: true})
		if err != nil {
			return SearchResult{}, fmt.Errorf("counting the typed words: %w", err)
		}
		retry = typed.Total == 0
	}
	if retry {
		effectiveQuery, countPrefix = normalized, jyutpingPrefix
		entries, err = s.repo.Search(ctx, SearchQuery{
			Query:          normalized,
			Register:       register,
			WordType:       wordType,
			Limit:          limit,
			Common:         q.Common,
			JyutpingPrefix: jyutpingPrefix,
			Reading:        reading,
		})
		if err != nil {
			return SearchResult{}, err
		}
	}

	// The search matches at least what CountTypes counts, apart from the type
	// filter, so without one there is nothing to count.
	if len(entries) == 0 && wordType == "" {
		return buildSearchResult(trimmed, wordType, nil, TypeCounts{}), nil
	}

	counts, err := s.repo.CountTypes(ctx, SearchQuery{
		Query:          effectiveQuery,
		Register:       register,
		Common:         q.Common,
		JyutpingPrefix: countPrefix,
	})
	if err != nil {
		return SearchResult{}, err
	}

	return buildSearchResult(trimmed, wordType, entries, counts), nil
}

// baseForm picks the base word to search along with key, or "". It looks at the whole
// dictionary, so filters and limit do not change the choice.
func (s *serviceImpl) baseForm(ctx context.Context, key string, isJyutping bool) (string, error) {
	candidates := baseForms(key)
	if len(candidates) == 0 {
		return "", nil
	}
	counts, err := s.repo.CountMeanings(ctx, append([]string{key}, candidates...))
	if err != nil {
		return "", fmt.Errorf("counting word forms: %w", err)
	}
	// Jyutping that no meaning mentions is not an English word.
	if typed := counts[0]; typed.Exact >= minTypedMeanings || isJyutping && typed.Mentions == 0 {
		return "", nil
	}
	for i, c := range counts[1:] {
		if c.Exact > 0 && c.Mentions <= maxBaseMentions {
			return candidates[i], nil
		}
	}
	return "", nil
}

// searchForms searches the typed word together with q.BaseForm.
func (s *serviceImpl) searchForms(ctx context.Context, q SearchQuery) (SearchResult, error) {
	entries, err := s.repo.Search(ctx, q)
	if err != nil {
		return SearchResult{}, fmt.Errorf("searching word forms: %w", err)
	}
	counts, err := s.repo.CountTypes(ctx, q)
	if err != nil {
		return SearchResult{}, fmt.Errorf("counting word form types: %w", err)
	}
	result := buildSearchResult(q.Query, q.WordType, entries, counts)
	result.BaseForm = q.BaseForm
	return result, nil
}

// searchWildcard runs the explicit-pattern search path, a few at a time.
func (s *serviceImpl) searchWildcard(ctx context.Context, query, collapsed, pattern, register, wordType string, limit int, common bool) (SearchResult, error) {
	release, err := s.wildcards.acquire(ctx)
	if err != nil {
		return SearchResult{}, err
	}
	defer release()

	entries, counts, err := s.repo.SearchWildcard(ctx, SearchQuery{
		Query:           collapsed,
		Register:        register,
		WordType:        wordType,
		Limit:           limit,
		Common:          common,
		WildcardPattern: pattern,
	})
	if err != nil {
		return SearchResult{}, fmt.Errorf("searching wildcard pattern: %w", err)
	}
	return buildSearchResult(query, wordType, entries, counts), nil
}

// buildSearchResult assembles a SearchResult from entries and counts, applying
// the nil->empty-slice guarantee and the word-type-aware total. Without a type
// filter the total is never less than the number of entries returned.
func buildSearchResult(query, wordType string, entries []Entry, counts TypeCounts) SearchResult {
	if entries == nil {
		entries = []Entry{}
	}
	if counts.ByType == nil {
		counts.ByType = map[string]int{}
	}
	total := max(counts.Total, len(entries))
	if wordType != "" {
		total = counts.ByType[wordType]
	}
	return SearchResult{
		Query:      query,
		Total:      total,
		Entries:    entries,
		TypeCounts: counts.ByType,
		Untyped:    counts.Untyped,
	}
}

// GetByID validates the ID and fetches a single dictionary entry.
func (s *serviceImpl) GetByID(ctx context.Context, id string) (*Entry, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.GetByID(ctx, trimmed)
}

// ListWords validates pagination and filter parameters and returns a paginated list of entries.
func (s *serviceImpl) ListWords(ctx context.Context, q ListQuery) (ListResult, error) {
	register, err := normalizeRegister(q.Register)
	if err != nil {
		return ListResult{}, err
	}
	wordType, err := normalizeWordType(q.WordType)
	if err != nil {
		return ListResult{}, err
	}

	limit := clampLimit(q.Limit)
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}

	entries, total, err := s.repo.List(ctx, ListQuery{
		Register: register,
		WordType: wordType,
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		return ListResult{}, err
	}
	if entries == nil {
		entries = []Entry{}
	}

	return ListResult{
		Total:   total,
		Limit:   limit,
		Offset:  offset,
		Entries: entries,
	}, nil
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return defaultSearchLimit
	}
	if limit > maxSearchLimit {
		return maxSearchLimit
	}
	return limit
}

func normalizeWordType(raw string) (string, error) {
	t := strings.ToLower(strings.TrimSpace(raw))
	if t != "" && !IsWordType(t) {
		return "", ErrInvalidInput
	}
	return t, nil
}

func normalizeRegister(raw string) (string, error) {
	register := strings.ToLower(strings.TrimSpace(raw))
	if register != "" && register != "spoken" && register != "formal" && register != "both" {
		return "", ErrInvalidInput
	}
	return register, nil
}
