package main

import (
	"fmt"
)

//Write a Go program to print numbers 1-10 using channels and goroutine.

/*func Counting(num int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Number : ", num)
}*/

func main() {
	countChan := make(chan int) ////Write a Go program to print numbers 1-10 using channels and goroutine.
	go func() {
		for i := 1; i <= 10; i++ {
			countChan <- i
		}
		close(countChan)
	}()

	for num := range countChan {
		fmt.Println("Number : ", num)
	}

	/*var wg sync.WaitGroup  ////Write a Go program to print numbers 1-5 using concurrency
	for i := 1; i < 6; i++ {
		wg.Add(1)
		go Counting(i, &wg)
	}
	wg.Wait()*/

}
