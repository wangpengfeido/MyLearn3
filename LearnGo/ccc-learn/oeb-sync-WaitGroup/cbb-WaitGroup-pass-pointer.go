package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup
	size := 10
	wg.Add(size)
	for i := 0; i < size; i++ {
		/* 必须传指针 */
		go worker(i, &wg)
	}
	wg.Wait()
	fmt.Println("end")
}
