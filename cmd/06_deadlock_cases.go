package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Как получить deadlock ===")

	// Случай 1: отправить в небуферизированный канал без получателя в main
	fmt.Println("1. Отправка без получателя в main:")
	fmt.Println("   ch := make(chan int)")
	fmt.Println("   ch <- 1  // deadlock — никто не читает")

	// Случай 2: читать из пустого канала в main
	fmt.Println("2. Чтение из пустого канала в main:")
	fmt.Println("   ch := make(chan int)")
	fmt.Println("   <-ch  // deadlock — никто не отправит")

	// Случай 3: взаимная блокировка (правильный порядок чтобы избежать)
	fmt.Println("\n3. Взаимная блокировка — ПРАВИЛЬНЫЙ вариант:")
	a := make(chan int)
	b := make(chan int)

	// Горутина 1: сначала отправляет в a, потом читает из b
	go func() {
		a <- 1
		x := <-b
		fmt.Println("Горутина 1 получила:", x)
	}()

	// Горутина 2: сначала читает из a, потом отправляет в b
	go func() {
		y := <-a
		fmt.Println("Горутина 2 получила:", y)
		b <- 2
	}()

	time.Sleep(200 * time.Millisecond)
	fmt.Println("OK — deadlock не случился")

	// КАК БЫЛО БЫ НЕПРАВИЛЬНО (deadlock):
	// go func() {
	//     a <- 1
	//     b <- 2  // некому прочитать из b → deadlock
	// }()
	// go func() {
	//     <-a
	//     <-b
	// }()
}
