package main

import (
	"fmt"
	"math/rand"
)

func generator(randChan chan int) {
	randChan <- rand.Intn(100)
}

func main() {
	randChan := make(chan int)
	go generator(randChan)
	randomNumber := <-randChan
	fmt.Println("Случайное число из канала", randomNumber)
}
