package main

import (
	"fmt"
	"time"
)

// Функция для чтения чисел из канала и возведения их в куб
func cubeNumbers(in <-chan uint8, out chan<- float64) {
	for {
		num := float64(<-in)
		out <- num * num * num
	}
}

func main() {
	inChan := make(chan uint8)
	outChan := make(chan float64)
	done := make(chan bool)

	go cubeNumbers(inChan, outChan)

	go func() {
		for i := range 10 {
			inChan <- uint8(i)
			fmt.Println("Sent:", i)
			time.Sleep(100 * time.Millisecond)
			fmt.Println("Received:", <-outChan)
		}
		done <- true
	}()

	<-done
}
