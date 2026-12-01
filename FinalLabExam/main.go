package main

import (
	"fmt"
)

func main() {

	var n int
	fmt.Print("Enter a number: ")
	fmt.Scan(&n)

	number:= make([]int, n)

	fmt.Println("Enter numbers:")

	for i := 0; i < n; i++ {
		fmt.Scan(&number[i])
	}

	fmt.Println("Slice",number)

	

	largest := number[0]
	smallest := number[0]

	for i := 1; i < n; i++ {
		if number[i] > largest {
			largest = number[i]
		}
		if number[i] < smallest {
			smallest = number[i]
		}
	}

	fmt.Println("Largest number:", largest)
	fmt.Println("Smallest number:", smallest)

	
	frequency := make(map[int]int)

    for _, value := range number {
        frequency[value]++
    }

    fmt.Println("Number Frequencies:")
    for number, count := range frequency {
        fmt.Println(number, "occurs", count, "times")
    }

	
	var index int

    fmt.Print("Enter index to remove: ")
    fmt.Scan(&index)

    if index >= 0 && index < len(number) {
        number = append(number[:index], number[index+1:]...)
        fmt.Println("Updated Slice:", number)
    } else {
        fmt.Println("Invalid index")
    }

}