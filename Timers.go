package main

import (
	"fmt"
	"time"
)

func longOperation() {
	fmt.Println("Начало работы...")
	time.Sleep(2 * time.Second) // долгое действие
	fmt.Println("Операция завершена!")
}

func main() {
	timer := time.NewTimer(1 * time.Second)
	done := make(chan bool)

	go func() {
		longOperation()
		done <- true
	}()

	select {
	case <-done:
		fmt.Println("Успешно завершено")
	case <-timer.C:
		fmt.Println("Прервано по таймауту")
	}
}
