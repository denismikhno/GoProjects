package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите выражение (например: 5 * 3): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input) // убираем пробелы и перевод строки

	// Разбиваем строку на три части: число, операция, число
	parts := strings.Fields(input)
	if len(parts) != 3 {
		fmt.Println("Ошибка: нужен формат «число операция число»")
		return
	}

	// Превращаем строки в числа (float, чтобы работало и с дробями)
	a, err1 := strconv.ParseFloat(parts[0], 64)
	b, err2 := strconv.ParseFloat(parts[2], 64)
	if err1 != nil || err2 != nil {
		fmt.Println("Ошибка: это не числа")
		return
	}

	var result float64
	switch parts[1] {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			fmt.Println("Ошибка: деление на ноль!")
			return
		}
		result = a / b
	default:
		fmt.Println("Неизвестная операция:", parts[1])
		return
	}

	fmt.Printf("Результат: %g %s %g = %g\n", a, parts[1], b, result)

	fmt.Println("Нажмите Enter для выхода...")
	fmt.Scanln() // пауза, чтобы окно не закрылось
}
