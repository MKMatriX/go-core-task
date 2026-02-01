package main

import "fmt"

func findIntersection(a, b []int) (bool, []int) {
	// Создаем карту для хранения элементов первого слайса
	elementsA := make(map[int]bool)
	for _, num := range a {
		elementsA[num] = true
	}

	// Пересечения будем хранить в этом слайсе
	intersection := []int{}

	// Проверяем наличие каждого элемента второго слайса в карте первого слайса
	// сохраняем порядок элементов из второго слайса
	for _, num := range b {
		if elementsA[num] {
			intersection = append(intersection, num)
		}
	}

	// Если есть пересечения, возвращаем true и пересечения, иначе false и пустой слайс
	return len(intersection) > 0, intersection
}

func main() {
	slice1 := []int{65, 3, 58, 678, 64}
	slice2 := []int{64, 2, 3, 43}

	expected := []int{64, 3}
	haveIntersect, missingElements := findIntersection(slice1, slice2)

	fmt.Println(slice1, "- slice 1")
	fmt.Println(slice2, "- slice 2")
	fmt.Println(missingElements, "- find intersecting elements function result and have intersection is", haveIntersect)
	fmt.Println(expected, "- expected result")
}
