package main

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
)

func printTypes(intDec, intOct, intHex int, floatVal float64, strVal string, boolVal bool, complexVal complex64) {
	// Определяем тип каждой переменной и выводим его на экран
	fmt.Printf("Тип intDec: %T\n", intDec)
	fmt.Printf("Тип intOct: %T\n", intOct)
	fmt.Printf("Тип intHex: %T\n", intHex)
	fmt.Printf("Тип floatVal: %T\n", floatVal)
	fmt.Printf("Тип strVal: %T\n", strVal)
	fmt.Printf("Тип boolVal: %T\n", boolVal)
	fmt.Printf("Тип complexVal: %T\n", complexVal)
}

func makeAllString(intDec, intOct, intHex int, floatVal float64, strVal string, boolVal bool, complexVal complex64) string {
	// Преобразуем все переменные в строковый тип
	strInt1 := strconv.Itoa(intDec)
	strInt2 := strconv.Itoa(intOct)
	strInt3 := strconv.Itoa(intHex)
	strFloat := fmt.Sprintf("%1.5f", floatVal) // so inserting go-2024 would look nicer although isn't it 2026 already
	strBool := strconv.FormatBool(boolVal)
	strComplex := fmt.Sprintf("%v", complexVal)

	// объединяем их в одну строку
	allStrings := []string{strInt1, strInt2, strInt3, strFloat, strVal, strBool, strComplex}
	return strings.Join(allStrings, ", ")
}

func saltyRunes(combinedStr string) []rune {
	// Преобразуем эту строку в срез рун
	runeSlice := []rune(combinedStr)

	// Добавляем соль "go-2024" в середину и хэшируем его SHA256
	salt := []rune("go-2024")
	fullRunes := make([]rune, len(runeSlice)+len(salt))
	copy(fullRunes, runeSlice[:len(runeSlice)/2])
	copy(fullRunes[len(runeSlice)/2:], salt)
	copy(fullRunes[len(runeSlice)/2+len(salt):], runeSlice[len(runeSlice)/2:])
	return fullRunes
}

func hash(fullString string) [32]byte {
	return sha256.Sum256([]byte(fullString))
}

func main() {
	// Создаем переменные различных типов данных, все как везде
	intDec := 42   // жизни
	intOct := 052  // смерти
	intHex := 0x2a // и вообще
	floatVal := 2.17
	strVal := "task 1"
	boolVal := true
	var complexVal complex64 = 1 + 2i // неожиданно, в базовом го есть комплексные числа первого порядка.
	// впрочем не думаю что комплексные числа более высоких порядков интересны кому-то кроме математиков
	// у меня по умолчанию это не complex64, а complex128

	printTypes(intDec, intOct, intHex, floatVal, strVal, boolVal, complexVal)

	combinedStr := makeAllString(intDec, intOct, intHex, floatVal, strVal, boolVal, complexVal)

	fmt.Println(combinedStr)

	fullRunes := saltyRunes(combinedStr)
	fmt.Println(fullRunes)

	fullString := string(fullRunes)
	fmt.Println(fullString)

	hash := hash(fullString)

	// Выводим результат %x provides hex encoding.
	fmt.Printf("Хэш SHA256: %x\n", hash)

	// ❯ echo -n "42, 42, 42, 2.17000,go-2024 task 1, true, (1+2i)" | shasum -a 256
	// 03bc8b3c0ce09bed6a10c13b3836aea8f7ac4f1c67b54ad4f801269b79d1e3e5  -
}
