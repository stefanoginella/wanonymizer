#!/bin/sh
# Builds the core test site from nothing, three times: on MySQL, on
# MariaDB, and on MariaDB with latin1 tables. It needs Docker, and the
# network for the images. At the end, also after an error, it removes its
# containers, networks, volumes, and temporary files.
# Usage: testsites/core/build.sh
set -eu

# compose.yaml gives the web server this name.
site_url=http://core-site.test

# Made up, as all passwords of this site.
admin_password=local-admin-word

# Two runs at the same time do not share a container.
project=wanonymizer-core-build-$$

fail() {
	echo "build: $1" >&2
	exit 1
}

compose() {
	docker compose --progress quiet --project-name "$project" \
		--file compose.yaml "$@"
}

wp() {
	compose exec -T wp-cli wp "$@"
}

# use_build <build> sets the variables of compose.yaml. The builds differ
# in nothing else.
use_build() {
	case $1 in
	mysql) SITE_SERVER=mysql SITE_CHARSET=utf8mb4 ;;
	mariadb) SITE_SERVER=mariadb SITE_CHARSET=utf8mb4 ;;
	latin1) SITE_SERVER=mariadb SITE_CHARSET=latin1 ;;
	*) fail "unknown build: $1" ;;
	esac
	export SITE_SERVER SITE_CHARSET
}

remove_containers() {
	compose down --volumes --rmi local --timeout 5
}

start_containers() {
	compose up --detach --wait "$SITE_SERVER" wp-cli
}

# The database server makes the database in its own character set. The
# reset makes it again, in the character set of the site.
install_wordpress() {
	wp db reset --yes
	wp core install --url="$site_url" --title='Core test site' \
		--admin_user=admin --admin_password="$admin_password" \
		--admin_email=admin@example.net --skip-email
}

# Puts the values of planted.json and harmless.json into the site. A later
# part uses what an earlier one made.
fill_site() {
	for part in settings users media posts design comments requests; do
		wp eval-file "/site/fill/$part.php"
	done
	wp eval-file /site/fill/forms.php "$admin_password"
}

# Writes the secrets that WordPress made itself, and the names of all that
# the site stores. Each build has other secrets, but the same names.
record_site() {
	wp eval-file /site/record/secrets.php >"$new/secrets-$1.json"
	if [ ! -e "$new/names.txt" ]; then
		wp eval-file /site/record/names.php >"$new/names.txt"
		return
	fi
	wp eval-file /site/record/names.php | diff "$new/names.txt" - >&2 ||
		fail "the database of $1 has other names than the first build"
}

print_versions() {
	wordpress=$(wp core version)
	database=$(wp db query --skip-column-names "
		SELECT CONCAT(VERSION(), ', tables in ',
			GROUP_CONCAT(DISTINCT TABLE_COLLATION))
		FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()")
	echo "$1: WordPress $wordpress on $SITE_SERVER $database"
}

build_site() {
	echo "==> $1"
	use_build "$1"
	remove_containers
	start_containers
	install_wordpress
	fill_site
	record_site "$1"
	print_versions "$1"
}

# A second Ctrl-C does not stop this script, but it stops docker. So the
# removal gets a second try.
clean_up() {
	status=$?
	trap '' HUP INT TERM
	rm -rf "$new"
	remove_containers || remove_containers || {
		echo "build: cannot remove the containers of $project" >&2
		status=1
	}
	exit "$status"
}

CDPATH='' cd -- "$(dirname -- "$0")"

# All images first, so that a missing one stops the run at once. This
# starts no container.
use_build mysql
compose pull --policy missing --ignore-buildable

# The new files, with the names that they have in the folder of the site.
new=$(mktemp -d "${TMPDIR:-/tmp}/core-site.XXXXXX")

trap clean_up EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

for build in mysql mariadb latin1; do
	build_site "$build"
done
