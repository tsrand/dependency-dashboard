package filter

type Dependency struct {
	ProjectID  uint
	Name       *string
	MinScore   *float32
	Pagination Pagination
}
