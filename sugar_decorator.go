package main

type SugarDecorator struct {
	coffee ICoffee	
}

func (s *SugarDecorator) getCost() float64 {
	return s.coffee.getCost() + 0.25
}