# 设置目标操作系统为 Linux
export GOOS=linux

# 设置目标 CPU 架构，例如 amd64
export GOARCH=amd64

# 运行 go build 命令
go build -trimpath -o ./build/attendance