package main

import (
	"fmt"
	"math/rand"
)

// 1. Создаем слайс целых чисел originalSlice, содержащий 10 произвольных значений, которые генерируются случайным образом
func createRandomSlice() []int {
	s := make([]int, 10)
	for i := range s {
		s[i] = rand.Intn(100) // Случайные числа от 0 до 99
	}
	return s
}

// 2. Функция sliceExample принимает слайс и возвращает новый слайс, содержащий только четные числа из исходного слайса
func sliceExample(s []int) []int {
	var evenSlice []int
	for _, num := range s {
		if num%2 == 0 {
			evenSlice = append(evenSlice, num) // как вариант можно, конечно сделать копию такой же capacity, чтобы не копировать при добавлении
		}
	}

	// // иначе capacity больше чем хотелось бы, но вообще не обязательно
	// evenSliceCap := make([]int, len(evenSlice))
	// copy(evenSliceCap, evenSlice)
	// return evenSliceCap

	return evenSlice
}

// 3. Функция addElements принимает слайс и число. Функция должна добавлять это число в конец слайса и возвращать новый слайс
func addElements(s []int, num int) []int {
	return append(s, num) // очевидно...
}

// 4. Функция copySlice принимает слайс и возвращает его копию. Убедитесь, что изменения в оригинальном слайсе не влияют на его копию
func copySlice(s []int) []int {
	copyS := make([]int, len(s))
	copy(copyS, s)
	return copyS
}

// 5. Функция removeElement принимает слайс и индекс элемента, который нужно удалить. Функция должна возвращать новый слайс без элемента по указанному индексу
func removeElement(s []int, index int) []int {
	copyS := make([]int, len(s)-1)
	copy(copyS, s[:index])
	copy(copyS[index:], s[index+1:])
	return copyS
}

// 6. Напишите main функцию, в которой протестируете все вышеописанные функции. Выведите результаты на экран.
func main() {
	originalSlice := createRandomSlice()
	fmt.Println(originalSlice, "\t- original slice")

	evenSlice := sliceExample(originalSlice)
	fmt.Println(evenSlice, "\t\t- only even numbers")

	newElement := rand.Intn(100)
	newSlice := addElements(originalSlice, newElement)
	fmt.Println(newSlice, "- new slice after adding element", newElement)

	copiedSlice := copySlice(originalSlice)
	fmt.Println(copiedSlice, "\t- copied slice")

	indexToRemove := rand.Intn(10)
	newSliceAfterRemove := removeElement(originalSlice, indexToRemove)
	fmt.Println(
		newSliceAfterRemove,
		"\t- new slice after removing element at index:",
		indexToRemove,
		"value:",
		originalSlice[indexToRemove])

	fmt.Println(copiedSlice, "\t- copied slice is still the same")
}
