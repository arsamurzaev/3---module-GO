package main

import "fmt"

//
const (
	UsdToEur = 0.92
	UsdToRub = 89.50
)

func main() {
	eurToRub := UsdToRub / UsdToEur
	fmt.Printf("1 EUR = %.2f RUB\n", eurToRub)
}
