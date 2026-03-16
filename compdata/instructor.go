package compdata

import "fmt"

type Instructor struct {
	Id        int
	FirstName string
	LastName  string
	Age       int
	Point     float64
}

func (i Instructor) String() string {
	return fmt.Sprintf("Instructor: {\n  ID: %d,\n  Name: %s %s,\n  Age: %d,\n  Point: %.2f,\n}", i.Id, i.FirstName, i.LastName, i.Age, i.Point)
}
