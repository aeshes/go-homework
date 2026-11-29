package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Operation — тип поддерживаемых операций
type Operation string

const (
	OpAvg Operation = "AVG"
	OpSum Operation = "SUM"
	OpMed Operation = "MED"
)

// ParseNumbers разбивает строку по запятым и преобразует в []float64
func ParseNumbers(input string) ([]float64, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, errors.New("пустая строка с числами")
	}

	parts := strings.Split(input, ",")
	numbers := make([]float64, 0, len(parts))

	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, fmt.Errorf("пустой элемент на позиции %d", i+1)
		}
		n, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return nil, fmt.Errorf("не удалось распарсить %q: %w", p, err)
		}
		numbers = append(numbers, n)
	}

	return numbers, nil
}

// Calculate выполняет операцию над числами
func Calculate(op Operation, numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("нет чисел для расчёта")
	}

	switch op {
	case OpSum:
		return sum(numbers), nil
	case OpAvg:
		return avg(numbers), nil
	case OpMed:
		return median(numbers), nil
	default:
		return 0, fmt.Errorf("неизвестная операция: %s", op)
	}
}

func sum(nums []float64) float64 {
	var total float64
	for _, n := range nums {
		total += n
	}
	return total
}

func avg(nums []float64) float64 {
	return sum(nums) / float64(len(nums))
}

func median(nums []float64) float64 {
	sorted := make([]float64, len(nums))
	copy(sorted, nums)
	sort.Float64s(sorted)

	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}
