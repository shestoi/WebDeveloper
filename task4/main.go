package main

import (
	"fmt"
	"os"
	"runtime/pprof"
)

// Медленная рекурсивная версия O(2^n)
func fibRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return fibRecursive(n-1) + fibRecursive(n-2)
}

// Быстрая итеративная версия O(n)
func fibIterative(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

func main() {
	// создаём файл для профиля
	f, err := os.Create("cpu.prof")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// включаем CPU профилирование
	pprof.StartCPUProfile(f)
	defer pprof.StopCPUProfile()

	// вызываем медленную и быструю версии
	n := 40 // для рекурсивной 40 уже тяжело
	fmt.Println("fibRecursive:", fibRecursive(n))
	fmt.Println("fibIterative:", fibIterative(n))

}
