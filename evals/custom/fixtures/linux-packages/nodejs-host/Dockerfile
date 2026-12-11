# Eval fixture: the nodejs-service application on a Debian 12 host (see
# evals/custom/fixtures/linux-packages/README.md). The image stands in for the
# Linux host the service runs on as a plain process; Debian, not Alpine,
# because the Linux system packages exist only for glibc distributions.
#
#   docker build -t nodejs-host-eval .
FROM node:22-bookworm-slim
ENV NODE_ENV=production
WORKDIR /app
COPY package*.json ./
RUN npm install --omit=dev
COPY . .
EXPOSE 8080
CMD ["node", "server.js"]
