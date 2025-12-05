package main

import (
	"fmt"
	"time"
)

func main() {

	a := 1000

	for a > 7 {
		a = a - 7
		fmt.Println(a)
		time.Sleep(50 * time.Millisecond)
	}

}
