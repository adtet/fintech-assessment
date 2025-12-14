package utils

import (
	"time"
)


func DateTimeNow()string{

	// Get the current date and time
	currentTime := time.Now()

	// Format the date and time as a string
	currentTimeString := currentTime.Format("2006-01-02 15:04:05")

	return currentTimeString
}
