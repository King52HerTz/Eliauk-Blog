# Eliauk Blog

基于 Vue 3 + Go 的个人博客系统，二次开发自 [monkey-papa/POEMON-BLOG](https://github.com/monkey-papa/POEMON-BLOG)。

原项目已经提供了文章、评论、后台、相册、友链等完整博客骨架。我在这个基础上做了一轮偏个人使用的改造：调整页面风格，保留适合自己的模块，去掉暂时用不上的部分，并补了留言墙、说说、今日状态、友链审核等功能。

视觉风格上参考了我比较喜欢的番《关于邻家的天使大人不知不觉把我惯成了废人这档子事》（日文名：`お隣の天使様にいつの間にか駄目人間にされていた件`）里的椎名真昼，所以整体会偏清爽、柔和一点。

> ちゃんと甘えてください。
>
> 中文：请好好依靠我吧。

这个仓库不是纯主题包，重点还是希望别人 Fork 后能比较快地跑起来，再改成自己的博客。

## 预览

| 首页 | 文章详情 |
| --- | --- |
| ![首页](docs/screenshots/首页.png) | ![文章详情页](docs/screenshots/文章详情页.png) |

| 留言墙 | 说说页面 |
| --- | --- |
| ![留言墙](docs/screenshots/留言墙.png) | ![说说页面](docs/screenshots/说说页面.png) |

| 后台管理 | 主题效果 |
| --- | --- |
| ![后台管理页面](docs/screenshots/后台管理页面.png) | ![真昼](docs/screenshots/真昼.png) |

## 主要功能

### 内容管理

- 文章发布、编辑、删除、推荐、公开状态管理
- 分类与标签管理
- Markdown 编辑与代码高亮
- 文章评论、点赞、文章摘要

### 互动模块

- 留言墙：登录用户可以留言，后台可以删除管理
- 说说：后台发布文字和图片，前台支持点赞与评论
- 友链：用户申请后进入审核流程，通过后才展示
- 相册、关于我、用户中心

### 个性化与后台

- 绿色清爽主题、樱花飘落、看板娘、返回顶部样式
- 首页“今日状态”卡片，后台可维护
- 后台首页、登录页、友链管理、留言管理、说说管理等页面整理
- 邮箱验证码、用户登录注册、头像上传、JWT 登录态

和原项目相比，这版删掉或弱化了一些我自己用不上的模块，比如表白墙、原作者音乐播放器等，让整体更接近一个个人记录站。

## 技术栈

| 部分 | 技术 |
| --- | --- |
| 前端 | Vue 3、TypeScript、Vite、Element Plus、Pinia |
| 后端 | Go、Gin、GORM、JWT |
| 数据库 | MySQL 5.7+ / MySQL 8 |
| 部署 | Nginx、systemd、Docker Compose |

环境建议：

- Node.js >= 20
- Go >= 1.24
- MySQL >= 5.7

## 目录结构

```text
Eliauk-Blog/
├── My-Blog-Vue3/          # 前端项目
│   ├── src/views/         # 页面
│   ├── src/api/           # 接口封装
│   ├── src/assets/        # 图片、样式、主题资源
│   ├── src/utils/         # 工具函数与站点常量
│   └── vite.config.ts
├── My-Blog-Go/            # 后端项目
│   ├── config/            # 配置与数据库连接
│   ├── handlers/          # 接口处理
│   ├── models/            # 数据模型
│   ├── routes/            # 路由注册
│   ├── database/          # 初始化 SQL
│   └── main.go
├── docs/screenshots/      # README 截图
├── docker-compose.yml     # Docker 本地启动示例
├── .env.example           # 后端环境变量模板
└── README.md
```

## 快速启动

### 1. 克隆项目

```bash
git clone https://github.com/your-name/Eliauk-Blog.git
cd Eliauk-Blog
```

如果你是 Fork 后使用，把地址换成自己的仓库地址即可。

### 2. 初始化数据库

先创建数据库并导入基础表：

```bash
mysql -u root -p -e "CREATE DATABASE myblog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p myblog < My-Blog-Go/database/schema.sql
```

初始化后会有一个后台账号：

```text
账号：admin
密码：admin123
```

第一次登录后请立刻修改密码。这个默认账号只是为了让项目能快速跑起来。

### 3. 配置后端

```bash
cd My-Blog-Go
cp .env.example .env
```

至少修改这些配置：

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_db_password
DB_NAME=myblog

JWT_SECRET=replace-with-a-long-random-secret
SERVER_PORT=8001
ENVIRONMENT=development
CORS_ALLOWED_ORIGINS=http://localhost:81,http://127.0.0.1:81
```

邮箱、AI 摘要、天气接口都可以先留空，不影响基础博客启动。需要验证码邮件时，再配置：

```env
EMAIL_FROM=your_email@example.com
EMAIL_PASSWORD=your_smtp_authorization_code
EMAIL_SMTP_HOST=smtp.example.com
EMAIL_SMTP_PORT=465
```

启动后端：

```bash
go mod download
go run .
```

检查后端是否正常：

```bash
curl http://localhost:8001/health
curl http://localhost:8001/ready
```

### 4. 配置并启动前端

```bash
cd ../My-Blog-Vue3
npm install
npm run dev
```

默认访问：

```text
前台：http://localhost:81
后台：http://localhost:81/admin
后端：http://localhost:8001
```

开发环境接口地址在 `My-Blog-Vue3/.env.development`：

```env
VITE_API_BASE_URL=http://localhost:8001/api
VITE_WEB_URL=http://localhost:8001
VITE_SITE_URL=http://localhost:81
```

## Docker 启动

只想快速看效果，可以直接：

```bash
docker compose up -d --build
```

然后访问：

```text
http://localhost:8080
```

Docker Compose 会启动：

- `mysql`：数据库
- `backend`：Go 后端，端口 `8001`
- `frontend`：Nginx 托管前端，端口 `8080`

这个配置偏本地体验。上线前请把 `docker-compose.yml` 里的数据库密码、`JWT_SECRET`、站点地址等换掉。

## Fork 后最该改哪些地方

下面这些地方建议按顺序改。先让项目跑起来，再慢慢替换成自己的内容，会舒服很多。

### 1. 前端站点常量

文件：`My-Blog-Vue3/src/utils/constant.ts`

常用项：

| 配置 | 说明 |
| --- | --- |
| `siteName` | 站点名称 |
| `bossEmail` | 博主邮箱，用于展示或通知 |
| `qqNumber` | QQ 号，不需要可留空 |
| `wechatId` | 微信号，不需要可留空 |
| `userId` | 博主用户 ID，一般是你的管理员用户 ID |
| `qiniuUploadEntrance` | 图床或对象存储访问域名 |
| `defaultAvatar` | 默认头像 |
| `defaultBackground` | 默认背景 |
| `favoriteVideo` / `toolsVideo` | 页面视频地址，不需要可留空 |

### 2. 前端环境变量

开发环境：

```text
My-Blog-Vue3/.env.development
```

生产环境：

```text
My-Blog-Vue3/.env.production
```

生产环境常见写法：

```env
VITE_API_BASE_URL=https://your-domain.com/api
VITE_WEB_URL=https://your-domain.com
VITE_SITE_URL=https://your-domain.com
```

如果前端和后端通过同一个 Nginx 域名反代，也可以使用：

```env
VITE_API_BASE_URL=/api
```

### 3. 页面文案与个人信息

常改文件：

| 文件 | 用途 |
| --- | --- |
| `My-Blog-Vue3/index.html` | 浏览器标题、favicon、加载页文字 |
| `My-Blog-Vue3/src/views/about.vue` | 关于我页面文案、签名、信纸样式 |
| `My-Blog-Vue3/src/views/friend.vue` | 本站友链信息、友链申请说明 |
| `My-Blog-Vue3/src/views/index.vue` | 首页模块、外部按钮跳转 |
| `My-Blog-Vue3/src/views/common/NavMenu.vue` | 顶部导航与下拉菜单 |
| `My-Blog-Vue3/src/views/common/MahiruWaifu.vue` | 看板娘按钮与交互 |
| `My-Blog-Vue3/src/utils/sakura.ts` | 樱花特效数量、速度、透明度 |

如果你不想保留当前主题图片，可以直接替换 `My-Blog-Vue3/src/assets/theme/` 下的资源。图片文件名不变时，代码基本不用动。

### 4. 后端环境配置

文件：`My-Blog-Go/.env`

常用项：

| 配置 | 说明 |
| --- | --- |
| `DB_*` | 数据库连接 |
| `JWT_SECRET` | JWT 密钥，生产环境必须换 |
| `EMAIL_*` | 邮箱验证码 SMTP |
| `AI_*` | AI 摘要接口，可选 |
| `WEATHER_*` | 天气接口，可选 |
| `SITE_NAME` | 邮件模板等地方使用的站点名称 |
| `SITE_URL` | 站点地址 |
| `CORS_ALLOWED_ORIGINS` | 前端域名白名单 |
| `SERVER_PORT` | 后端端口 |

### 5. 后台里可以直接改的内容

项目跑起来后，很多内容可以进后台改，不一定要改源码：

- 网站基础信息
- 文章、分类、标签
- 友链审核
- 留言墙管理
- 说说发布与评论管理
- 今日状态
- 禁用词
- 用户状态与权限

后台地址：

```text
http://localhost:81/admin
```

## 生产部署参考

### 1. 构建前端

先改 `My-Blog-Vue3/.env.production`：

```env
VITE_API_BASE_URL=https://your-domain.com/api
VITE_WEB_URL=https://your-domain.com
VITE_SITE_URL=https://your-domain.com
```

构建：

```bash
cd My-Blog-Vue3
npm run build
```

构建产物在：

```text
My-Blog-Vue3/dist
```

### 2. 编译后端

Linux amd64 服务器：

```bash
cd My-Blog-Go
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o server .
```

Windows PowerShell 写法：

```powershell
cd My-Blog-Go
$env:GOOS = "linux"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w" -o .\server .
Remove-Item Env:GOOS
Remove-Item Env:GOARCH
Remove-Item Env:CGO_ENABLED
```

### 3. systemd 示例

假设后端放在 `/opt/blog/server`，`.env` 也在 `/opt/blog/.env`：

```ini
[Unit]
Description=Eliauk Blog Backend
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/blog
ExecStart=/opt/blog/server
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

常用命令：

```bash
sudo systemctl daemon-reload
sudo systemctl enable my-blog
sudo systemctl start my-blog
sudo systemctl status my-blog
sudo journalctl -u my-blog -f
```

### 4. Nginx 示例

```nginx
server {
    listen 80;
    server_name your-domain.com;

    root /var/www/blog;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:8001/api/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;
    }
}
```

配置 HTTPS 可以使用宝塔、1Panel、Certbot 或其他方式，核心是让前端静态文件走 Nginx，让 `/api/` 转发到 Go 服务。

## 常见问题

### 邮箱验证码发不出去

检查 `EMAIL_FROM`、`EMAIL_PASSWORD`、`EMAIL_SMTP_HOST`、`EMAIL_SMTP_PORT`。很多邮箱需要填写 SMTP 授权码，不是登录密码。

### 前端请求后端失败

检查三处：

- `My-Blog-Vue3/.env.development` 或 `.env.production`
- 后端 `.env` 里的 `SERVER_PORT`
- 后端 `.env` 里的 `CORS_ALLOWED_ORIGINS`

### 上传图片失败

先确认用户中心里的对象存储信息是否填写完整；如果你不使用七牛云，可以按自己的存储服务改 `resource`、`image` 相关接口。

### 友链申请为什么没有立刻展示

这版改成了审核流程。用户提交后，站长需要在后台友链管理里审核，通过后才会出现在前台。

### Docker 启动后看不到自己的数据

Docker Compose 使用的是容器里的 MySQL 数据卷，和你本机或服务器原来的 MySQL 不是同一个库。想迁移数据，需要单独导入导出。

## 开源说明

这个公开版本已经排除了：

- 真实 `.env`
- 数据库密码、邮箱授权码、API Key、天气 Key、对象存储密钥
- 后端二进制文件
- 本地部署压缩包
- `node_modules`、`dist`、测试结果
- 本地私有图片目录 `photo/`、`tianshi_photo/`

提交自己的仓库前，建议再搜索一次敏感信息。密钥进了公开仓库以后，最稳妥的处理不是删除提交，而是立即去对应平台重置密钥。

## 致谢

感谢 [monkey-papa/POEMON-BLOG](https://github.com/monkey-papa/POEMON-BLOG) 提供原始项目。这个仓库是在它基础上的个人化二次开发版本。

## License

MIT License。
