package main

import (
	"github.com/Brahim1021/errors/service"
	//"errors"
	"fmt"
)

// type Product struct {
// 	Name  string
// 	Price int // в копейках
// 	Stock int // сколько на складе
// }

// // Склад магазина
// var warehouse = []Product{
// 	{Name: "Ноутбук", Price: 8999900, Stock: 5},
// 	{Name: "Мышь", Price: 249900, Stock: 50},
// 	{Name: "Клавиатура", Price: 499900, Stock: 30},
// }

// // FindProduct ищет товар по имени и возвращает его
// func FindProduct(name string) (*Product, error) {
// 	for i := range warehouse {
// 		if warehouse[i].Name == name {
// 			return &warehouse[i], nil
// 		}
// 	}
// 	// Что вернуть, если товар не найден?
// 	return nil, errors.New("Товар не найден") // пустой продукт — это плохо
// }

// // Buy оформляет покупку: уменьшает остаток на складе
// func Buy(name string, quantity int) error {
// 	// Что если товара нет?
// 	product, err := FindProduct(name)
// 	if err != nil {
// 		return err
// 	}

// 	if quantity > product.Stock {
// 		return errors.New("Quantity превышает Stock")
// 	}

// 	// Что если quantity больше, чем есть на складе?

// 	// Что если qantity отрицательный?
// 	if quantity < 0 {
// 		return errors.New("Quantity - отрицательный")
// 	}

// 	product.Stock = product.Stock - quantity

// 	return nil
// }

// func main() {
// 	// Покупатель хочет купить 3 ноутбука
// 	product, err := FindProduct("Ноутбук")
// 	if err != nil{
// 		fmt.Println("Товар не найден", )
// 	}
// 	fmt.Printf("Найден товар: %s, цена: %d копеек\n", product.Name, product.Price)

// 	//Buy("Ноутбук", 3)
// 	fmt.Println(Buy("Ноутбук", 3))

// 	// А что если покупатель ищет товар, которого нет?
// 	product2, err2 := FindProduct("Телевизор")
// 	if err2 != nil{
// 		fmt.Println("Товар не найден: ", err2)
// 	}else {
// 		fmt.Println("Найдено: ", product2.Name )
// 	}
// 	fmt.Println("Найден товар:", product2) // Что напечатается? //

// }

// Задание

// Попробуй доработать этот код так, чтобы программа корректно обрабатывала проблемные ситуации:

// Товар не найден на складе
// Покупатель хочет купить больше, чем есть
// Покупатель передал отрицательное количество
// Потрать на это 20-30 минут. Не ищи в интернете, не спрашивай ментора. Попробуй сам придумать решение с теми знаниями, что у тебя есть.

// Вопросы для размышления:

// Как функция FindProduct может сообщить, что товар не найден?
// Как функция Buy может сообщить, что покупка невозможна?
// Как код в main() узнае;, что что-то пошло не так?


func main() {
	service := service.AllApointments{}
	appointment, err := service.CreateAppointment(229 ,"Ибра", "Диагностика")
	appointment2, err2 := service.CreateAppointment(221 ,"Ибра", "Диагностика")

	if err != nil {
		fmt.Println(err)
	}else {
		fmt.Println("Запись добавлена", appointment)
	}

	if err2 != nil {
		fmt.Println(err2)
	}else {
		fmt.Println("Запись добавлена", appointment2)
	}
	
	appoint , err3 := service.FindAppointment(229)

	if err3 != nil{
		fmt.Printf("Ошибка,%s", err3 )
	} else {
		fmt.Println("Результат поиска: ", appoint)
	}

	err4 := service.CancelAppointment(229)

	if err4 != nil{
		fmt.Println(err)
	} else{
		fmt.Println("///////",service)
	}
}
