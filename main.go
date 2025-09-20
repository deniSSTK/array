package main

import (
	"array/array"
	"fmt"
)

func main() {
	list := array.NewDynamic[string]("denis", "lala", "denis")
	if err := list.RemoveByIndex(-1); err != nil {
		fmt.Println(err)
	}
	fmt.Println(list.GetAll())
}
