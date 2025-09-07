package main

import (
	"fmt"
	"sync"
)

//Write a Go program to print numbers 1-5 concurrently.

func Counting(num int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Number : ", num)
}
func main() {
	var wg sync.WaitGroup
	for i := 1; i < 6; i++ {
		wg.Add(1)
		go Counting(i, &wg)
	}
	wg.Wait()

}
