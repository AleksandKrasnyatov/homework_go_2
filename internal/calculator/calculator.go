package calculator

import "errors"

// Блок calculator — объединяющая задача.
// Здесь нужно закрепить:
// int, string operation, switch, if, error,
// целочисленное деление и остаток от деления.

// Calculate выполняет арифметическую операцию над двумя int-числами.
func Calculate(a, b int, operation string) (int, error) {
	switch operation {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, errors.New("divider is zero")
		}
		return a / b, nil
	case "%":
		if b == 0 {
			return 0, errors.New("divider is zero")
		}
		return a % b, nil
	}
	return 0, errors.New("invalid operation")
}
