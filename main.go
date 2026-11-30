package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Bank struct {
	Name   string
	Prefix string
}

func main() {
	banks, err := loadBankData("banks.txt")
	if err != nil {
		fmt.Println("Не удалось загрузить банки:", err)
		return
	}
	fmt.Println("Загружено банков:", len(banks))

	for {
		cardNumber := getUserInput()
		if cardNumber == "" {
			fmt.Println("До свидания!")
			break
		}

		if err := validateInput(cardNumber); err != nil {
			fmt.Println("Ошибка:", err)
			continue
		}

		if !LuhnCheck(cardNumber) {
			fmt.Println("Ошибка: номер не прошёл проверку Луна")
			continue
		}

		bank := DetectBank(cardNumber, banks)
		if bank == nil {
			fmt.Println("Неизвестный банк")
			continue
		}
		fmt.Println("Банк:", bank.Name)
	}
}

func getUserInput() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите номер карты (или Enter для выхода): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, " ", "")
	input = strings.ReplaceAll(input, "-", "")
	return input
}

func validateInput(cardNumber string) error {
	for _, char := range cardNumber {
		if char < '0' || char > '9' {
			return fmt.Errorf("номер должен содержать только цифры")
		}
	}
	if len(cardNumber) < 13 || len(cardNumber) > 19 {
		return fmt.Errorf("номер должен содержать от 13 до 19 цифр")
	}
	return nil
}

func LuhnCheck(cardNumber string) bool {
	if cardNumber == "" {
		return false
	}

	sum := 0
	isEven := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		c := cardNumber[i]
		if c < '0' || c > '9' {
			return false
		}
		digit := int(c - '0')

		if isEven {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		isEven = !isEven
	}

	return sum%10 == 0
}

func DetectBank(cardNumber string, banks []Bank) *Bank {
	if cardNumber == "" {
		return nil
	}
	for i := range banks {
		if strings.HasPrefix(cardNumber, banks[i].Prefix) {
			return &banks[i]
		}
	}
	return nil
}

func loadBankData(path string) ([]Bank, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var banks []Bank
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("неверный формат строки: %q", line)
		}
		name := strings.TrimSpace(parts[0])
		prefix := strings.TrimSpace(parts[1])
		banks = append(banks, Bank{Name: name, Prefix: prefix})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return banks, nil
}
