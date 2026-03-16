package compdata

type signable interface {
	SignUp() bool
}

type printable interface {
	print() string
}

type courseable interface {
	signable
	printable
}
