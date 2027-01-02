FROM node:22-alpine AS builder
WORKDIR /site
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/src ./src
COPY frontend/public ./public
RUN npm run build

FROM caddy:2-alpine
COPY frontend/Caddyfile /etc/caddy/Caddyfile
COPY --from=builder /site/public /srv/website
COPY Game/art/hall.png Game/art/roles.png Game/art/crest.svg Game/ui/fonts/DejaVu*.ttf Game/ui/fonts/dejavu-license.txt /srv/website/assets/
