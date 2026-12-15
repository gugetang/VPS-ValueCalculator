# VPS 剩余价值计算器

续费价 + 币种 + 周期 + 到期日，实时算剩余价值。溢价/成交价双向联动，结算币种可选，汇率来自 Google Finance 实时报价（服务端抓取，缓存 5 分钟）。

## Docker 部署
```bash
docker build -t vps-value-calc .
docker run -d --name vps-value-calc --restart unless-stopped -p 8080:8080 vps-value-calc
```
## 直接运行
```bash
PORT=8080 node server.js
```
作者 Alilang

## 多架构镜像（amd64 / arm64）
```bash
docker buildx build --platform linux/amd64,linux/arm64 -t <你的镜像名> --push .
```
基础镜像 node:22-alpine 官方支持 amd64/arm64，无需改代码。
