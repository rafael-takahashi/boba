package status

type Status struct {
	Mode  string
	Left  string
	Right string
}

type Statuser interface {
	Status() Status
}
