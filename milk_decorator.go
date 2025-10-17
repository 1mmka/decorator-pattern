package main

type MilkDecorator struct {
	coffee ICoffee	
}

func (m *MilkDecorator) getCost() float64 {
	return m.coffee.getCost() + 0.50
}