package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// 1. Background и TODO — базовые пустые контексты
	fmt.Println("=== context.Background() и context.TODO() ===")
	ctxBg := context.Background()
	ctxTodo := context.TODO()
	fmt.Printf("Background: %v\n", ctxBg)
	fmt.Printf("TODO: %v\n", ctxTodo)

	// 2. WithCancel — отмена по команде
	fmt.Println("\n=== WithCancel (ручная отмена) ===")
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		<-ctx.Done() // ждём сигнал отмены
		fmt.Println("Горутина: получила отмену! Причина:", ctx.Err())
	}()

	time.Sleep(50 * time.Millisecond)
	cancel() // отправляем сигнал отмены
	time.Sleep(50 * time.Millisecond)

	// 3. WithDeadline — отмена к точному времени
	fmt.Println("\n=== WithDeadline ===")
	deadline := time.Now().Add(200 * time.Millisecond)
	ctxDead, cancelDead := context.WithDeadline(context.Background(), deadline)
	defer cancelDead()

	<-ctxDead.Done()
	fmt.Println("Дедлайн истёк:", ctxDead.Err())

	// 4. WithTimeout — отмена через интервал
	fmt.Println("\n=== WithTimeout ===")
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancelTimeout()

	<-ctxTimeout.Done()
	fmt.Println("Таймаут истёк:", ctxTimeout.Err())

	// 5. WithValue — передача данных
	fmt.Println("\n=== WithValue ===")
	type key string
	ctxVal := context.WithValue(context.Background(), key("user"), "Alice")
	ctxVal = context.WithValue(ctxVal, key("role"), "admin")

	fmt.Println("user:", ctxVal.Value(key("user")))
	fmt.Println("role:", ctxVal.Value(key("role")))
}
