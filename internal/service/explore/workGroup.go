package explore

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func work(ctx context.Context, name string, data <-chan int) {
	var task int = 0
	for {
		select {
		case <-ctx.Done():
			fmt.Println(name, " finished: ", task)
			return
		case value := <-data:
			task += value
			fmt.Println(name, " get: ", value)
		}
	}
}

func WorkFlow() {
	var ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var employers []string = []string{"John", "Tom", "Stephen"}

	var wg sync.WaitGroup
	wg.Add(len(employers))

	var data chan int = make(chan int, 5)
	defer close(data)

	for _, employer := range employers {
		go func(e string) {
			defer wg.Done()
			work(ctx, e, data)
		}(employer)
	}

	for _, value := range [...]int{13, 33, 41, 7, 32, 34, 14, 93, 39, 68, 70, 83, 54, 98, 23, 52, 19, 4, 63, 38, 71, 35, 55, 50, 41, 4, 72, 75, 72, 78, 59, 58, 37, 0, 30, 11, 13, 17, 90, 98, 16, 82, 59, 38, 14, 56, 76, 38, 64, 21, 19, 90, 93, 96, 53, 53, 10, 96, 14, 46, 74, 29, 61, 38, 3, 47, 25, 26, 97, 0, 46, 10, 17, 65, 13, 57, 23, 90, 49, 6, 37, 39, 93, 64, 5, 61, 46, 31, 42, 51, 85, 85, 22, 53, 91, 76} {
		select {
		case <-ctx.Done():

			return
		default:
			data <- value
		}
		time.Sleep(500 * time.Millisecond)
	}

	wg.Wait()

}
