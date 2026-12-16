package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// 1. Ввід і перевірка кількості (від 5 до 100)
	fmt.Print("Введіть кількість значень (5-100): ")
	text, _ := reader.ReadString('\n')
	count, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || count < 5 || count > 100 {
		fmt.Println("Помилка: введіть число від 5 до 100.")
		return
	}

	// 2. Ввід і перевірка країни (не порожній рядок)
	fmt.Print("Введіть назву країни (наприклад, Ukraine): ")
	text, _ = reader.ReadString('\n')
	country := strings.TrimSpace(text)
	if country == "" {
		fmt.Println("Помилка: назва країни не може бути порожньою.")
		return
	}

	// 3. Генерація даних і перевірка помилки
	values, err := population.Generate(count, country)
	if err != nil {
		fmt.Println("Помилка генерації:", err)
		return
	}

	// Перевіряємо діапазон значень (500..100000 тис. осіб)
	for _, v := range values {
		if v < 500 || v > 100000 {
			fmt.Println("Помилка: значення поза діапазоном 500-100000:", v)
			return
		}
	}

	fmt.Printf("\nКраїна: %s | Зріз (тис. осіб): %v\n", country, values)

	// 4. Мінімум, максимум, сума і середнє
	minVal := values[0]
	maxVal := values[0]
	sum := 0

	for _, v := range values {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		sum += v
	}

	avg := float64(sum) / float64(len(values))
	fmt.Println("\n--- Статистика ---")
	fmt.Printf("Мінімум:  %d тис. осіб\n", minVal)
	fmt.Printf("Максимум: %d тис. осіб\n", maxVal)
	fmt.Printf("Сума:     %d тис. осіб\n", sum)
	fmt.Printf("Середнє:  %.2f тис. осіб\n", avg)

	// 5. Підрахунок категорій
	var small, medium, large, veryLarge int
	for _, v := range values {
		if v <= 5000 {
			small++
		} else if v <= 25000 {
			medium++
		} else if v <= 60000 {
			large++
		} else {
			veryLarge++
		}
	}
	fmt.Println("\n--- Категорії ---")
	fmt.Printf("Мала (<= 5000):          %d\n", small)
	fmt.Printf("Середня (5001-25000):    %d\n", medium)
	fmt.Printf("Велика (25001-60000):    %d\n", large)
	fmt.Printf("Дуже велика (> 60000):   %d\n", veryLarge)

	// 6. Повтори — спосіб 1: вкладені цикли
	fmt.Println("\nПовтори (вкладені цикли):")
	hasDup := false
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				fmt.Printf("  значення %d повторюється (позиції %d і %d)\n", values[i], i+1, j+1)
				hasDup = true
			}
		}
	}
	if !hasDup {
		fmt.Println("  повторів немає")
	}

	// 7. Повтори — спосіб 2: через map
	fmt.Println("\nПовтори (через map):")
	counts := make(map[int]int)
	for _, v := range values {
		counts[v]++
	}
	hasMapDup := false
	for val, c := range counts {
		if c > 1 {
			fmt.Printf("  значення %d зустрічається %d рази\n", val, c)
			hasMapDup = true
		}
	}
	if !hasMapDup {
		fmt.Println("  повторів немає")
	}

	// 8. Перевірка GenerateWithSeed і порожньої країни
	fmt.Println("\nПеревірка seed:")
	a1, _ := population.GenerateWithSeed(count, country, 42)
	a2, _ := population.GenerateWithSeed(count, country, 42)
	a3, _ := population.GenerateWithSeed(count, country, 99)
	fmt.Println("  seed 42 (1):", a1)
	fmt.Println("  seed 42 (2):", a2)
	fmt.Println("  seed 99 (3):", a3)

	_, emptyErr := population.Generate(count, "")
	fmt.Println("Перевірка порожньої країни -> помилка:", emptyErr)
}
