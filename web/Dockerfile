# Production image. Requires a fresh bundle on the host first:
#   make build-web && docker compose up --build -d
FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY dist /usr/share/nginx/html
EXPOSE 80
