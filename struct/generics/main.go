package main

import "fmt"

type Number interface {
	int | float64 | float32
}

func sum[T Number](numbers ...T) T {
	var res T
	for _, num := range numbers {
		res += num
	}
	return res
}

type gasEngine struct {
	gallons float32
	mpg     float32
}
type electricEngine struct {
	kwh   float32
	mpkwh float32
}

type car[T gasEngine | electricEngine] struct {
	carMake  string
	carModel string
	engine   T
}

func main() {
	gasCar := car[gasEngine]{
		carMake:  "Honda",
		carModel: "Civic",
		engine: gasEngine{
			gallons: 12.4,
			mpg:     40,
		},
	}
	electricCar := car[electricEngine]{
		carMake:  "Honda",
		carModel: "Civic",
		engine: electricEngine{
			kwh:   12.4,
			mpkwh: 40,
		},
	}
	fmt.Println(sum(30.2, 1.1, 10), gasCar, electricCar)
}
