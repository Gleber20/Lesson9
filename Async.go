package main

import (
	"fmt"
	"time"
)

func loadData(id int, ch chan<- string) {
	time.Sleep(time.Duration(id) * time.Second)
	ch <- fmt.Sprintf("Результат %d", id)
}

func main() {
	ch := make(chan string, 3)

	for i := 1; i <= 3; i++ {
		go loadData(i, ch)
	}

	for i := 1; i <= 3; i++ {
		fmt.Println(<-ch)
	}
}
