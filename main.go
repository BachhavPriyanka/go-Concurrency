package main

import "fmt"

//3.Use channels to compute the sum of a slice of numbers using multiple goroutines.

/*func Counting(num int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Number : ", num)
}*/

func Addition(nums []int, resultChan chan int) {
	var sum = 0
	for _, num := range nums {
		sum += num
	}
	resultChan <- sum
	//close(resultChan)
}
func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 6, 8}
	finalResult := make(chan int)
	go Addition(numbers[:len(numbers)/2], finalResult)
	go Addition(numbers[len(numbers)/2:], finalResult)

	part1 := <-finalResult
	part2 := <-finalResult

	fmt.Println("Addition of slice is : ", part1+part2)

	/*countChan := make(chan int) //Write a Go program to print numbers 1-10 using channels and goroutine.
	go func() {
		for i := 1; i <= 10; i++ {
			countChan <- i
		}
		close(countChan)
	}()

	for num := range countChan {
		fmt.Println("Number : ", num)
	}*/

	/*var wg sync.WaitGroup  ////Write a Go program to print numbers 1-5 using concurrency
	for i := 1; i < 6; i++ {
		wg.Add(1)
		go Counting(i, &wg)
	}
	wg.Wait()*/

}
