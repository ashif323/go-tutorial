package main

import (
	"fmt"
	"time"
)

type order struct {
	id      string
	amount  float32
	status  string
	createdAt time.Time
}

func (o *order) changeStatus(status string){
	o.status = status
}

func main() {

	myOrder := order{
		id: "1",
		amount: 50.0,
		status: "pending",
	}

	myOrder.createdAt = time.Now()

	myOrder.changeStatus("confirm")

	fmt.Println("order struct", myOrder)
	fmt.Println(myOrder.status)

}