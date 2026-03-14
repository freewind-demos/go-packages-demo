package mylib

import "fmt"

// 包级别变量（私有）
var message = "你好"

// 导出的函数（首字母大写）
func SayHello() {
	fmt.Println(message)
}

// 私有的函数（首字母小写）
func sayGoodbye() {
	fmt.Println("再见")
}
