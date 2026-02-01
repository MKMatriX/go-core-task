package main

import (
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func TestCreateRandomSlice(t *testing.T) {
	s := createRandomSlice()
	if len(s) != 10 {
		t.Errorf("createRandomSlice(): длина слайса не равна 10, а %d", len(s))
	}
	for _, num := range s {
		if num < 0 || num > 99 {
			t.Errorf("createRandomSlice(): число %d выходит за пределы [0, 99]", num)
		}
	}
}

func TestSliceExample(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evenSlice := sliceExample(s)
	expectedEven := []int{2, 4, 6, 8, 10}
	if !slices.Equal(evenSlice, expectedEven) {
		t.Errorf(
			"SliceExample(): Не удалось оставить только четные %v, а получилось %v",
			expectedEven,
			evenSlice)
	}
}

func TestAddElements(t *testing.T) {
	s := createRandomSlice()
	newElement := rand.Intn(100)
	newSlice := addElements(s, newElement)
	if len(newSlice) != len(s)+1 {
		t.Errorf("addElements(): длина нового слайса не увеличилась на 1")
	}
	if newSlice[len(newSlice)-1] != newElement {
		t.Errorf("addElements(): последний элемент нового слайса не равен добавленному числу")
	}
}

func TestCopySlice(t *testing.T) {
	s := createRandomSlice()
	copiedSlice := copySlice(s)
	if !reflect.DeepEqual(s, copiedSlice) {
		t.Errorf("copySlice(): копия слайса не равна оригиналу")
	}
	// Изменение копии не должно влиять на оригинал
	copiedSlice[0] = -1
	if s[0] == -1 {
		t.Errorf("copySlice(): изменение копии повлияло на оригинал")
	}
}

func TestRemoveElement(t *testing.T) {
	s := createRandomSlice()
	indexToRemove := rand.Intn(len(s))
	newSliceAfterRemove := removeElement(s, indexToRemove)
	if len(newSliceAfterRemove)+1 != len(s) {
		t.Errorf("removeElement(): длина нового слайса не уменьшилась на 1")
	}
	if indexToRemove < len(newSliceAfterRemove) && newSliceAfterRemove[indexToRemove] == s[indexToRemove] {
		t.Errorf("removeElement(): элемент по индексу %d остался в слайсе", indexToRemove)
	}
}
