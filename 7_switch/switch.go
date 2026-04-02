package main

import (
	"fmt"
	// "time"
)

func main(){

// 	i := 4

// 	switch i{
// 	case 1:
// 		fmt.Println("one")
// 	case 2:
// 		fmt.Println("two")
// 	case 3:
// 		fmt.Println("Three")
// 	case 4:
// 		fmt.Println("four")

// 	default:
// 		fmt.Println("other")
	
// 	}

// multiple condition switch

	// switch time.Now().Weekday(){
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("weekday")

	// default:
	// 	fmt.Println("working day")
	// }

	// type switch

	whoAmI := func (i interface{}){
		switch t := i.(type) {
		case int :
			fmt.Println("its an integer")
		case string :
			fmt.Println("its string")
		case bool :
			fmt.Println("its boolean")
		default :
			fmt.Println("other", t)
		}
	}

	whoAmI(20)
}