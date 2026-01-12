.PHONY: all run build swagger clean

# 项目名称
APP_NAME := gin-mall

# 默认目标
all: run

# 运行项目 (使用 air 热重载)
run:
	air

# 仅运行 Go 程序
run-go:
	go run main.go

# 编译项目
build:
	go build -o $(APP_NAME) .

# 生成 Swagger 文档
swagger:
	swag init --parseDependency

# 清理构建文件
clean:
	rm -f $(APP_NAME)
	rm -rf tmp
