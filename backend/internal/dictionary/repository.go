package dictionary

import "context"

// Repository defines persistence operations for dictionary entries (DIP).
type Repository interface {
	Search(ctx context.Context, q SearchQuery) ([]Entry, error)
	// CountTypes counts all matches of q.Query (and q.Register) per word type; q.WordType is ignored.
	CountTypes(ctx context.Context, q SearchQuery) (TypeCounts, error)
	// CountMeanings counts, unfiltered, the entries using each word, in the order given.
	CountMeanings(ctx context.Context, words []string) ([]MeaningCount, error)
	// SearchWildcard matches the * / ? pattern in q.Query and returns the best entries
	// plus per-type counts of all matches; q.WordType filters the entries, not the counts.
	SearchWildcard(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error)
	GetByID(ctx context.Context, id string) (*Entry, error)
	List(ctx context.Context, q ListQuery) ([]Entry, int, error)
}
