package main

import (
	"fmt"
)

type Input struct {
	Rides    [][]int `json:"rides"`
	Window   int     `json:"window"`
	Discount int     `json:"discount"`
	Cap      int     `json:"cap"`
}

// Fare simulates how a fixed transfer window and a daily cap change transit costs.
func Fare(in Input) ([]int, error) {
	var zero []int
	if min(in.Window, in.Discount, in.Cap) < 0 {
		return zero, fmt.Errorf("negative pricing parameter")
	}
	out := []int{}
	start, prev, remaining := -1, 0, in.Cap
	for _, r := range in.Rides {
		if len(r) != 2 || r[0] < prev || r[0] >= 1440 || r[1] < 0 {
			return zero, fmt.Errorf("bad ride or time")
		}
		prev = r[0]
		price := r[1]
		if start < 0 || prev-start >= in.Window {
			start = prev
		} else {
			price = max(0, price-in.Discount)
		}
		price = min(price, remaining)
		remaining -= price
		out = append(out, price)
	}
	return out, nil
}
