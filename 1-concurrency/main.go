package main

import (
	"fmt"
	"math/rand"
)

func main() {
	producerChannel := make(chan int)
	consumerChannel := make(chan int)

	go producer(producerChannel)
	go consumer(producerChannel, consumerChannel)

	for v := range consumerChannel {
		fmt.Println(v)
	}
}

func producer(out chan int) {
	defer close(out)
	for i := 0; i < 10; i++ {
		out <- rand.Intn(101)
	}
}

func consumer(in chan int, out chan int) {
	defer close(out)
	for v := range in {
		out <- v * v
	}
}
