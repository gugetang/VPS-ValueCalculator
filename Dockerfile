FROM node:22-alpine
WORKDIR /app
COPY server.js index.html ./
ENV PORT=6699
EXPOSE 6699
CMD ["node","server.js"]
