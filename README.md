基于 Go 实现的造纸卷取机调度 Web 项目，一款后端服务，处理换卷引纸指令、卷径校验与纸卷批次下发。

# PaperReel Turn

造纸卷取机 / 换卷引纸指令扇出投递

Read `PROJECT.md` for the product scope, who uses it, and what the records mean. This is not a generic CMS.

## Run

```bash
set GOTOOLCHAIN=local
set CGO_ENABLED=0
go test ./... -count=1
go run ./cmd/server -addr 127.0.0.1:8080 -db ./data.sqlite
go run ./cmd/seed -db ./data.sqlite
```

Open http://127.0.0.1:8080/ for the console.
