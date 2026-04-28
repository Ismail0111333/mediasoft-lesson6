package main

import "fmt"

// Поведение закрытого канала
func main() {
	ch := make(chan int, 3)

	ch <- 10
	ch <- 20
	ch <- 30
	close(ch) // закрываем канал — отправить больше нельзя, читать можно

	fmt.Println("Читаем из закрытого канала:")
	fmt.Println(<-ch) // 10
	fmt.Println(<-ch) // 20
	fmt.Println(<-ch) // 30

	// Канал пуст и закрыт — получаем zero-value (0) и false
	val, ok := <-ch
	fmt.Printf("После всего: val=%d, ok=%v\n", val, ok)

	// ЭТО ВЫЗОВЕТ PANIC (закомментировано для безопасности):
	// close(ch)      // panic: close of closed channel
	// ch <- 100       // panic: send on closed channel
}
