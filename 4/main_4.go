package main

import "fmt"

// this is O(n+m)
func findMissingElements(slice1, slice2 []string) []string {
	// Создаем карту для хранения элементов второго слайса
	elementsMap := make(map[string]bool)
	for _, elem := range slice2 {
		elementsMap[elem] = true
	}

	// Ищем элементы, которые есть в первом слайсе, но нет во втором
	var missingElements []string
	for _, elem := range slice1 {
		if !elementsMap[elem] {
			missingElements = append(missingElements, elem)
		}
	}

	return missingElements
}

// okey this is O(n*m) but is more intuitive and consumes less memory
func findMissingElementsOn2(slice1, slice2 []string) []string {
	// Ищем элементы, которые есть в первом слайсе, но нет во втором
	var missingElements []string
	var found bool
	for _, elem := range slice1 {
		found = false
		for _, elem2 := range slice2 {
			if elem == elem2 {
				found = true
			}
		}
		if !found {
			missingElements = append(missingElements, elem)
		}
	}

	return missingElements
}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	expected := []string{"apple", "cherry", "43", "lead", "gno1"}
	missingElements := findMissingElements(slice1, slice2)

	fmt.Println(slice1, "- slice 1")
	fmt.Println(slice2, "- slice 2")
	fmt.Println(missingElements, "- find missing elements function result")
	fmt.Println(expected, "- expected result")
}
