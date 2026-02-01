package main

import (
	"fmt"
)

// StringIntMap структура, представляющая карту строк к целым числам.
type StringIntMap map[string]int

// Add добавляет новую пару "ключ-значение" в карту.
func (sm *StringIntMap) Add(key string, value int) {
	(*sm)[key] = value
}

// Remove удаляет элемент по ключу из карты.
func (sm *StringIntMap) Remove(key string) {
	delete((*sm), key)
}

// Copy возвращает новую карту, содержащую все элементы текущей карты.
func (sm *StringIntMap) Copy() map[string]int {
	newMap := make(map[string]int)
	for k, v := range *sm {
		newMap[k] = v
	}
	return newMap
}

// Exists проверяет, существует ли ключ в карте.
func (sm *StringIntMap) Exists(key string) bool {
	_, exists := (*sm)[key]
	return exists
}

// Get возвращает значение по ключу и булевый флаг, указывающий на успешность операции.
func (sm *StringIntMap) Get(key string) (int, bool) {
	val, exists := (*sm)[key]
	return val, exists
}

func main() {
	sm := &StringIntMap{}

	sm.Add("ichi", 1)
	sm.Add("ni", 2)
	sm.Add("san", 3)

	fmt.Println(sm, "created")

	copyMap := sm.Copy()
	fmt.Println(copyMap, "copied")

	sm.Remove("ichi")
	fmt.Println(sm, "removed ichi")

	fmt.Println(copyMap, "copy is still the same")

	fmt.Println("ni exists is", sm.Exists("ni"))
	fmt.Println("yon existence is", sm.Exists("yon"))

	val, exists := sm.Get("ni")
	fmt.Println("ni means", val, "in jap and it existence is", exists)
	_, exists = sm.Get("yon")
	fmt.Println("yon existence is", exists)
}
