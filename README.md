# FileHub

一个简单的 HTTP 文件服务，使用 Go 标准库实现，构建后是单个二进制。

## 代码结构

```text
cmd/filehub/                    # 命令行入口
internal/filehub/
  *.go                          # 服务端逻辑
  web/
    templates/                  # HTML 模板
    static/                     # 前端 CSS/JS
```

## 已实现

- 登录鉴权，支持管理员、普通用户和 anonymous 只读访问。
- 指定网页根目录，所有文件操作都限制在根目录内。
- 目录浏览、单文件下载、目录 zip 下载。
- 多文件和目录上传，支持重名检测和覆盖确认。
- 新建目录、重命名、删除、隐藏、文件类型标记。
- 名称排序、时间排序、搜索、分页、局部刷新。
- 文件预览，支持常见文本和 xlsx。
- 管理后台 `/admin`，支持配置写回和元数据管理。
- `/healthz` 健康检查。

## 本地运行

使用配置文件：

```bash
go run ./cmd/filehub -config config.example.json
```

也可以继续使用命令行参数，命令行参数会覆盖配置文件中的同名配置：

```bash
go run ./cmd/filehub \
  -addr :8080 \
  -root /tmp/share \
  -user admin \
  -pass 'change-me' \
  -max-upload 10G
```

打开：

```text
http://127.0.0.1:8080/
```

默认进入 anonymous 只读视图，右上角可登录管理员账号。

## 构建

```bash
./build.sh                 # 当前平台
./build.sh linux amd64
./build.sh linux arm64
./build.sh darwin amd64
./build.sh darwin arm64
./build.sh all             # linux/darwin x amd64/arm64
```

产物输出到 `dist/`。
