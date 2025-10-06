package main

import "fmt"

func main() {
	var amount float64
	fmt.Print("Введите сумму чека ($): ")
	fmt.Scan(&amount)

	var percentage float64
	fmt.Print("Введите процент обслуживания заведения (%): ")
	fmt.Scan(&percentage)

	netTax := amount * (percentage / 100)

	fmt.Printf("Обслуга вышла: %.2f $\n", netTax)

	tipIncluded := amount + netTax
	fmt.Printf("Ваш счет с учетом обслугой: %.2f\n", tipIncluded)
}
