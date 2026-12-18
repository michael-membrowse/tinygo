package main

import "time"

func main() {
	for {
		println("hello world! This longer message tests the firmware size report.")
		time.Sleep(time.Second)
	}
}
