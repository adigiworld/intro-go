package compdata

import "time"

type Workshop struct {
	Course
	Location string
	Date     time.Time
}

func NewWorkshop(course Course, location string, date time.Time) Workshop {
	return Workshop{
		Course:   course,
		Location: location,
		Date:     date,
	}
}
