package main

import (
	"fmt"
)

func disposeList(list []int) {
	fmt.Printf("%p\n", &list)
}

func main() {
	list1 := []int{1, 2, 3}
	fmt.Printf("%p\n", &list1)
	disposeList(list1)
}
