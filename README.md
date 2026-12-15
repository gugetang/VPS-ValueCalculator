# VPS 剩余价值计算器

续费价 + 币种 + 周期 + 到期日，实时算剩余价值。溢价/成交价双向联动，结算币种可选，半透明磨砂玻璃、绿色按钮/边框，暗色/亮色/跟随系统，中英切换，汇率来自 Google Finance 实时报价（服务端抓取，缓存 5 分钟）。「复制图片」可接入 Nodeimage 图床，生成原图 / Markdown / Html / BBcode 四种链接（需配置密钥，见下）。

## Docker 部署
```bash
docker build -t vps-value-calc .
docker run -d --name vps-value-calc --restart unless-stopped -p 6699:6699 vps-value-calc
```
或用 Compose（docker-compose.yml）：
```yaml
services:
  VPS-ValueCalculator:
    image: ghcr.io/gugetang/vps-valuecalculator:latest
    container_name: VPS-ValueCalculator
    restart: unless-stopped
    init: true
    ports:
      - "6699:6699"
    environment:
      # 可选：填 Nodeimage API 密钥后「复制图片」会上传图床并生成链接；不填则该功能不可用
      - NODEIMAGE_API_KEY=
```
图床密钥在 https://www.nodeimage.com/ 申请，只放服务器环境变量，不要写进代码或提交到仓库。上传接口有基础防刷：单 IP 每小时最多 60 次、单图最大 10MB、仅 png/jpg/gif/webp。
```bash
docker compose up -d
```
打开 http://<服务器IP>:6699

## 直接运行（Go）
```bash
go run .  # 默认端口 6699，可用 PORT 环境变量改
```
作者 Alilang

## 多架构镜像（amd64 / arm64）
```bash
docker buildx build --platform linux/amd64,linux/arm64 -t <你的镜像名> --push .
```
Go 单二进制，GitHub Actions 自动构建 amd64/arm64 多架构镜像。

## 登录保护（可选）

部署时设置环境变量 `LOGIN_USER` 和 `LOGIN_PASS`，打开设置需先登录；不设置则不登录。

```yaml
    environment:
      - LOGIN_USER=admin
      - LOGIN_PASS=your-password
      - NODEIMAGE_API_KEY=your-key
```
