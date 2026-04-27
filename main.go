package main

import "fmt"

type Product struct {
    Name  string
    Price int // в копейках
    Stock int // сколько на складе
}

// Склад магазина
var warehouse = []Product{
    {Name: "Ноутбук", Price: 8999900, Stock: 5},
    {Name: "Мышь", Price: 249900, Stock: 50},
    {Name: "Клавиатура", Price: 499900, Stock: 30},
}

// FindProduct ищет товар по имени и возвращает его
func FindProduct(name string) Product {
    for _, p := range warehouse {
        if p.Name == name {
            return p
        }
    }
    // Что вернуть, если товар не найден?
    return Product{} // пустой продукт — это плохо
}

// Buy оформляет покупку: уменьшает остаток на складе
func Buy(name string, quantity int) {
    // Что если товара нет?
    // Что если quantity больше, чем есть на складе?
    // Что если quantity отрицательный?
}

func main() {
    // Покупатель хочет купить 3 ноутбука
    product := FindProduct("Ноутбук")
    fmt.Printf("Найден товар: %s, цена: %d копеек\n", product.Name, product.Price)

    Buy("Ноутбук", 3)

    // А что если покупатель ищет товар, которого нет?
    product2 := FindProduct("Телевизор")
    fmt.Printf("Найден товар: %s\n", product2.Name) // Что напечатается?
}