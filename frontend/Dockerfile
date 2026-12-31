# ---------- Stage 1: Build React app with Node ----------
FROM node:22-alpine AS builder

WORKDIR /app

# Layer caching: install node_modules only when package*.json changes
COPY package.json package-lock.json ./
RUN npm ci

COPY . .
# Produces static HTML/CSS/JS inside /app/dist
RUN npm run build

# ---------- Stage 2: Serve static files with Nginx (super fast & tiny!) ----------
FROM nginx:alpine

# Copy custom Nginx config + built static files from Stage 1
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80