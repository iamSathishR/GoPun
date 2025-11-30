package main

import (
	"fmt"
	"runtime"
)

func main() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("RAM used: %.2f MB\n", float64(m.Alloc)/1024/1024)
	fmt.Println("nothing is over!")
}
