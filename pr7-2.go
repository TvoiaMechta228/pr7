package main

import (
	"errors"
	"fmt"
)

type Product struct {
	ID       int
	Name     string
	Price    float64
	Quantity int
}

type Inventory struct {
	products map[int]Product
}

func NewInventory() *Inventory {
	return &Inventory{products: make(map[int]Product)}
}

func (inv *Inventory) AddProduct(product Product) {
	if existing, ok := inv.products[product.ID]; ok {
		existing.Quantity += product.Quantity
		inv.products[product.ID] = existing
	} else {
		inv.products[product.ID] = product
	}
}

func (inv *Inventory) WriteOff(productID int, quantity int) error {
	product, ok := inv.products[productID]
	if !ok {
		return fmt.Errorf("товар с ID %d не найден", productID)
	}
	if quantity <= 0 {
		return errors.New("количество для списания должно быть положительным")
	}
	if quantity > product.Quantity {
		return fmt.Errorf("недостаточно товара: на складе %d, требуется %d", product.Quantity, quantity)
	}
	product.Quantity -= quantity
	inv.products[productID] = product
	return nil
}

func (inv *Inventory) RemoveProduct(productID int) error {
	if _, ok := inv.products[productID]; !ok {
		return fmt.Errorf("товар с ID %d не найден", productID)
	}
	delete(inv.products, productID)
	return nil
}

func (inv *Inventory) GetTotalValue() float64 {
	total := 0.0
	for _, p := range inv.products {
		total += p.Price * float64(p.Quantity)
	}
	return total
}

func main() {
	inv := NewInventory()

	inv.AddProduct(Product{ID: 1, Name: "Монитор", Price: 15000, Quantity: 5})
	inv.AddProduct(Product{ID: 2, Name: "Клавиатура", Price: 2000, Quantity: 10})
	inv.AddProduct(Product{ID: 1, Name: "Монитор", Price: 15000, Quantity: 2}) // +2 к количеству

	fmt.Println("Стоимость склада:", inv.GetTotalValue())

	if err := inv.WriteOff(1, 5); err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Списано 5 монитора")
	}

	if err := inv.RemoveProduct(2); err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Клавиатуры удалены")
	}

	fmt.Println("Итоговая стоимость склада:", inv.GetTotalValue())
}
