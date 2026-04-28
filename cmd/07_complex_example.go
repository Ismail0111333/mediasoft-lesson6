package main

import (
	"context"
	"fmt"
	"time"
)

// worker обрабатывает задания из канала jobs и отправляет результат в results
func worker(ctx context.Context, id int, jobs <-chan int, results chan<- int) {
	for {
		select {
		case <-ctx.Done():
			// Контекст отменён — выходим
			fmt.Printf("Worker %d: завершаюсь (%v)\n", id, ctx.Err())
			return
		case job, ok := <-jobs:
			if !ok {
				// Канал jobs закрыт — выходим
				return
			}
			fmt.Printf("Worker %d: обрабатываю задание %d\n", id, job)
			time.Sleep(150 * time.Millisecond) // имитация работы
			results <- job * 2
		}
	}
}

func main() {
	fmt.Println("=== Комплексный пример: воркеры + контекст + каналы ===")

	// Контекст с таймаутом 1 секунда
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	jobs := make(chan int, 5)    // канал заданий с буфером
	results := make(chan int, 5) // канал результатов

	// Запускаем 3 воркера
	for i := 1; i <= 3; i++ {
		go worker(ctx, i, jobs, results)
	}

	// Отправляем задания в отдельной горутине
	go func() {
		for i := 1; i <= 8; i++ {
			select {
			case jobs <- i:
				fmt.Printf("Отправлено задание %d\n", i)
			case <-ctx.Done():
				fmt.Println("Контекст отменён, прекращаю отправку")
				close(jobs)
				return
			}
		}
		close(jobs)
	}()

	// Собираем результаты
	count := 0
	for count < 8 {
		select {
		case res := <-results:
			fmt.Printf("Получен результат: %d\n", res)
			count++
		case <-ctx.Done():
			fmt.Println("Таймаут! Контекст отменён.")
			return
		}
	}

	fmt.Println("Все задания обработаны!")
}
