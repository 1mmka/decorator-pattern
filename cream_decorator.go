package main

type CreamDecorator struct {
	coffee ICoffee	
}

func (c *CreamDecorator) getCost() float64 {
	return c.coffee.getCost() + 0.75
}