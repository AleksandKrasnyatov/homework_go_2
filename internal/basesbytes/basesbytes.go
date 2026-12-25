package basesbytes

import (
	"fmt"
)

// Блок basesbytes закрепляет системы счисления,
// byte как alias для uint8, форматирование чисел
// и простые операции с ASCII-байтами.
//
// В этом файле важно не просто получить правильные числа,
// а потренироваться записывать и выводить их в разных системах счисления.

// Decimal42 возвращает число 42 в десятичной записи.
func Decimal42() int {
	return 42
}

// Hex2A возвращает число 42 в шестнадцатеричной записи.
func Hex2A() int {
	return 0x2A
}

// Binary101010 возвращает число 42 в двоичной записи.
func Binary101010() int {
	return 0b101010
}

// Octal52 возвращает число 42 в восьмеричной записи.
func Octal52() int {
	return 0o52
}

// SameNumber проверяет, что 42 можно записать разными способами.
func SameNumber() bool {
	return (Decimal42() == Hex2A()) == (Binary101010() == Octal52())
}

// MaxByte возвращает максимальное значение byte.
func MaxByte() byte {
	var i byte = 255
	return i
}

// FormatDecimal форматирует число в десятичной системе.
func FormatDecimal(n uint64) string {
	return fmt.Sprintf("%d", n)
}

// FormatBinary форматирует число в двоичной системе.
func FormatBinary(n uint64) string {
	return fmt.Sprintf("%b", n)
}

// FormatOctal форматирует число в восьмеричной системе.
func FormatOctal(n uint64) string {
	return fmt.Sprintf("%o", n)
}

// FormatHex форматирует число в шестнадцатеричной системе.
func FormatHex(n uint64) string {
	return fmt.Sprintf("%x", n)
}

// FormatAllBases выводит одно число в разных системах счисления.
func FormatAllBases(n uint64) string {
	return fmt.Sprintf("dec=%d bin=%b oct=%o hex=%x", n, n, n, n)
}

// IsASCII проверяет, входит ли byte в ASCII-диапазон.
func IsASCII(b byte) bool {
	if b < 128 {
		return true
	}
	return false
}

const asciiLowerUpperDiff byte = 32

// ToUpperASCII переводит маленькую ASCII-букву в большую.
func ToUpperASCII(b byte) byte {
	var asciiAByte, asciiZByte byte = 97, 122
	if b >= asciiAByte && b <= asciiZByte {
		return b - asciiLowerUpperDiff
	}
	return b
}

// ToLowerASCII переводит большую ASCII-букву в маленькую.
func ToLowerASCII(b byte) byte {
	var asciiAByte, asciiZByte byte = 65, 90
	if b >= asciiAByte && b <= asciiZByte {
		return b + asciiLowerUpperDiff
	}
	return b
}

// PackTwoBytes объединяет два byte в одно uint16.
func PackTwoBytes(high, low byte) uint16 {
	return (uint16(high) << 8) | uint16(low)
}
