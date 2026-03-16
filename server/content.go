package server

type Subject struct {
	Id    int
	Name  string
	Marks int
}

func GetSubjects() []Subject {
	return subjects
}

var subjects = []Subject{
	{Id: 1, Name: "Math", Marks: 90},
	{Id: 2, Name: "English", Marks: 88},
	{Id: 3, Name: "Geography", Marks: 86},
	{Id: 4, Name: "Computer Science", Marks: 92},
	{Id: 5, Name: "Science", Marks: 85},
	{Id: 6, Name: "History", Marks: 80},
}
