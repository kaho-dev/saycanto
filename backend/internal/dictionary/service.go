package dictionary

import (
	"context"
	"strings"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 50
)

// Service defines business operations for the dictionary feature.
type Service interface {
	Search(ctx context.Context, q SearchQuery) (SearchResult, error)
	GetByID(ctx context.Context, id string) (*Entry, error)
	ListWords(ctx context.Context, q ListQuery) (ListResult, error)
}

type serviceImpl struct {
	repo Repository
}

// NewService constructs a dictionary Service with an injected Repository.
func NewService(repo Repository) Service {
	return &serviceImpl{repo: repo}
}

// Search normalizes the query, enforces limits, and delegates to the repository.
func (s *serviceImpl) Search(ctx context.Context, q SearchQuery) (SearchResult, error) {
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

	// Explicit wildcards (*, ?) take a separate LIKE path over the stored
	// English/Jyutping text. Han and wildcard-free queries fall through unchanged.
	if isWildcardQuery(trimmed) {
		pattern, ok := translateWildcard(trimmed)
		if !ok {
			return SearchResult{}, ErrInvalidPattern
		}
		return s.searchWildcard(ctx, trimmed, pattern, register, wordType, limit, q.Common)
	}

	// Compact and tone-less Jyutping ("mgoi", "m4goi1", "m goi", "nei hou") is
	// normalised to spaced syllables and matched with prefix FTS so tone-less
	// syllables find their stored toned forms. English queries are left alone.
	normalized, jyutpingPrefix, isJyutping := classifyJyutping(trimmed)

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
	})
	if err != nil {
		return SearchResult{}, err
	}
	if len(entries) == 0 && isJyutping {
		effectiveQuery = normalized
		entries, err = s.repo.Search(ctx, SearchQuery{
			Query:          normalized,
			Register:       register,
			WordType:       wordType,
			Limit:          limit,
			Common:         q.Common,
			JyutpingPrefix: jyutpingPrefix,
		})
		if err != nil {
			return SearchResult{}, err
		}
	}

	counts, err := s.repo.CountTypes(ctx, SearchQuery{
		Query:          effectiveQuery,
		Register:       register,
		Common:         q.Common,
		JyutpingPrefix: jyutpingPrefix,
	})
	if err != nil {
		return SearchResult{}, err
	}

	return buildSearchResult(trimmed, wordType, entries, counts), nil
}

// searchWildcard runs the explicit-pattern search path: a parameterized, escaped
// LIKE query with register/word-type filters, and counts consistent with it.
func (s *serviceImpl) searchWildcard(ctx context.Context, query, pattern, register, wordType string, limit int, common bool) (SearchResult, error) {
	wq := SearchQuery{
		Query:           query,
		Register:        register,
		WordType:        wordType,
		Limit:           limit,
		Common:          common,
		Wildcard:        true,
		WildcardPattern: pattern,
	}
	entries, err := s.repo.Search(ctx, wq)
	if err != nil {
		return SearchResult{}, err
	}
	counts, err := s.repo.CountTypes(ctx, SearchQuery{
		Query:           query,
		Register:        register,
		Common:          common,
		Wildcard:        true,
		WildcardPattern: pattern,
	})
	if err != nil {
		return SearchResult{}, err
	}
	return buildSearchResult(query, wordType, entries, counts), nil
}

// buildSearchResult assembles a SearchResult from entries and counts, applying
// the nil->empty-slice guarantee and the word-type-aware total.
func buildSearchResult(query, wordType string, entries []Entry, counts TypeCounts) SearchResult {
	if entries == nil {
		entries = []Entry{}
	}
	if counts.ByType == nil {
		counts.ByType = map[string]int{}
	}
	total := counts.Total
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
