package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Bank struct {
	Name    string
	BinFrom int
	BinTo   int
}

func loadBankData(path string) ([]Bank, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла %v", err)
	}
	content := string(data)

	lines := strings.Split(content, "\n")
	banks := []Bank{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		parts := strings.Split(line, ",")
		amount1, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			fmt.Println("Ошибка")
		}
		amount2, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil {
			fmt.Println("Ошибка")
		}
		bank := Bank{
			Name:    parts[0],
			BinFrom: int(amount1),
			BinTo:   int(amount2),
		}
		banks = append(banks, bank)
	}
	return banks, nil
}

func identifyBank(bin int, banks []Bank) string {
	for _, bank := range banks {
		if bin >= bank.BinFrom && bin <= bank.BinTo {
			return bank.Name
		}
	}
	return "Unknown Bank"
}

func extractBIN(cardNumber string) int {
	standardCardNumber := strings.Join(strings.Fields(cardNumber), "")
	symbols := []rune(standardCardNumber)
	firstSixNumbers, err := strconv.Atoi(string(symbols[:6]))
	if err != nil {
		fmt.Println("Ошибка вывода номера карты")
	}
	return firstSixNumbers
}

func validateLuhn(cardNumber string) bool {
	standardCardNumber, err := strconv.Atoi(strings.Join(strings.Fields(cardNumber), ""))
	if err != nil {
		fmt.Println("Ошибка валидации карты")
		return false
	}
	digits := []int{}
	for standardCardNumber > 0 {
		digit := standardCardNumber % 10
		digits = append(digits, digit)
		standardCardNumber /= 10
	}
	sum := 0
	for i, digit := range digits {
		if (i+1)%2 == 0 {
			digit = digit * 2
			if digit > 9 {
				secondDigit := digit % 10
				firstDigit := digit / 10
				digit = secondDigit + firstDigit
			}
			digits[i] = digit
		}
		sum = digit + sum
	}
	return sum%10 == 0
}

func getUserInput() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите номер карты (Или нажмите enter для выхода): ")
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Ошибка чтения строки")
	}
	return line
}

func validateInput(cardNumber string) bool {
	cardNumber = strings.Join(strings.Fields(cardNumber), "")
	numbers := []rune{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0'}
	symbols := []rune(cardNumber)
	length := (len(symbols))
	if length >= 13 && length <= 19 {
		for i := range length {
			found := false
			for j := range len(numbers) {
				if symbols[i] == numbers[j] {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	} else {
		return false
	}
	return true
}

func main() {
	for {
		fmt.Println("Программа валидации карт GO")
		banks, err := loadBankData("banks.txt")
		if err != nil {
			os.Exit(1)
		}
		cardNumber := getUserInput()
		if cardNumber == "\r\n" || cardNumber == "\n" {
			fmt.Println("Программа завершена...")
			break
		} else if validateInput(cardNumber) && validateLuhn(cardNumber) {
			fmt.Println("Карда валидная")
			bin := extractBIN(cardNumber)
			bankName := identifyBank(bin, banks)
			fmt.Println("Банк: ", bankName)
		} else {
			fmt.Println("Ошибка ввода, перепроверьте введённый номер карты")
			continue
		}
	}
}
