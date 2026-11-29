package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Калькулятор ===")
	fmt.Println("Доступные операции: AVG (среднее), SUM (сумма), MED (медиана)")

	// Ввод операции
	fmt.Print("Введите операцию: ")
	opStr, _ := reader.ReadString('\n')
	opStr = strings.ToUpper(strings.TrimSpace(opStr))
	op := Operation(opStr)

	if op != OpAvg && op != OpSum && op != OpMed {
		fmt.Printf("Ошибка: неизвестная операция %q. Допустимо: AVG, SUM, MED\n", opStr)
		os.Exit(1)
	}

	// Ввод чисел
	fmt.Print("Введите числа через запятую (например 2, 10, 9): ")
	numsStr, _ := reader.ReadString('\n')
	numsStr = strings.TrimSpace(numsStr)

	numbers, err := ParseNumbers(numsStr)
	if err != nil {
		fmt.Printf("Ошибка при разборе чисел: %v\n", err)
		os.Exit(1)
	}

	// Расчёт
	result, err := Calculate(op, numbers)
	if err != nil {
		fmt.Printf("Ошибка при расчёте: %v\n", err)
		os.Exit(1)
	}

	// Вывод
	label := map[Operation]string{
		OpAvg: "Среднее",
		OpSum: "Сумма",
		OpMed: "Медиана",
	}[op]

	fmt.Printf("\nОперация: %s\n", op)
	fmt.Printf("Числа:   %v\n", numbers)
	fmt.Printf("Результат (%s): %v\n", label, result)
}
