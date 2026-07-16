package main

import "fmt"

// ГЛОБАЛЬНЫЙ ОБЩАК: Сюда все функции суммируют выданные бонусы
var totalBankBonuses int

// Спец-станок: начисляет кэшбэк
func addBonus(userID int, purchase int) {
	bonus := (purchase * 10) / 100 // 10% кэшбэка

	// Залазим в глобальный общак без спроса и прибавляем бонус
	totalBankBonuses += bonus

	fmt.Printf("Пользователь №%d получил бонус: %d руб.\n", userID, bonus)
}

func main() {
	// Имитируем 10 разных покупок в банке
	for i := 1; i <= 10; i++ {
		spentMoney := i * 1000 // Каждая покупка всё дороже (1000, 2000, 3000...)

		addBonus(i, spentMoney)
	}
}

// Тест командной ветки
