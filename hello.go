package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	username := os.Getenv("USERNAME")
	fmt.Printf("Имя пользователя: %s\n", username)
	fmt.Println("Аргументы командной строки:")
	if len(os.Args) > 1 {
		for i, arg := range os.Args[1:] {
			fmt.Printf("Аргумент %d: %s\n", i+1, arg)
		}
	} else {
		fmt.Println("Аргументы командной строки отсутствуют")
	}
	fmt.Printf("Версия Go: %s\n", runtime.Version())
}