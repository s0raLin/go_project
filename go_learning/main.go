package main

import (
	"fmt"
	"math/rand"
	"time"
)

// complete this function
func sender(data []int) <-chan int {
	ch := make(chan int)
	for _, item := range data {
		ch <- item
	}
	close(ch)
	return ch
}

// DO NOT change the code bellow
func receiver(ch <-chan int) {
	for val := range ch {
		fmt.Print(val)
	}
}

func main() {
	var length int
	fmt.Scanln(&length)
	data := randomizer(length)

	ch := sender(data)

	if !isReceiver(ch) {
		fmt.Println("channel should be read-only")
		return
	}
	go receiver(ch)

	time.Sleep(time.Second)
}
