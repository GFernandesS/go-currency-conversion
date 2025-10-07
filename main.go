package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	currency_rates := map[string]float64{
		"USD": 5.31,
		"AUD": 6.25,
		"CAD": 10.00,
	}

	currency, ok := currency_rates[os.Args[1]]

	if !ok {
		panic("O tipo de câmbio informado é inválido")
	}

	value_to_convert, err := strconv.ParseFloat(os.Args[2], 64)

	if err != nil {
		panic(err)
	}

	fmt.Printf("O valor convertido é: %.2f", value_to_convert/currency)
}
