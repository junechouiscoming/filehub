# FileHub

一个适合放在 `ecs-zj` 上临时使用的简单 HTTP 文件服务，使用 Go 标准库实现，构建后是单个二进制。

## 代码结构

```text
cmd/filehub/                    # 命令行入口
internal/filehub/
  app.go                        # 应用初始化、路由注册、健康检查、请求日志
  config.go                     # 配置加载和命令行参数
  auth.go                       # 登录、会话 cookie、Basic Auth、下载 token
  admin_handlers.go             # 管理后台页面、配置写回、元数据管理
  page_handlers.go              # 首页和列表 API 处理器
  listing.go                    # 目录列表、排序、分页、面包屑数据
  download_handler.go           # 文件/目录下载和 zip 打包
  upload_handlers.go            # 上传、覆盖检查、上传保存
  file_actions.go               # 新建目录、重命名、删除、隐藏、类型设置
  metadata.go                   # `.filehub-meta.json` 读写和新文件标记
  paths.go                      # 相对路径清洗、根目录限制、anonymous 可见性
  preview.go                    # 文本、Markdown、代码和 xlsx 预览
  filetypes.go                  # 文件类型识别和展示标签
  format.go                     # URL、文件名、大小格式化等工具函数
  templates.go                  # 模板和前端静态资源 embed
  types.go                      # 应用、会话、页面数据结构
  web/
    templates/                  # Go HTML 模板
    static/                     # 前端 CSS/JS，运行时通过 `/assets/` 提供
```

## 已实现

- Web 登录鉴权，默认未登录为 anonymous 只读视图；仍兼容 admin Basic Auth 请求。
- 自定义网页根目录，所有文件操作都被限制在该目录内。
- 浏览目录和下载单个文件。
- 下载目录时按 zip 流式打包，zip 内会保留被下载目录作为外层目录。
- 单击文件行可复制下载链接；管理员和普通用户链接使用短期签名，访客链接由后端按可见性校验。
- 上传多个文件。
- 上传目录，浏览器支持 `webkitdirectory` 时会保留目录相对路径。
- 上传前检测同名文件或目录，确认后才覆盖。
- 上传进度以左下角悬浮队列展示，不占用表格布局；多文件会显示多条任务，完成后显示绿色对号并淡出。
- Web UI 新建目录。
- 名称和修改时间排序。
- 文件名模糊搜索。
- Web 登录和退出。
- 管理员后台页面 `/admin`，可分模块管理用户、密码、访客目录、基础权限和元数据；需要通过 `-config` 启动才允许写回配置文件。
- 分页浏览。
- 目录切换、排序、搜索、分页和每页数量切换使用局部刷新，表头保持稳定，只更新表格内容和分页信息。
- 按目录、压缩包、图片、表格、文档、可执行文件等类型区分展示。
- 删除文件或目录，删除前弹窗确认。
- 文件预览弹窗，支持文本、日志、JSON、YAML、Shell、Python、Go、Markdown 渲染和 xlsx 表格等常见格式，带语法高亮、弹窗内搜索和复制。
- 上传大小限制。
- anonymous 只读访问，默认不登录就是 anonymous，只展示 `anonymous_dirs` 配置的相对目录列表。
- `/healthz` 健康检查。

## 建议补充功能

- TLS：建议生产使用时放到 Nginx/Caddy 后面做 HTTPS 和访问控制。
- 审计日志：记录用户名、来源 IP、上传/下载路径和大小。
- 只读模式：临时分享时关闭上传和新建目录。
- 权限分级：不同用户映射不同根目录或只读/读写权限。
- 断点/大文件上传：如果经常传几十 GB 文件，可加 tus 或分片上传。
- 文件校验：上传后展示 SHA256，下载前后可对账。
- 过期链接：为单个文件生成短期下载链接。
- 删除/重命名：默认不建议开，避免误操作；确实需要时可以加二次确认。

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

默认打开页面不需要登录，会进入 anonymous 只读视图。右上角登录后进入管理员视图，管理员可以上传、新建目录和删除。

登录后会回到管理员根目录 `/`，不会继续沿用 anonymous 视图下的当前路径，避免访客相对路径在管理员根目录下解析成 404。

浏览器选择目录上传时，可能会提示是否允许网站读取目录中的多个文件。这是浏览器的安全确认，网页代码不能跳过。若想避免这个弹窗，可以先把目录压缩成 zip 再按普通文件上传。

上传队列只展示本次浏览器发起的上传任务；上传完成后会局部刷新当前列表，不改变当前目录、排序和分页大小，新文件会显示 `new` 气泡。

打开：

```text
http://127.0.0.1:8080/
```

页面默认进入 anonymous 视图，右上角可登录管理员账号。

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
