package main

import (
	"fmt"
	"maps"
)

// maps -> hash, object, dict
func main(){

	// creating map
	m := make(map[string]string)

	// swetting an element
	m["name"] = "golang"
	// get an element
	fmt.Println(m["name"])

	// if key does not exists in the map then it return zero

	fmt.Println(m["area"])
	
	n := make(map[string]int)

	n["age"] = 23

	fmt.Println(n["age"])
	fmt.Println(len(n))

	// delete
	delete(m, "name")
	fmt.Println(m["name"])

	// clear map
	clear(n)

	z := map[string]int{"price": 40, "weight":33}

	fmt.Println(z["phone"])

	v, ok := z["price"]

	fmt.Println(v)

	if ok {
		fmt.Println("All ok")
	}else{
		fmt.Println("not ok")
	}

	// checking equals
	y := map[string]int{"price": 40, "weight":33}

	fmt.Println(maps.Equal(z, y))

}