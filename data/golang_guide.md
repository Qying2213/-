# Go 语言核心知识指南

## 1. Go 语言简介

Go（又称 Golang）是 Google 于 2009 年发布的开源编程语言，由 Robert Griesemer、Rob Pike 和 Ken Thompson 设计。

### 核心特点

- **简洁高效** - 语法简单，编译速度快
- **并发原生** - goroutine 和 channel 内置支持
- **静态类型** - 编译时类型检查
- **垃圾回收** - 自动内存管理
- **跨平台** - 一次编写，多平台编译

## 2. 基础语法

### 变量声明

```go
// 显式声明
var name string = "Go"
var age int = 15

// 类型推断
var count = 100

// 短声明（只能在函数内）
message := "Hello, Go!"
```

### 基本数据类型

| 类型                           | 说明       | 示例        |
| ------------------------------ | ---------- | ----------- |
| int, int8, int16, int32, int64 | 整数       | 42          |
| float32, float64               | 浮点数     | 3.14        |
| string                         | 字符串     | "hello"     |
| bool                           | 布尔值     | true, false |
| byte                           | uint8 别名 | 'A'         |
| rune                           | int32 别名 | '中'        |

### 复合数据类型

```go
// 数组（固定长度）
var arr [5]int = [5]int{1, 2, 3, 4, 5}

// 切片（动态长度）
slice := []int{1, 2, 3}
slice = append(slice, 4)

// Map
m := map[string]int{
    "apple":  1,
    "banana": 2,
}

// 结构体
type Person struct {
    Name string
    Age  int
}
```

## 3. 函数

### 基本函数

```go
func add(a, b int) int {
    return a + b
}

// 多返回值
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("除数不能为零")
    }
    return a / b, nil
}

// 命名返回值
func swap(a, b int) (x, y int) {
    x = b
    y = a
    return
}
```

### 方法（绑定到类型）

```go
type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// 指针接收者（可修改）
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}
```

## 4. 接口

接口是 Go 实现多态的方式，采用隐式实现。

```go
type Writer interface {
    Write(data []byte) error
}

type FileWriter struct {
    Path string
}

// FileWriter 自动实现 Writer 接口
func (f FileWriter) Write(data []byte) error {
    return os.WriteFile(f.Path, data, 0644)
}
```

## 5. 并发编程

### Goroutine

Goroutine 是 Go 的轻量级线程。

```go
func main() {
    go sayHello()  // 启动 goroutine
    time.Sleep(time.Second)
}

func sayHello() {
    fmt.Println("Hello from goroutine!")
}
```

### Channel

Channel 用于 goroutine 之间的通信。

```go
func main() {
    ch := make(chan int)

    go func() {
        ch <- 42  // 发送
    }()

    value := <-ch  // 接收
    fmt.Println(value)
}

// 带缓冲的 channel
buffered := make(chan int, 10)
```

### Select

用于多路复用。

```go
select {
case msg := <-ch1:
    fmt.Println("收到 ch1:", msg)
case msg := <-ch2:
    fmt.Println("收到 ch2:", msg)
case <-time.After(time.Second):
    fmt.Println("超时")
}
```

## 6. 错误处理

Go 使用显式错误返回，而非异常。

```go
func readFile(path string) ([]byte, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("读取文件失败: %w", err)
    }
    return data, nil
}

// 使用
data, err := readFile("config.json")
if err != nil {
    log.Fatal(err)
}
```

### defer、panic、recover

```go
func example() {
    defer fmt.Println("最后执行")

    defer func() {
        if r := recover(); r != nil {
            fmt.Println("捕获 panic:", r)
        }
    }()

    panic("发生严重错误")
}
```

## 7. 包管理

### Go Modules

```bash
# 初始化模块
go mod init myproject

# 添加依赖
go get github.com/gin-gonic/gin

# 整理依赖
go mod tidy
```

### 包的可见性

- **大写字母开头** - 公开（可导出）
- **小写字母开头** - 私有（仅包内可见）

```go
package mypackage

var PublicVar = "可导出"
var privateVar = "不可导出"

func PublicFunc() {}  // 可导出
func privateFunc() {} // 不可导出
```

## 8. 常用标准库

| 包            | 用途               |
| ------------- | ------------------ |
| fmt           | 格式化 I/O         |
| os            | 操作系统功能       |
| io            | I/O 原语           |
| net/http      | HTTP 客户端/服务器 |
| encoding/json | JSON 编解码        |
| context       | 上下文管理         |
| sync          | 同步原语           |
| time          | 时间处理           |

## 9. 最佳实践

1. **错误处理** - 始终检查错误返回值
2. **命名规范** - 使用驼峰命名，接口以 -er 结尾
3. **小接口** - 接口越小越好，最好只有一个方法
4. **组合优于继承** - 使用嵌入实现复用
5. **并发安全** - 使用 channel 或 sync 包保护共享状态
6. **代码格式** - 使用 go fmt 格式化代码
