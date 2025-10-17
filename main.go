package main

import (
	"fmt"
)

func main() {
	coffee := &Espresso{}

	fmt.Printf("coffee price with sugar and milk: %.2f\n", (&SugarDecorator{&MilkDecorator{coffee}}).getCost())
	fmt.Printf("coffee price with cream: %.2f\n", (&CreamDecorator{coffee}).getCost())
	fmt.Printf("coffee price with milk, cream and sugar: %.2f\n", (&SugarDecorator{&CreamDecorator{&MilkDecorator{coffee}}}).getCost())
}