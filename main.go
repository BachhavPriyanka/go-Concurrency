package main

import "fmt"

//4. Demonstrate a deadlock scenario using channels.

func main() {

	var Fruits []string
	FruitChan := make(chan string)

	Fruits = []string{"Apple", "banana", "stawberry", "Orange", "Grapes"}
	go func() {
		for _, fruit := range Fruits {
			FruitChan <- fruit
		}
		//close(FruitChan)
	}()
	for fruit := range FruitChan {
		fmt.Println("Fruits : ", fruit)
	}

}
