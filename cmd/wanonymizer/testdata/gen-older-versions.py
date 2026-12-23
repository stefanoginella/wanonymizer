"""Writes the dumps of the older database versions (Q-012):
mysqldump-5.7.sql, mysqldump-8.0.sql, mariadb-dump-10.6.sql, and
mariadb-dump-10.11.sql.

Each dump is what the version's own dump tool writes, never written by
hand: for each version, the script starts a throwaway container of its
own on no published port, loads older-versions/seed.sql (synthetic data
only) into a database named wordpress with the image's client, dumps it
with the image's dump tool and its default options, and removes the
container. The one option that it adds is --skip-dump-date, so that a
rerun writes the same bytes. The first line of a dump names the CPU of
the image, so that line can differ on another machine: mysql:5.7 has an
x86_64 image only, and the committed dumps of the three others come from
aarch64.

A change to a dump is a change to the seed and a rerun. The images are
pinned by digest; a new pin is a new minor version of the server.

Needs Docker, and Python 3 with the standard library only. Run in this
folder: python3 -I gen-older-versions.py . [NAME...]
(NAME: a dump's name without .sql; every dump when none is given)
"""
import os
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
SEED = os.path.join(HERE, "older-versions", "seed.sql")
DATABASE = "wordpress"

# The name of each dump: its image, client, and dump tool.
VERSIONS = {
    # 5.7.44
    "mysqldump-5.7": (
        "mysql:5.7@sha256:4bc6bc963e6d8443453676cae56536f4b8156d78bae03c0145cbe47c2aad73bb",
        "mysql", "mysqldump"),
    # 8.0.46
    "mysqldump-8.0": (
        "mysql:8.0@sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b",
        "mysql", "mysqldump"),
    # 10.6.28
    "mariadb-dump-10.6": (
        "mariadb:10.6@sha256:75079c0fb96894284d00d035bc4bef94234814f6f6c28b79877bc69d3285d760",
        "mariadb", "mariadb-dump"),
    # 10.11.20
    "mariadb-dump-10.11": (
        "mariadb:10.11@sha256:c337adf7a93246ddfda55015e45c8c7a0c7cb04674e4fcde7f8c471dd4f1cf71",
        "mariadb", "mariadb-dump"),
}


def wait(container, client):
    """Waits until the server answers over TCP: the first start runs a
    temporary server without networking for the setup."""
    for _ in range(120):
        r = subprocess.run(["docker", "exec", container, client, "-uroot", "-h127.0.0.1", "-e", "SELECT 1"],
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=False)
        if r.returncode == 0:
            return
        time.sleep(1)
    raise SystemExit("%s: the server was not ready after 2 minutes" % container)


def dump(name):
    image, client, tool = VERSIONS[name]
    container = "wanonymizer-older-%s-%d" % (name, os.getpid())
    subprocess.run(["docker", "run", "--detach", "--name", container,
                    "--env", "MYSQL_ALLOW_EMPTY_PASSWORD=1", "--env", "MARIADB_ALLOW_EMPTY_ROOT_PASSWORD=1", image],
                   stdout=subprocess.DEVNULL, check=True)
    try:
        wait(container, client)
        subprocess.run(["docker", "exec", container, client, "-uroot", "-e",
                        "CREATE DATABASE %s DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_520_ci" % DATABASE],
                       check=True)
        with open(SEED, "rb") as f:
            subprocess.run(["docker", "exec", "-i", container, client, "-uroot", DATABASE], stdin=f, check=True)
        return subprocess.run(["docker", "exec", container, tool, "-uroot", "--skip-dump-date", DATABASE],
                              stdout=subprocess.PIPE, check=True).stdout
    finally:
        subprocess.run(["docker", "rm", "--force", "--volumes", container],
                       stdout=subprocess.DEVNULL, check=False)


if __name__ == "__main__":
    for n in sys.argv[2:] or VERSIONS:
        data = dump(n)
        with open(os.path.join(sys.argv[1], n + ".sql"), "wb") as out:
            out.write(data)
        print("%s.sql: %d bytes" % (n, len(data)))
