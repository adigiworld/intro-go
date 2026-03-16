package routchanl

import (
	"fmt"
	"time"
)

func printMessage(message string, channel chan string) {
	// This function can be used to print messages to the console
	// You can implement your message printing logic here.
	for i := 0; i < 10; i++ {
		fmt.Printf("%d: %s\n", i+1, message)
		time.Sleep(500 * time.Millisecond) // Sleep for 500 milliseconds
	}
	channel <- "Done!" // Send a message to the channel when done
}

func RoutineAndChannel() {
	var channel = make(chan string)
	go printMessage("Hello from the Go routine!", channel)
	// go printMessage("Go routines and channels are powerful tools for concurrent programming.")

	// Wait for the goroutine to finish
	result := <-channel
	fmt.Println(result)
}
