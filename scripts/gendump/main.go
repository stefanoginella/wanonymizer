// Command gendump writes a synthetic WordPress SQL dump of a chosen size
// and mix, so that the speed of wanonymizer is measured before and after
// a change on the same input (I-001 D-21, M-009). Run it as
//
//	go run ./scripts/gendump -size SIZE -mix MIX [-seed N] [-o FILE]
//
// SIZE is a byte count, or a whole number with the suffix KiB, MiB, or
// GiB (1GiB); the dump holds at most SIZE bytes and is close to it. MIX
// is phone-dense (a plugin table with a phone number in every row, dates
// in every post paragraph, post revisions that repeat their post) or
// phone-dense-no-plugin (the same without its plugin table). N is the
// seed of every drawn value (1 by default): one seed gives the same
// bytes. Every email is at mail.test, every phone number is a North
// American one in the 555 range, and every IP address is in a
// documentation range. It writes to FILE, or to stdout without -o, as it
// goes, in constant memory.
//
// It exits 0 on success, 1 when the output cannot be written, and 2 on
// a usage error, such as a SIZE below the smallest dump of MIX, which
// holds one row of each of its tables.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

const usage = `Usage: go run ./scripts/gendump -size SIZE -mix MIX [-seed N] [-o FILE]

Writes a synthetic WordPress SQL dump of at most SIZE bytes, close to it.

Flags:
  -size SIZE  the size: a byte count, or a whole number with KiB, MiB,
              or GiB (1GiB)
  -mix MIX    phone-dense, or phone-dense-no-plugin (the same without
              its plugin table)
  -seed N     the seed of every drawn value (1 by default)
  -o FILE     write to FILE instead of stdout
  -h          print this help
`

// mixTables are the tables of each mix, in the order of the dump.
var mixTables = map[string][]tableSpec{
	testutil.PhoneDenseMix: {formEntriesTable, commentsTable, postmetaTable, postsTable, usermetaTable, usersTable},
	testutil.NoPluginMix:   {commentsTable, postmetaTable, postsTable, usermetaTable, usersTable},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the generator with args and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gendump", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	sizeArg := fs.String("size", "", "")
	mix := fs.String("mix", "", "")
	seedArg := fs.String("seed", "1", "")
	out := fs.String("o", "", "")
	usageErr := func(format string, a ...any) int {
		_, _ = fmt.Fprintf(stderr, "gendump: "+format+"\n\n%s", append(a, usage)...)
		return exitUsage
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = io.WriteString(stdout, usage)
			return exitOK
		}
		return usageErr("%v", err)
	}
	if fs.NArg() > 0 {
		return usageErr("unexpected argument %q", fs.Arg(0))
	}
	size, err := parseSize(*sizeArg)
	if err != nil {
		return usageErr("-size %q: %v", *sizeArg, err)
	}
	specs, ok := mixTables[*mix]
	if !ok {
		return usageErr("-mix %q: want %s or %s", *mix, testutil.PhoneDenseMix, testutil.NoPluginMix)
	}
	seed, err := strconv.ParseUint(*seedArg, 10, 64)
	if err != nil {
		return usageErr("-seed %q: want a whole number from 0 to %d", *seedArg, uint64(1<<64-1))
	}

	d := newDump(specs, seed)
	if size < d.smallest {
		return usageErr("-size %d is below the smallest %s dump of seed %d, with one row of each table: %d bytes",
			size, *mix, seed, d.smallest)
	}

	name := "stdout"
	w := stdout
	var f *os.File
	if *out != "" {
		name = *out
		f, err = os.Create(*out)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "gendump: %v\n", err)
			return exitFail
		}
		w = f
	}
	err = d.write(w, size)
	if f != nil {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = os.Remove(*out)
		}
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gendump: %s: %v\n", name, err)
		return exitFail
	}
	return exitOK
}

var reSize = regexp.MustCompile(`^([0-9]+)(KiB|MiB|GiB)?$`)

// parseSize reads a SIZE: a byte count, or a whole number with KiB, MiB,
// or GiB.
func parseSize(s string) (int64, error) {
	m := reSize.FindStringSubmatch(s)
	if m == nil {
		return 0, errors.New("want a byte count, or a whole number with KiB, MiB, or GiB")
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return 0, errors.New("too large")
	}
	shift := map[string]uint{"": 0, "KiB": 10, "MiB": 20, "GiB": 30}[m[2]]
	if n > 1<<(62-shift) {
		return 0, errors.New("too large")
	}
	return n << shift, nil
}

// maxStatement is the most bytes of one INSERT statement: as mysqldump's
// extended inserts, a table's rows are split into statements of about
// 1 MB.
const maxStatement = 1 << 20

const preamble = `-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)
--
-- Host: localhost    Database: shop
-- ------------------------------------------------------
-- Server version	8.4.3
-- Synthetic data of scripts/gendump: no real person

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;
`

const footer = `/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-12-07 10:00:00
`

// dumpTable is one table of a dump: its spec, its rows, and its first
// row, drawn ahead to size the smallest dump.
type dumpTable struct {
	spec  tableSpec
	rows  rowSource
	first []byte
}

func (t *dumpTable) head() string {
	return "\n--\n-- Table structure for table `" + t.spec.name + "`\n--\n\n" +
		"DROP TABLE IF EXISTS `" + t.spec.name + "`;\n" +
		"CREATE TABLE `" + t.spec.name + "` (\n" + t.spec.columns + "\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;\n\n" +
		"--\n-- Dumping data for table `" + t.spec.name + "`\n--\n\n" +
		"LOCK TABLES `" + t.spec.name + "` WRITE;\n" +
		"/*!40000 ALTER TABLE `" + t.spec.name + "` DISABLE KEYS */;\n"
}

func (t *dumpTable) insert() string { return "INSERT INTO `" + t.spec.name + "` VALUES " }

func (t *dumpTable) end() string {
	return ";\n/*!40000 ALTER TABLE `" + t.spec.name + "` ENABLE KEYS */;\nUNLOCK TABLES;\n"
}

// sqlDump is a dump of a mix and seed, before it is written.
type sqlDump struct {
	tables   []*dumpTable
	smallest int64 // the bytes of the dump with one row of each table
}

// newDump sets up the tables of specs, each with its own random stream
// of seed, so that a table's rows do not depend on the tables before it
// or on the size.
func newDump(specs []tableSpec, seed uint64) *sqlDump {
	d := &sqlDump{smallest: int64(len(preamble) + len(footer))}
	for _, s := range specs {
		t := &dumpTable{spec: s, rows: s.source(newRand(seed, s.name), seed)}
		t.first = t.rows.next(nil)
		d.smallest += int64(len(t.head()) + len(t.insert()) + len(t.first) + len(t.end()))
		d.tables = append(d.tables, t)
	}
	return d
}

// write writes the dump to w in at most size bytes, size not below
// d.smallest. Each table has its first row, and a share of the bytes
// beyond the smallest dump by its weight, plus what the tables before it
// left; it ends before the first row that does not fit.
func (d *sqlDump) write(w io.Writer, size int64) error {
	bw := bufio.NewWriterSize(w, 1<<20)
	extra := size - d.smallest
	var weights int64
	for _, t := range d.tables {
		weights += int64(t.spec.weight)
	}
	var given, left int64
	var buf []byte
	_, _ = bw.WriteString(preamble)
	for i, t := range d.tables {
		share := extra * int64(t.spec.weight) / weights
		if i == len(d.tables)-1 {
			share = extra - given
		}
		given += share
		budget := share + left
		_, _ = bw.WriteString(t.head())
		insert := t.insert()
		_, _ = bw.WriteString(insert)
		_, _ = bw.Write(t.first)
		stmt := len(insert) + len(t.first)
		var used int64
		for {
			buf = t.rows.next(buf[:0])
			sep := ","
			split := stmt+len(sep)+len(buf) > maxStatement
			if split {
				sep = ";\n" + insert
			}
			cost := int64(len(sep) + len(buf))
			if used+cost > budget {
				break
			}
			_, _ = bw.WriteString(sep)
			if _, err := bw.Write(buf); err != nil {
				return err
			}
			used += cost
			if split {
				stmt = len(insert) + len(buf)
			} else {
				stmt += len(sep) + len(buf)
			}
		}
		left = budget - used
		if _, err := bw.WriteString(t.end()); err != nil {
			return err
		}
	}
	_, _ = bw.WriteString(footer)
	return bw.Flush()
}
