# Production image: expects `npm run build` to have been run locally or in CI.
# This avoids npm registry issues inside Docker on restricted networks.
FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY dist /usr/share/nginx/html
EXPOSE 80
