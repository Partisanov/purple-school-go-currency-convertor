package main

import "fmt"

func main() {
	const usdToEur = 0.92
	const usdToRub = 92.0

	const eurToRub = usdToRub / usdToEur

	fmt.Println("USD to EUR:", usdToEur)
	fmt.Println("USD to RUB:", usdToRub)
	fmt.Println("EUR to RUB:", eurToRub)
}
