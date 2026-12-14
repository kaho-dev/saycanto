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

	// Compact and tone-less Jyutping ("mgoi", "m4goi1", "m goi", "nei hou") is
	// normalised to spaced syllables and matched with prefix FTS so tone-less
	// syllables find their stored toned forms. English queries are left alone.
	normalized, jyutpingPrefix, isJyutping := classifyJyutping(trimmed)

	// Short ASCII queries ("a", "and", "to") match so many English words that
	// prefix ranking and type counting get slow. They take a fast path: exact
	// meanings first, prefix as a fallback, and no type-count breakdown.
	short := isShortASCIIQuery(trimmed) && wordType == ""

	// Search the query exactly as typed first, so normal English queries behave
	// exactly as before. Only when nothing matches do we retry with the spaced
	// Jyutping form (or, for a short query, with a plain prefix search).
	effectiveQuery := trimmed
	entries, err := s.repo.Search(ctx, SearchQuery{
		Query:     trimmed,
		Register:  register,
		WordType:  wordType,
		Limit:     limit,
		ExactOnly: short,
	})
	if err != nil {
		return SearchResult{}, err
	}
	if len(entries) == 0 {
		if short {
			entries, err = s.repo.Search(ctx, SearchQuery{
				Query:    trimmed,
				Register: register,
				WordType: wordType,
				Limit:    limit,
			})
			if err != nil {
				return SearchResult{}, err
			}
		} else if isJyutping {
			effectiveQuery = normalized
			entries, err = s.repo.Search(ctx, SearchQuery{
				Query:          normalized,
				Register:       register,
				WordType:       wordType,
				Limit:          limit,
				JyutpingPrefix: jyutpingPrefix,
			})
			if err != nil {
				return SearchResult{}, err
			}
		}
	}

	var counts TypeCounts
	if short {
		// The type breakdown would scan every whole-word match of a common word,
		// so short queries skip it and report the entries they actually return.
		counts = TypeCounts{Total: len(entries)}
	} else {
		counts, err = s.repo.CountTypes(ctx, SearchQuery{
			Query:          effectiveQuery,
			Register:       register,
			JyutpingPrefix: jyutpingPrefix,
		})
		if err != nil {
			return SearchResult{}, err
		}
	}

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
		Query:      trimmed,
		Total:      total,
		Entries:    entries,
		TypeCounts: counts.ByType,
		Untyped:    counts.Untyped,
	}, nil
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
