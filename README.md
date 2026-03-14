# Go 包和模块 Demo

## 简介

演示 Go 语言中的包组织、模块管理和导入方式。

## 基本原理

Go 1.11+ 引入模块支持。包是代码组织单位，首字母大写为导出。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-packages-demo
go run main.go
```

## 教程

### 模块初始化

```bash
go mod init demo
```

### 包结构

```
demo/
├── calc/
│   └── calc.go    // package calc
├── mylib/
│   └── mylib.go   // package mylib
├── main.go        // package main
└── go.mod
```

### 导出规则

```go
// 导出（公开）
func SayHello() {...}

// 不导出（私有）
func sayGoodbye() {...}
```

### 导入包

```go
import (
    "fmt"
    "math"
    "demo/calc"
    "demo/mylib"
)
```

### 要点

1. go.mod 定义模块
2. 首字母大写为导出
3. 导入路径相对于模块名
4. 使用 go get 安装依赖
