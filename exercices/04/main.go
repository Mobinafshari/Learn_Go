package main

import "fmt"

func bump(p *Point) { p.X = p.X + 3 }

type Point struct{ X, Y int }

func main() {
	p := Point{X: 1, Y: 2}
	q := p
	q.X = 9
	fmt.Println(p.X) // ?

	r := &p
	r.X = 7
	fmt.Println(p.X) // ?

	bump(&p)
	fmt.Println(p.X) // ? — then make it print 10
}
