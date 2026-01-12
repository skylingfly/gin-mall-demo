# Go Gin

本文档旨在帮助前端开发者快速理解 Go 语言及其 Web 框架 Gin，通过与熟悉的 Node.js Express 框架进行对比，并介绍 Go 的基础概念。

## 1. 框架对比：Gin vs Express

Gin 和 Express 都是轻量级、非基于约定的 Web 框架，它们的核心设计理念非常相似：路由 + 中间件。

### 1.1 Hello World & 启动服务

**Express (Node.js)**
```javascript
const express = require('express')
const app = express()
const port = 3000

app.get('/', (req, res) => {
  res.send('Hello World!')
})

app.listen(port, () => {
  console.log(`Example app listening on port ${port}`)
})
```

**Gin (Go)**
```go
package main

import "github.com/gin-gonic/gin"

func main() {
    r := gin.Default() // 类似于 express()
    
    r.GET("/", func(c *gin.Context) {
        c.String(200, "Hello World!")
    })
    
    r.Run(":8080") // 类似于 app.listen
}
```

### 1.2 路由参数

**Express**
```javascript
app.get('/users/:id', (req, res) => {
    const id = req.params.id;
    res.json({ id: id, name: "User" });
});
```

**Gin**
```go
r.GET("/users/:id", func(c *gin.Context) {
    id := c.Param("id")
    c.JSON(200, gin.H{
        "id": id,
        "name": "User",
    })
})
```

### 1.3 中间件

**Express**
```javascript
// 全局中间件
app.use((req, res, next) => {
    console.log('Time:', Date.now());
    next();
});
```

**Gin**
```go
// 全局中间件
r.Use(func(c *gin.Context) {
    log.Println("Time:", time.Now())
    c.Next()
})
```

## 2. Go 基础知识（前端视角）

### 2.1 变量与常量 (Variables & Constants)

Go 是强类型语言，不同于 JS 的动态类型。

```go
// 变量声明
var name string = "Go"
var age int // 默认值为 0

// 类型推导
var name = "Go" 

// 简短声明 (仅在函数内部)
name := "Go" // 类似于 const/let，但必须初始化

// 常量
const PI = 3.14159
```

### 2.2 流程控制 (Control Flow)

**条件判断 (If/Else)**
Go 的 `if` 不需要括号，且支持初始化语句。

```go
// 基本用法
if age > 18 {
    fmt.Println("Adult")
} else {
    fmt.Println("Minor")
}

// 带初始化的 if (常用模式)
// err 只在 if 作用域内有效
if err := doSomething(); err != nil {
    log.Println(err)
}
```

**分支选择 (Switch)**
Go 的 `switch` 默认不需要 `break`，会自动终止。

```go
switch os := runtime.GOOS; os {
case "darwin":
    fmt.Println("OS X")
case "linux":
    fmt.Println("Linux")
default:
    fmt.Println("Other")
}
```

**循环 (Loops)**
Go 只有 `for` 循环，没有 `while`。

```go
// 1. 标准 for
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// 2. 类似于 while
i := 0
for i < 5 {
    fmt.Println(i)
    i++
}

// 3. 死循环 (常用于服务监听)
for {
    // ...
}

// 4. 遍历 (Range)
arr := []string{"a", "b"}
for index, value := range arr {
    fmt.Println(index, value)
}
```

### 2.3 函数 (Functions)

Go 函数支持多返回值，这在处理错误时非常常用。

```go
// 定义函数
func add(a int, b int) int {
    return a + b
}

// 多返回值
func swap(x, y string) (string, string) {
    return y, x
}

// 接收多返回值
a, b := swap("hello", "world")
```

### 2.4 集合类型 (Collections)

**数组 vs 切片 (Array vs Slice)**

- **Array**: 固定长度，值类型。`[3]int` 和 `[4]int` 是不同类型。
- **Slice**: 动态长度，引用类型（底层引用数组）。类似于 JS 的 `Array`。

```go
// Array
var a [2]string
a[0] = "Hello"
a[1] = "World"

// Slice (推荐)
p := []int{2, 3, 5, 7, 11}
p = append(p, 13) // 动态扩容
```

**映射 (Map)**
类似于 JS 的 `Object` 或 `Map`，无序键值对。

```go
m := make(map[string]int)
m["Answer"] = 42

// 检查键是否存在
v, ok := m["Answer"]
if ok {
    fmt.Println("Exist:", v)
}
delete(m, "Answer")
```

### 2.5 结构体 (Structs)

结构体是 Go 中定义复杂数据类型的核心，类似于 TypeScript 的 `interface` 或 Class 的属性部分。

```go
type User struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}

// 方法 (Methods) - 为结构体定义行为
func (u *User) SayHello() {
    fmt.Println("Hi, I am", u.Name)
}

user := User{Name: "Alice", Age: 30}
user.SayHello()
```

### 2.6 指针 (Pointers)

JS 对象默认引用传递，基础类型值传递。Go 中默认全是值传递，指针用于显式实现引用传递。

```go
func changeName(u *User) {
    u.Name = "Bob" // 修改原对象
}

u := User{Name: "Alice"}
changeName(&u) // 传入地址
```

### 2.7 JSON 处理与 Tags (JSON & Tags)

前端最常打交道的是 JSON 数据，Go 通过 Struct Tag 来控制序列化行为。

```go
import "encoding/json"

type Product struct {
    ID          int     `json:"id"`              // 对应 JSON key "id"
    Name        string  `json:"name"`            // 对应 JSON key "name"
    Description string  `json:"desc,omitempty"`  // 如果是零值（空字符串），则在 JSON 中忽略该字段
    IsOnSale    bool    `json:"-"`               // 永远不进行序列化/反序列化
    Price       float64 `json:"price,string"`    // 将数字转为字符串处理 (如 "12.5")
    private     string  // 小写开头的字段无法被导出，JSON 库无法访问
}

// 序列化
p := Product{ID: 1, Name: "Phone", IsOnSale: true}
b, _ := json.Marshal(p)
fmt.Println(string(b)) 
// Output: {"id":1,"name":"Phone"} (desc 被忽略, IsOnSale 被忽略)
```

**常见坑点：**
1. **大小写**：结构体字段首字母必须**大写**才能被导出（Public），否则 JSON 库读不到。
2. **omitempty**：零值（0, "", false, nil）会被忽略。如果想保留 `false` 或 `0`，不能用 `omitempty`，或者使用指针。
3. **Nullable 字段**：如果前端传 `null`，Go 中需要用指针类型（如 `*string`、`*int`）来接收，否则会变成零值。
4. **时间格式**：`time.Time` 默认序列化为 RFC3339 格式字符串（如 `2023-01-01T12:00:00Z`）。

### 2.8 零值与 Nil (Zero Values & Nil)

Go 没有 `undefined`，只有 `nil` 和零值。

**零值 (Zero Value)**
变量声明后未赋值时的默认值：
- `int` -> `0`
- `string` -> `""` (空字符串)
- `bool` -> `false`
- `pointer`, `interface`, `slice`, `map`, `channel`, `func` -> `nil`

**Nil 的特殊性**
对于前端来说，最令人困惑的是 Slice 和 Map 的 `nil` 行为。

```go
// Slice
var s1 []int         // nil slice
s2 := []int{}        // empty slice (非 nil)

json.Marshal(s1)     // -> null
json.Marshal(s2)     // -> []

// Map
var m1 map[string]int // nil map
m1["key"] = 1         // Panic! (不能向 nil map 写入)

m2 := make(map[string]int)
m2["key"] = 1         // OK
```

**建议**：
- 返回给前端数组时，如果希望是 `[]` 而不是 `null`，请显式初始化：`items := make([]string, 0)` 或 `items := []string{}`。

### 2.9 接口 (Interfaces)

Duck Typing：只要实现了接口定义的方法，就视为实现了该接口。

```go
type Speaker interface {
    Speak() string
}

type Dog struct{}
func (d Dog) Speak() string { return "Woof!" }

var s Speaker = Dog{}
```

### 2.10 并发编程 (Concurrency)

**核心概念：进程、线程与协程**

- **进程 (Process)**: 操作系统资源分配的最小单位，拥有独立的内存空间, windows电脑打开应用可以看到进程、线程。
- **线程 (Thread)**: CPU 调度的最小单位，共享进程内存。上下文切换开销较大（MB级别栈）。
- **协程 (Goroutine)**: Go 语言层面的轻量级线程。
  - **优势**: 
    - 极小的内存占用（初始仅几KB）。
    - 极低的切换开销（用户态调度，无需陷入内核）。
    - GMP 模型高效调度（Go Runtime 管理）。

**并发 vs 并行**
- **并发 (Concurrency)**: 逻辑上同时处理多个任务（交替执行）。
- **并行 (Parallelism)**: 物理上同时执行多个任务（多核 CPU）。

**Goroutine 使用**

```go
go func() {
    fmt.Println("I'm running in a goroutine")
}()
```

**通道 (Channel)**
Go 奉行 "不要通过共享内存来通信，而要通过通信来共享内存"。Channel 是 Goroutine 之间的通信管道。

```go
// 创建 channel
messages := make(chan string)

// 发送数据 (在 goroutine 中)
go func() { messages <- "ping" }()

// 接收数据 (阻塞等待)
msg := <-messages
fmt.Println(msg) // "ping"
```

**Select 多路复用**
类似于 Switch，但用于 Channel，处理多个通道的通信。

```go
select {
case msg1 := <-c1:
    fmt.Println("received", msg1)
case msg2 := <-c2:
    fmt.Println("received", msg2)
case <-time.After(time.Second):
    fmt.Println("timeout")
}
```

### 2.11 错误处理 (Error Handling)

Go 不使用 try/catch，而是显式返回 error。

```go
result, err := someFunction()
if err != nil {
    // 处理错误
    return
}
```

### 2.12 Panic & Recover

仅用于不可恢复的致命错误，配合 defer 使用。

```go
defer func() {
    if r := recover(); r != nil {
        fmt.Println("Recovered:", r)
    }
}()
panic("crash")
```

### 2.13 ORM (GORM)

GORM 是 Go 语言中最流行的 ORM 库，类似于 Node.js 的 TypeORM 或 Prisma。

**定义模型 (Model)**

```go
type User struct {
  gorm.Model        // 内嵌字段，包含 ID, CreatedAt, UpdatedAt, DeletedAt
  Name string
  Age  int
}
```

**增删改查 (CRUD)**

```go
// Create
db.Create(&User{Name: "Alice", Age: 18})

// Read
var user User
db.First(&user, 1) // 根据 ID 查询
db.Where("name = ?", "Alice").First(&user) // 条件查询

// Update
db.Model(&user).Update("Name", "Bob")

// Delete
db.Delete(&user, 1)
```

**关联查询：Preload vs Joins**

在处理关联关系（如 `Product` 属于 `Category`）时，GORM 提供了两种主要方式：

1. **Preload (推荐)**
   - **原理**: 执行两条 SQL。先查主表，再根据 ID 查关联表。
   - **优点**: 简单，自动填充嵌套结构体。
   - **缺点**: 多一次数据库交互。
   ```go
   db.Preload("Category").Find(&products)
   ```

2. **Joins**
   - **原理**: 执行一条 SQL (`LEFT JOIN`)。
   - **优点**: 一次查询，性能稍好。
   - **缺点**: 如果要填充嵌套结构体，需要手动 `Select` 映射，比较繁琐。通常用于**筛选**而非**加载**数据。
   ```go
   // 仅用于筛选 (找出分类名为 "Books" 的商品)
   db.Joins("Category").Where("Category.name = ?", "Books").Find(&products)
   ```

**指针字段 (*Type)**

在 GORM 模型或查询参数中，经常看到 `*string` 或 `*int`。
- **目的**: 区分 "零值" (0, "") 和 "未赋值" (nil/null)。
- **场景**: 
  - 数据库字段允许 NULL。
  - 前端传参时，不传该字段表示不更新/不筛选，传了 0 表示更新为 0。

```go
// 如果 Age 是 int，传 0 会被 GORM 认为是零值而忽略（在使用 Updates 时）
// 如果 Age 是 *int，传 0 (指针指向0) 会被更新，传 nil 则忽略
type User struct {
    Age *int
}
```

## 3. 工具库类比 (NPM vs Go Modules)

| 功能 | Node.js (NPM) | Go (Go Modules) | 说明 |
| :--- | :--- | :--- | :--- |
| 包管理 | `npm` / `yarn` | `go mod` | `go mod init`, `go mod tidy` |
| 配置文件 | `package.json` | `go.mod` | 依赖版本管理 |
| 锁文件 | `package-lock.json` | `go.sum` | 确保版本一致性 |
| 依赖安装 | `npm install <pkg>` | `go get <pkg>` | 下载并添加依赖 |
| 热重载 | `nodemon` | `air` | 推荐使用 cosmtrek/air |
| 环境变量 | `dotenv` | `godotenv` | joho/godotenv |
| 数据校验 | `joi` / `zod` | `validator` | go-playground/validator |
| ORM | `Prisma` / `TypeORM` | `GORM` / `Ent` | gorm.io/gorm |
| 文档生成 | `Swagger UI` | `Swag` | swaggo/swag |
| 脚本命令 | `npm run ...` | `Makefile` | Go 项目通常使用 Makefile 或 Taskfile |

### 3.1 关于 Scripts 与 Makefile

前端开发习惯在 `package.json` 的 `scripts` 中定义命令（如 `npm run dev`, `npm run build`）。
Go 语言本身没有内置类似的脚本管理器，但社区约定俗成使用 **Makefile** 来管理项目命令。

**package.json**
```json
{
  "scripts": {
    "dev": "nodemon index.js",
    "build": "tsc",
    "lint": "eslint ."
  }
}
```

**Makefile**
```makefile
dev:
	air

build:
	go build -o bin/server main.go

lint:
	golangci-lint run
```

使用方式：在终端直接输入 `make dev` 或 `make build`。

> **注意**：对于复杂的脚本逻辑（如数据库迁移、Docker 编排），通常会创建 `scripts/` 目录存放 shell 脚本（如 `scripts/init_db.sh`），然后在 Makefile 中调用它们。


## 4. 环境搭建

Go 环境搭建请参考官方文档，此处不再赘述：
- **Go github 仓库**: [https://github.com/golang/go](https://github.com/golang/go)
- **Go 工具包**: [https://pkg.go.dev/](https://pkg.go.dev/)
- **Go 下载与安装**: [https://go.dev/dl/](https://go.dev/dl/)
- **编辑器配置 (VS Code)**: [https://github.com/golang/vscode-go](https://github.com/golang/vscode-go)
