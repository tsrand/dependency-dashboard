package filter

type Project struct {
	Name       *string
	MinScore   *float32
	Pagination Pagination
}

// Pagination common fields required for data pagination.
type Pagination struct {
	From uint64
	Size uint64
	Sort string
}
