package main

import (
	"fmt"
	"math"

	"demo/calc"   // 导入同级目录的包
	"demo/mylib"  // 导入子包
)

// 演示 Go 语言的包和模块管理

func main() {
	// 使用标准库
	fmt.Printf("圆周率: %.6f\n", math.Pi)
	fmt.Printf("平方根: %.2f\n", math.Sqrt(16))
	fmt.Printf("sin(π/2): %.2f\n", math.Sin(math.Pi/2))

	// 使用自定义包
	result := calc.Add(10, 20)
	fmt.Printf("calc.Add(10, 20) = %d\n", result)

	result = calc.Sub(20, 8)
	fmt.Printf("calc.Sub(20, 8) = %d\n", result)

	// 使用子包
	mylib.SayHello()
}
