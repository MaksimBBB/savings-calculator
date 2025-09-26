package main

import (
	"fmt"
	"math"
)

func main() {
	var startSum float64 = 5000.0
	var monthly float64 = 1500.0
	var yearRate float64 = 15.0
	years := 2
	const usdRate = 38.5
	const eurRate = 42.1
	months := years * 12
	monthlyRate := yearRate / (100 * 12) //місячна ставка

	totalContributions := startSum + monthly*float64(months)                                     //вся сума внесків
	compoundInitial := startSum * math.Pow(1+monthlyRate, float64(months))                       //початкова сума + місячна ставка
	contributionEffect := monthly * (math.Pow(1+monthlyRate, float64(months)) - 1) / monthlyRate //майбутня вартість щомісячних внесків
	finalAmount := compoundInitial + contributionEffect

	interest := finalAmount - totalContributions //фінальна сума

	//вивід
	fmt.Println("КАЛЬКУЛЯТОР НАКОПИЧЕНЬ \n")
	fmt.Println("Початкові дані:")
	fmt.Printf("- Початкова сума: %.2f грн\n", startSum)
	fmt.Printf("- Щомісячні накопичення: %.2f грн\n", monthly)
	fmt.Printf("- Річна ставка: %.1f%%\n", yearRate)
	fmt.Printf("- Термін: %d роки (%d місяці)\n\n", years, months)

	fmt.Println("Результати:")
	fmt.Printf("- Загальна сума внесків: %.2f грн\n", totalContributions)
	fmt.Printf("- Нараховані відсотки: %.2f грн\n", interest)
	fmt.Printf("- Фінальна сума: %.2f грн\n\n", finalAmount)

	fmt.Println("У доларах США:")
	fmt.Printf("- Загальна сума внесків: $%.2f\n", totalContributions/usdRate)
	fmt.Printf("- Фінальна сума: $%.2f\n\n", finalAmount/usdRate)

	fmt.Println("У євро:")
	fmt.Printf("- Загальна сума внесків: €%.2f\n", totalContributions/eurRate)
	fmt.Printf("- Фінальна сума: €%.2f", finalAmount/eurRate)
}
