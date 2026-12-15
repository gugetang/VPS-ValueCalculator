# VPS 剩余价值计算器

续费价 + 币种 + 周期 + 到期日，实时算剩余价值。溢价/成交价双向联动，结算币种可选，半透明磨砂玻璃、绿色按钮/边框，暗色/亮色/跟随系统，中英切换，汇率来自 Google Finance 实时报价（服务端抓取，缓存 5 分钟）。

## Docker 部署
```bash
docker build -t vps-value-calc .
docker run -d --name vps-value-calc --restart unless-stopped -p 6699:6699 vps-value-calc
```
或用 Compose（docker-compose.yml）：
```yaml
services:
  VPS-Value-Calculator:
    image: ghcr.io/gugetang/vps-value-calculator:latest
    container_name: VPS-Value-Calculator
    restart: unless-stopped
    init: true
    ports:
      - "6699:6699"
```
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
