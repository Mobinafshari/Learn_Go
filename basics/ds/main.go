package main

import (
	"fmt"
)

type Degrees struct {
	MATH      int32
	PHYSICS   int32
	CHEMISTRY int32
}

func main() {
	intArray := [...]int32{1, 2, 3}
	intSlice := make([]int32, 3, 8)
	intSlice = append(intSlice, 4)
	fmt.Println(intSlice, intArray)
	studentsNames := [4]string{"naser", "hashem", "ghasem", "abbas"}
	studentsDegrees := make(map[string]Degrees)
	for _, student := range studentsNames {
		studentsDegrees[student] = Degrees{
			MATH:      16,
			PHYSICS:   15,
			CHEMISTRY: 20,
		}
	}
	fmt.Println(studentsDegrees)

}

// Arrays
// var numbers [2]int
// 	numbers[0] = 1
// 	numbers[1] = 2
// 	fmt.Printf("%+v\n", numbers)

// 	nums := [4]int{1, 2, 3, 4}
// 	fmt.Printf("%+v\n", nums)

// 	for _, value := range nums {
// 		fmt.Println(value)

// 	}

// 	var matrix [2][3]int
// 	fmt.Printf("%+v\n", matrix)

// names := []string{"hashem", "saber"}
// names = append(names, "jasem")
// for index := 0; index < len(names); index++ {
// 	names[index] = "Mr" + " " + names[index]

// }
// fmt.Printf("%+v\n", names)
// items := make([]int, 3, 4)
// items[2] = 122
// items = append(items, 4)
// fmt.Printf("%+v", "cap: %d\n", items, cap(items))
