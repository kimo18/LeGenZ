FROM node:22-alpine
RUN apk add --no-cache chromium && npm install --no-audit --no-fund playwright-core@1.66.1 --prefix /qa
WORKDIR /qa
COPY check.cjs ./
