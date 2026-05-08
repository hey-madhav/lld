package main

import (
	"fmt"
	"time"
)

func unbufferedChan() {
	ch := make(chan int)

	go func() {
		ch <- 42
	}()

	val := <-ch
	fmt.Println(val)
}

func bufferedChan(capacity int) {
	ch := make(chan int, capacity)

	ch <- 1
	ch <- 2

	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

func producer(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i
		fmt.Println("Produced:", i)
	}

	close(ch)
}

func consumer(ch chan int) {
	for val := range ch {
		fmt.Println("Consumed:", val)
		time.Sleep(time.Millisecond * 1000)
	}
}

func main() {
	ch := make(chan int)

	go producer(ch)
	consumer(ch)
}