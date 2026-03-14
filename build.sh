# 1. 设置 GOOS 和 GOARCH 为 wasm
export GOOS=js
export GOARCH=wasm

# 2. 编译 Go 代码为 WASM
GOOS=js GOARCH=wasm go build -o main.wasm .

# 3. 复制 wasm_exec.js（从 Go 安装目录）
#cp $(go env GOROOT)/misc/wasm/wasm_exec.js .

# 4. 启动本地服务器
#python3 -m http.server 7777

# 5. 在浏览器中打开 http://localhost:7777

