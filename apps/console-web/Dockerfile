# ── Build stage ─────────────────────────────────────────────
FROM node:20-alpine AS builder

WORKDIR /app

# Install dependencies first (layer caching). postinstall 脚本依赖 scripts/，
# 因此先复制 package*.json 与 scripts，再 npm ci。
COPY package*.json ./
COPY scripts ./scripts
RUN npm ci

# Copy source and build production bundle
COPY . .
RUN npm run build

# ── Runtime stage ───────────────────────────────────────────
FROM nginx:alpine

# Copy built static assets from builder
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy SPA-aware nginx server config (try_files fallback to /index.html)
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
