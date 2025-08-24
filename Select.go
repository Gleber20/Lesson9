package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(500 * time.Millisecond)
		ch1 <- "Данные из канала 1"
	}()

	go func() {
		time.Sleep(1 * time.Second)
		ch2 <- "Данные из канала 2"
	}()

	select {
	case msg1 := <-ch1:
		fmt.Println(msg1)
	case msg2 := <-ch2:
		fmt.Println(msg2)
	case <-time.After(800 * time.Millisecond): // таймаут
		fmt.Println("Timeout!")
	}
}
