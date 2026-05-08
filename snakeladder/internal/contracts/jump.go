package contracts

type Jump interface {
	GetStart() int
	GetEnd() int
}