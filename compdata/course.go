package compdata

import (
	"fmt"
)

type Course struct {
	Id          int
	Name        string
	Description string
	Duration    float32
	Instructor  Instructor
}

func (c Course) String() string {
	return fmt.Sprintf("Course: {\n  ID: %d,\n  Name: %s,\n  Description: %s,\n  Duration: %.2f,\n  Instructor: %s\n}", c.Id, c.Name, c.Description, c.Duration, c.Instructor)
}

func (c Course) SignUp() bool {
	fmt.Printf("Signing up for course: %s\n", c.Name)
	return true
}
