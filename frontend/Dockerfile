# Etapa 1: compila o Angular em arquivos estáticos.
FROM node:24-alpine AS build
WORKDIR /src
# Dependências em camada separada: só reinstala se package*.json mudarem.
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
RUN npm run build

# Etapa 2: nginx sem privilégios de root, só com os arquivos prontos.
FROM nginxinc/nginx-unprivileged:stable-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist/frontend/browser /usr/share/nginx/html
EXPOSE 4200
