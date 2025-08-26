package main

import (
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
)

// leakMemory демонстрирует "утечку памяти"
var leakySlice [][]byte

func leakMemory() {
	for i := 0; i < 1000; i++ {
		data := make([]byte, 1024*100) // 100 KB
		leakySlice = append(leakySlice, data)
	}
}

// inefficientConcat демонстрирует неэффективную конкатенацию строк через +
func inefficientConcat() string {
	s := ""
	for i := 0; i < 10000; i++ {
		s += "a" // каждый раз создаётся новая строка
	}
	return s
}

// efficientConcat демонстрирует эффективную конкатенацию через strings.Builder
func efficientConcat() string {
	var b strings.Builder
	for i := 0; i < 10000; i++ {
		b.WriteString("a")
	}
	return b.String()
}

func main() {
	// Создаём файл для профиля памяти
	f, err := os.Create("mem.prof")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Запускаем функции, чтобы выделить память
	leakMemory()
	inefficientConcat()
	efficientConcat()

	// Форсируем сборку мусора перед профилированием
	runtime.GC()

	// Сохраняем профиль памяти
	if err := pprof.WriteHeapProfile(f); err != nil {
		panic(err)
	}

	println("Memory profile saved to mem.prof")
}
