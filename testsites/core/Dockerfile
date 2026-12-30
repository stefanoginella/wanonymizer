# The WP-CLI image of the test site.
FROM wordpress:cli-3.0.1-php8.3

# Without this package, the "wp db" commands cannot sign in to MySQL 8.4.
USER root
RUN apk add --no-cache mariadb-connector-c

# The owner of the files in the WordPress image. The user www-data has
# another number here.
USER 33:33
ENV HOME=/tmp
