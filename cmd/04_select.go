package main

import (
	"fmt"
	"time"
)

func main() {
	// Пример 1: select с несколькими каналами
	fmt.Println("=== Select: ждём первый канал ===")
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch1 <- "медленный"
	}()
	go func() {
		time.Sleep(20 * time.Millisecond)
		ch2 <- "быстрый"
	}()

	// select выберет тот канал, который готов первым
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("Из ch1:", msg)
		case msg := <-ch2:
			fmt.Println("Из ch2:", msg)
		}
	}

	// Пример 2: Неблокирующий select (с default)
	fmt.Println("\n=== Неблокирующий select ===")
	ch := make(chan int, 1)
	ch <- 42

	// Канал полон — default НЕ сработает
	select {
	case val := <-ch:
		fmt.Println("Прочитали:", val)
	default:
		fmt.Println("Канал пуст")
	}

	// Канал пуст — сработает default
	select {
	case val := <-ch:
		fmt.Println("Прочитали:", val)
	default:
		fmt.Println("Канал действительно пуст!")
	}
}
