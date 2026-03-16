package compdata

import (
	"fmt"
	"time"
)

func Structure() {
	fmt.Println("Learning Complex data Structure")
	john := Instructor{
		Id:        1,
		FirstName: "John",
		LastName:  "Doe",
		Age:       30,
		Point:     50000,
	}
	goCourse := Course{
		Id:          101,
		Name:        "Go Programming",
		Description: "Learn Go programming from scratch",
		Duration:    40.5,
		Instructor:  john,
	}
	zigCourse := Course{
		Id:          101,
		Name:        "Zig Programming",
		Description: "Learn Zig programming from scratch",
		Duration:    40.5,
		Instructor:  john,
	}
	workshop := NewWorkshop(zigCourse, "Online", time.Now())

	var courses [2]signable
	courses[0] = goCourse
	courses[1] = workshop

	fmt.Printf("Instructor: %+v\n", john)
	for _, course := range courses {
		fmt.Printf("Course: %+v\n", course)
	}
	// fmt.Printf("Course: %+v\n", goCourse)
	// fmt.Printf("Workshop: %+v\n", workshop)
}
