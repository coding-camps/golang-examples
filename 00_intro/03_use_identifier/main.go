package main

import (
	"fmt"
	_ "net/http/pprof"
)

func myFunc() (int, string) {
	a := 10
	b := "hello"
	return a, b
}

func main() {
	a, _ := myFunc()
	fmt.Printf("仅使用第一个函数值 %d\n", a)
}
