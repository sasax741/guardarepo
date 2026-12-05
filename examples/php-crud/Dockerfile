FROM php:8.3-cli-alpine

WORKDIR /app

COPY . .

RUN mkdir -p var

EXPOSE 8080

CMD ["php", "-S", "0.0.0.0:8080", "-t", "public", "public/index.php"]
