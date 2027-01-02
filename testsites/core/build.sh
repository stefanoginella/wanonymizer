#!/bin/sh
# Builds the core test site from nothing, three times: on MySQL, on
# MariaDB, and on MariaDB with latin1 tables. When all three are complete,
# it replaces these files of its folder: the exports, the media files, the
# secrets of each build, and the names. It needs Docker, and the network
# only when an image is not on this computer yet. At the end, also after an
# error, it removes its containers, networks, volumes, and temporary files.
# Usage: make sites-build
set -eu
export LC_ALL=C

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
	compose up --detach --wait "$SITE_SERVER" wp-cli phpmyadmin adminer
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

# media.php makes the images and the sound file, so they are the same in
# each build.
save_media() {
	mkdir -p "$work/media/$1/2026"
	compose cp wp-cli:/var/www/html/wp-content/uploads/2026/11 \
		"$work/media/$1/2026"
	diff -r "$work/media/mysql" "$work/media/$1" >&2 ||
		fail "the media files of $1 are not those of the first build"
}

# server_dump <program> [option]... runs a program of the database server.
server_dump() {
	compose exec -T "$SITE_SERVER" sh -c '
		export MYSQL_PWD="$MYSQL_PASSWORD"
		exec "$@" --user="$MYSQL_USER" "$MYSQL_DATABASE"' sh "$@"
}

web_dump() {
	compose exec -T wp-cli php /site/web-export.php "$1"
}

# check_export <file> stops the build when the export is not complete. A
# tool can end without an error code and write the error into the export.
check_export() {
	# The tools write no line break of the data as it is. So each line starts
	# as a comment or as a part of a statement. phpMyAdmin writes an error of
	# the database as a comment.
	errors=$(awk '/^-- Error/ ||
		!/^($|--|\/\*|[ ()]|(SET|START|LOCK|UNLOCK|DROP|CREATE|ALTER|INSERT) |COMMIT;)/' "$1")
	[ -z "$errors" ] || fail "${1##*/} holds an error:
$(printf '%s\n' "$errors" | head -n 3 | cut -c 1-200)"

	case $1 in
	*-phpmyadmin.sql) last='/\*!40101 SET COLLATION_CONNECTION=.* \*/;' ;;
	*-adminer.sql) last='-- [0-9-]* [0-9:]* UTC' ;;
	*) last='-- Dump completed on .*' ;;
	esac
	tail -n 1 "$1" | grep -qx -e "$last" || fail "${1##*/} has no end"

	tables=$(sed -n 's/^CREATE TABLE .wp_\(.*\). ($/table: \1/p' "$1" | sort)
	[ "$tables" = "$(grep '^table: ' "$new/names.txt")" ] ||
		fail "${1##*/} has not the tables of the site"
}

# save_export <build>-<tool> <command>... The packed file has no date, so
# it is the same when the export is the same.
save_export() {
	file=$new/exports/$1.sql
	shift
	"$@" >"$file"
	check_export "$file"
	gzip -9 -n "$file"
}

# Each tool runs with its default options, and with those that it needs to
# work here: a user without more rights cannot read the tablespaces.
make_exports() {
	case $1 in
	mysql)
		save_export mysql-mysqldump server_dump mysqldump --no-tablespaces
		save_export mysql-adminer web_dump adminer
		;;
	mariadb)
		save_export mariadb-mariadb-dump server_dump mariadb-dump
		save_export mariadb-wp-cli wp db export -
		save_export mariadb-adminer web_dump adminer
		;;
	esac
	save_export "$1-phpmyadmin" web_dump phpmyadmin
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
	save_media "$1"
	make_exports "$1"
	print_versions "$1"
}

# Puts the new files in the place of the old ones. All of them are on the
# same disk, so this only gives them other names. Ctrl-C has to wait.
replace_files() {
	trap '' HUP INT TERM
	mv "$work/media/mysql" "$new/uploads"
	replaced=$(ls "$new")
	for file in $replaced; do
		[ ! -e "$file" ] || mv "$file" "$old"
		mv "$new/$file" .
	done
	replaced=
}

# After an error in replace_files, no new file stays beside an old one.
put_back_old_files() {
	for file in $replaced; do
		[ -e "$new/$file" ] || rm -rf "$file" || return
		[ ! -e "$old/$file" ] || mv "$old/$file" . || return
	done
}

# A second Ctrl-C does not stop this script, but it stops docker. So the
# removal gets a second try.
clean_up() {
	status=$?
	trap '' HUP INT TERM
	if put_back_old_files; then
		rm -rf "$work"
	else
		echo "build: the old files are in $PWD/$old, put them back" >&2
		status=1
	fi
	remove_containers || remove_containers || {
		echo "build: cannot remove the containers of $project" >&2
		status=1
	}
	exit "$status"
}

CDPATH='' cd -- "$(dirname -- "$0")"

# All images first, so that a missing one stops the run at once. This
# starts no container. When the image that ours is made from is here too,
# the builds do not ask Docker Hub for it again.
use_build mysql
compose pull --policy missing --ignore-buildable
base=$(sed -n 's/^FROM //p' Dockerfile)
docker image inspect "$base" >/dev/null 2>&1 || docker pull --quiet "$base" >/dev/null

# The new files have the names that they get in the folder of the site.
work=$(mktemp -d .build.XXXXXX)
new=$work/new
old=$work/old
replaced=
mkdir -p "$new/exports" "$old"

trap clean_up EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

for build in mysql mariadb latin1; do
	build_site "$build"
done
replace_files
