package main

import (
	"fmt"
	"sync"
	"time"
)

type Queue struct {
	name string
	time int
}

func main()  {
	queue := []Queue{
		{
			name: "Adit",
			time: 3,
		},
		{
			name: "Budi",
			time: 2,
		},
		{
			name: "Caca",
			time: 5,
		},
		{
			name: "Dodi",
			time: 3,
		},
	}

	var wg sync.WaitGroup
	wg.Add(len(queue))

	ch := make(chan string, len(queue))

	go func ()  {
		for i:= range queue {
			ch <- queue[i].name

			// time.Sleep(time.Duration(queue[i].time) * 1000)

			defer wg.Done()
		}
	}()

	wg.Wait()

	for x:= range len(ch) {
		c := <- ch
		time.Sleep(time.Duration(queue[x].time) * time.Second)
		fmt.Println("Pesanan", c, "siap")
	}
}