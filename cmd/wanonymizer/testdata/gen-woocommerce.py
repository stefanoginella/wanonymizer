"""Writes woocommerce-11.3.sql, the synthetic WooCommerce 11.3.1 shop of
the M-005 golden tests (R-008, R-009), and its template
woocommerce-11.3.want.sql (the placeholders of internal/testutil).

Each cell is built once with its input and its template, so the two
files never drift apart; a change to the fixture is a change here.
With SIM_FILE, it also writes an output that meets the template, with a
value of the right form for each placeholder: a check that the template
can be met (match it with testutil.MatchGoldenInput). A rerun writes the
same bytes.

Run in this folder: python3 -I gen-woocommerce.py . [SIM_FILE]
"""
import hashlib
import os
import sys

ESC = {"\0": "\\0", "\n": "\\n", "\r": "\\r", "\\": "\\\\", "'": "\\'", '"': '\\"', "\x1a": "\\Z"}


def esc(s):
    return "".join(ESC.get(c, c) for c in s)


def blen(s):
    return len(s.encode("utf-8"))


class Part:
    """A piece of a string value: its input text, and its template, which
    is literal output text (out) or a span placeholder (ph) whose output
    byte length is outlen (None when unknown)."""

    def __init__(self, inp, out=None, ph=None, outlen=None, sim=None):
        self.inp, self.out, self.ph = inp, out, ph
        self.outlen = blen(out) if out is not None else outlen
        if sim is not None:
            self.sim = sim
        elif out is not None:
            self.sim = out
        else:
            self.sim = SIM(ph)


def L(s):
    return [Part(s, out=s)]


def P(inp, ph, outlen=None):
    return [Part(inp, ph=ph, outlen=outlen)]


def F(inp, out):
    return [Part(inp, out=out)]


def Z(inp):
    """A part that the run empties."""
    return F(inp, "")


def cat(*ps):
    out = []
    for p in ps:
        out.extend(p)
    return out


def inp_of(parts):
    return "".join(p.inp for p in parts)


def outlen(parts):
    n = 0
    for p in parts:
        if p.outlen is None:
            return None
        n += p.outlen
    return n


def s_(parts):
    """A PHP serialized string s:N:"...";"""
    if isinstance(parts, str):
        parts = L(parts)
    n_in, n_out = blen(inp_of(parts)), outlen(parts)
    n_sim = str(blen("".join(p.sim for p in parts)))
    if n_out is None:
        lenpart = [Part(str(n_in), ph="{{~n}}", sim=n_sim)]
    else:
        lenpart = [Part(str(n_in), out=str(n_out))]
    return cat(L("s:"), lenpart, L(':"'), parts, L('";'))


def i_(n):
    return L("i:%d;" % n)


def b_(v):
    return L("b:%d;" % (1 if v else 0))


def a_(pairs):
    """A PHP array from (key, value) pairs; a str key is a string key."""
    out = L("a:%d:{" % len(pairs))
    for k, v in pairs:
        out += i_(k) if isinstance(k, int) else s_(k)
        out += v
    return out + L("}")


class Cell:
    def __init__(self, inp, tmpl, sim=None):
        self.inp, self.tmpl = inp, tmpl
        self.sim = tmpl if sim is None else sim


def K(s):
    """A kept string."""
    return Cell("'" + esc(s) + "'", "'" + esc(s) + "'")


def N(x):
    return Cell(str(x), str(x))


NULL = Cell("NULL", "NULL")


def R(s, ph):
    """A string replaced as a whole: the template is a whole placeholder."""
    return Cell("'" + esc(s) + "'", ph, "'" + esc(SIM(ph)) + "'")


def E(s):
    """An emptied string."""
    return Cell("'" + esc(s) + "'", "''")


def X(s, out):
    """A string replaced by a fixed value."""
    return Cell("'" + esc(s) + "'", "'" + esc(out) + "'")


def C(parts):
    """A string built of parts."""
    t = "".join(esc(p.out) if p.ph is None else p.ph for p in parts)
    return Cell("'" + esc(inp_of(parts)) + "'", "'" + t + "'", "'" + esc("".join(p.sim for p in parts)) + "'")



# --- a simulated ideal output, to check that the template can be met -----
import re as _re
_GIVEN = ["Aaron", "Abby", "Abel", "Abigail", "Adam", "Adrian", "Alan", "Albert", "Alice", "Amy", "Anna", "Arthur",
          "Audrey", "Austin", "Barbara", "Barry", "Ben", "Amber", "Andrea", "Angela"]
_SUR = ["Abbott", "Acevedo", "Acosta", "Adams", "Adkins", "Aguilar", "Aguirre", "Allen", "Alvarez", "Anderson",
        "Andrews", "Archer", "Arnold", "Atkins", "Avila", "Bailey", "Baker", "Baldwin", "Ball", "Banks"]
_USERS = {"admin": 0, "ada": 1, "bob": 2}
_MEMO = {}
_PC = {"cb12ab": "CB1 7XQ", "cb12ablc": "cb1 9zz", "store": "CB5 4PL", "k1a": "K1A 0C2", "nyc": "10457",
       "la": "90045-1288", "ber": "10178", "h91": "H91 F3N4", "gh": "KX-402-1937", "ams": "1012 KX"}


def _n(key):
    if key not in _MEMO:
        _MEMO[key] = len(_MEMO)
    return _MEMO[key]


def _tag(i):
    a = "abcdefghijklmnopqrstuvwxyz234567"
    return "t" + a[i % 32] + a[(i // 32) % 32] + "q"


def _user(g):
    i = _USERS[g]
    gv, sv = _GIVEN[i], _SUR[i]
    return gv, sv, (gv.lower() + "." + sv.lower() + "." + _tag(i))


def SIM(ph):
    if ph is None:
        return None
    f = ph.strip("{}").split()
    k = f[0].lstrip("~")
    if k == "login":
        return _user(f[1])[2]
    if k == "slug":
        return _user(f[1])[2].replace(".", "-")
    if k == "name":
        g, s_, _ = _user(f[1])
        return g + " " + s_
    if k == "nick":
        return _user(f[1])[2]
    if k == "pass":
        return "wanonymizer-pass"
    if k == "url":
        return "https://example.com/u"
    if k == "any":
        return "x"
    if k == "email":
        i = 3 + _n(("email", f[1]))
        return "%s.%s.%s@example.com" % (_GIVEN[i % 20].lower(), _SUR[i % 20].lower(), _tag(i))
    if k in ("first", "last", "author"):
        span = ph.startswith("{{~")
        user, grp = (f[1], f[2]) if not span else ((f[1], f[2]) if len(f) == 3 else ("-", f[1]))
        if user != "-":
            g, s_, _ = _user(user)
            return g if k == "first" else s_
        i = 5 + _n(("own", grp))
        if k == "first":
            return _GIVEN[i % 20]
        if k == "last":
            return _SUR[i % 20]
        return _GIVEN[i % 20] + " " + _SUR[i % 20]
    if k == "ip4":
        return "240.0.0.%d" % (1 + _n(("ip4", f[1])))
    if k == "ip6":
        return "2001:db8::%d" % (1 + _n(("ip6", f[1])))
    if k == "filler":
        return "x" * int(f[1])
    if k == "phone":
        orig = ph.strip("{}").split(None, 3 if not ph.startswith("{{~") else 2)[-1]
        out, lead = [], True
        for i, c in enumerate(orig):
            if c.isdigit() and not (orig.startswith("+1") and i == 1):
                out.append(str((int(c) + 3) % 10))
            else:
                out.append(c)
        return "".join(out)
    if k == "postcode":
        return _PC[f[1]]
    if k == "n":
        return None
    raise SystemExit("no sim for " + ph)


STREET, COMPANY, CITY = "1 Example Street", "Example Company", "Example City"

# The cities that a tax rate names: kept (D-11).
RATE_CITIES = {"Los Angeles", "Amsterdam"}

# Redrawn postcodes, (country, original) -> group; the kept ones, which a
# rule names exactly or leaves no free character of (D-12), are not here.
PC_GROUP = {
    ("GB", "CB1 2AB"): "cb12ab",
    ("GB", "cb1 2ab"): "cb12ablc",
    ("GB", "CB2 1TN"): "store",
    ("CA", "K1A 0B1"): "k1a",
    ("US", "10001"): "nyc",
    ("US", "90012-3456"): "la",
    ("DE", "10117"): "ber",
    ("IE", "H91 E2K3"): "h91",
    ("GH", "GA-183-8164"): "gh",
    ("NL", "1012 AB"): "ams",
}
KEPT_PC = {("GB", "SW1A 1AA"), ("IE", "D02 X285"), ("DE", "80331")}


def street(s):
    return X(s, STREET) if s else K("")


def company(s):
    return X(s, COMPANY) if s else K("")


def city(s):
    if s in RATE_CITIES or s == "":
        return K(s)
    return X(s, CITY)


def postcode(cc, s, mx):
    if s == "" or (cc, s) in KEPT_PC:
        return K(s)
    return R(s, "{{postcode %s %d %s %s}}" % (PC_GROUP[(cc, s)], mx, cc, s))


def street_span(s):
    return F(s, STREET) if s else L("")


def company_span(s):
    return F(s, COMPANY) if s else L("")


def city_span(s):
    if s in RATE_CITIES or s == "":
        return L(s)
    return F(s, CITY)


def postcode_span(cc, s):
    if s == "" or (cc, s) in KEPT_PC:
        return L(s)
    return P(s, "{{~postcode %s %s %s}}" % (PC_GROUP[(cc, s)], cc, s), blen(s))


# Email groups, original -> group. The scnry ones sit in kept and swept
# text, where the sweep replaces them (M-004); the sweep keeps addresses at
# reserved domains such as mail.test, so ruled fields hold those.
EMAILS = {
    "rcnry.admin@mail.test": "admin",
    "rcnry.ada@mail.test": "ada",
    "rcnry.bob@mail.test": "bob",
    "rcnry.augusta@mail.test": "augusta",
    "rcnry.guest@mail.test": "guest",
    "rcnry.ny@mail.test": "ny",
    "rcnry.visitor@mail.test": "visitor",
    "rcnry.shop@mail.test": "shop",
    "rcnry.reply@mail.test": "reply",
    "rcnry.stock@mail.test": "stock",
    "rcnry.orders@mail.test": "orders",
    "rcnry.cc@mail.test": "cc",
    "rcnry.bcc@mail.test": "bcc",
    "rcnry.vip@mail.test": "vip",
    "rcnry.helper@mail.test": "helper",
    "rcnry.paypal@mail.test": "paypal",
    "rcnry.receiver@mail.test": "receiver",
    "rcnry.stocksub@mail.test": "stocksub",
    "rcnry.reviewer@mail.test": "reviewer",
    "woocommerce@scnry-shop.it": "wcnote",
    "scnry.payer@scnry-mail.it": "payer",
    "scnry.invoice@scnry-mail.it": "invoice",
    "scnry.gift@scnry-mail.it": "giftmsg",
    "scnry.fail@scnry-mail.it": "fail",
    "scnry.log@scnry-mail.it": "log",
}


def email(s, mx):
    if s == "":
        return K("")
    return R(s, "{{email %s %d}}" % (EMAILS[s], mx))


def email_span(s):
    if s == "":
        return L("")
    return P(s, "{{~email %s}}" % EMAILS[s])


PHONES = {
    "+1 201-555-0142": "p1",
    "(310) 555-0164": "p2",
    "+1 613-555-0133": "p3",
    "+1 202-555-0110": "p4",
    "+1 312-555-0190": "p5",
    "(212) 555-0187": "p6",
    "+1 416-555-0175": "p7",
}


def phone(s, mx):
    if s == "":
        return K("")
    return R(s, "{{phone %s %d %s}}" % (PHONES[s], mx, s))


def phone_span(s):
    if s == "":
        return L("")
    return P(s, "{{~phone %s %s}}" % (PHONES[s], s), blen(s))


def filler(s, mx):
    if s == "":
        return K("")
    return R(s, "{{filler %d %d}}" % (blen(s), mx))


def filler_span(s):
    if s == "":
        return L("")
    return P(s, "{{~filler %d}}" % blen(s), blen(s))


IPS = {
    "192.0.2.10": ("ip4", "a"),
    "192.0.2.20": ("ip4", "b"),
    "198.51.100.7": ("ip4", "c"),
    "2001:db8:cafe::17": ("ip6", "d"),
    "198.51.100.99": ("ip4", "e"),
    "203.0.113.5": ("ip4", "f"),
}


def ip(s, mx):
    kind, g = IPS[s]
    return R(s, "{{%s %s %d}}" % (kind, g, mx))


class Name:
    """A person's names: user is the login group of an account whose
    original names they are (D-05), or "-"; fo and lo are the groups of
    the originals."""

    def __init__(self, first, last, user, fo, lo):
        self.first, self.last, self.user, self.fo, self.lo = first, last, user, fo, lo

    def first_cell(self, mx):
        if not self.first:
            return K("")
        return R(self.first, "{{first %s %s %d}}" % (self.user, self.fo, mx))

    def last_cell(self, mx):
        if not self.last:
            return K("")
        return R(self.last, "{{last %s %s %d}}" % (self.user, self.lo, mx))

    def first_span(self):
        if not self.first:
            return L("")
        if self.user == "-":
            return P(self.first, "{{~first %s}}" % self.fo)
        return P(self.first, "{{~first %s %s}}" % (self.user, self.fo))

    def last_span(self):
        if not self.last:
            return L("")
        if self.user == "-":
            return P(self.last, "{{~last %s}}" % self.lo)
        return P(self.last, "{{~last %s %s}}" % (self.user, self.lo))


ADA = Name("Rcnry-Ada", "Rcnry-Lovelace", "ada", "adafirst", "adalast")
BOB = Name("Rcnry-Bob", "Rcnry-Builder", "bob", "bobfirst", "boblast")
ADMIN = Name("Rcnry-Admin", "Rcnry-Boss", "admin", "adminfirst", "adminlast")
GIFT = Name("Rcnry-Giftfirst", "Rcnry-Giftlast", "-", "giftfirst", "giftlast")
AUGUSTA = Name("Rcnry-Augusta", "Rcnry-King", "-", "augusta", "king")
GUEST = Name("Rcnry-Guestfirst", "Rcnry-Guestlast", "-", "guestfirst", "guestlast")
NYC = Name("Rcnry-Nyfirst", "Rcnry-Nylast", "-", "nyfirst", "nylast")
VISITOR = Name("Rcnry-Visitor", "Rcnry-Walker", "-", "visitorfirst", "visitorlast")
NOBODY = Name("", "", "-", "", "")


class Addr:
    def __init__(self, name, company, a1, a2, city, state, postcode, country, email, phone):
        self.name, self.company, self.a1, self.a2 = name, company, a1, a2
        self.city, self.state, self.postcode, self.country = city, state, postcode, country
        self.email, self.phone = email, phone


EMPTY = Addr(NOBODY, "", "", "", "", "", "", "", "", "")
ADA_BILL = Addr(ADA, "Rcnry Analytics Ltd", "12 Rcnry Road", "Flat Rcnry 3", "Rcnry-Cambridge", "", "CB1 2AB", "GB",
                "rcnry.ada@mail.test", "+1 201-555-0142")
ADA_SHIP = Addr(ADA, "", "7 Rcnry Gracht", "", "Amsterdam", "", "1012 AB", "NL", "", "+1 416-555-0175")
ADA_BILL_LC = Addr(ADA, "", "12 Rcnry Road", "", "Rcnry-Cambridge", "", "cb1 2ab", "GB", "rcnry.ada@mail.test",
                   "+1 201-555-0142")
GIFT_SHIP = Addr(GIFT, "Rcnry Gifts Inc", "500 Rcnry Boulevard", "Suite Rcnry 9", "Los Angeles", "CA", "90012-3456",
                 "US", "", "(310) 555-0164")
AUGUSTA_BILL = Addr(AUGUSTA, "", "24 Rcnry Street", "", "Rcnry-Ottawa", "ON", "K1A 0B1", "CA",
                    "rcnry.augusta@mail.test", "+1 613-555-0133")
GUEST_BILL = Addr(GUEST, "Rcnry Guest Co", "3 Rcnry Quay", "", "Rcnry-Dublin", "D", "D02 X285", "IE",
                  "rcnry.guest@mail.test", "+1 202-555-0110")
GUEST_SHIP = Addr(GUEST, "", "9 Rcnry Strasse", "", "Rcnry-Berlin", "", "10117", "DE", "", "")
BOB_BILL = Addr(BOB, "", "1 Rcnry Platz", "", "Rcnry-Munich", "", "80331", "DE", "rcnry.bob@mail.test",
                "+1 312-555-0190")
BOB_SHIP = Addr(BOB, "", "4 Rcnry Ring Road", "", "Rcnry-Accra", "", "GA-183-8164", "GH", "", "")
NYC_BILL = Addr(NYC, "", "350 Rcnry Avenue", "", "Rcnry-New York", "NY", "10001", "US", "rcnry.ny@mail.test",
                "(212) 555-0187")
NYC_SHIP = Addr(NYC, "", "2 Rcnry Lane", "", "Rcnry-Galway", "G", "H91 E2K3", "IE", "", "")
VISITOR_BILL = Addr(VISITOR, "", "5 Rcnry Mews", "", "Rcnry-London", "", "SW1A 1AA", "GB", "rcnry.visitor@mail.test", "")
VISITOR_SHIP = Addr(NOBODY, "", "", "", "", "", "", "GB", "", "")


class Order:
    def __init__(self, oid, customer, status, bill, ship, note, ip_, total, tax, txn, date, method):
        self.id, self.customer, self.status, self.bill, self.ship = oid, customer, status, bill, ship
        self.note, self.ip, self.total, self.tax, self.txn = note, ip_, total, tax, txn
        self.date, self.method = date, method
        self.key = "wc_order_kcnry%dkey" % oid
        self.ua = "Mozilla/5.0 rcnry-ua-%d" % oid


ORDERS = [
    Order(101, 23, "wc-processing", ADA_BILL, ADA_SHIP, "Rcnry: leave the parcel at the back door", "192.0.2.10",
          "29.00", "5.00", "kcnry-txn-101", "2026-11-01 09:00:00", "bacs"),
    Order(102, 23, "wc-completed", ADA_BILL_LC, GIFT_SHIP, "Rcnry: it is a gift, no invoice in the box", "192.0.2.10",
          "45.00", "3.26", "kcnry-txn-102", "2026-11-02 10:00:00", "bacs"),
    Order(103, 23, "wc-on-hold", AUGUSTA_BILL, EMPTY, "", "192.0.2.10", "11.30", "1.30", "", "2026-11-03 11:00:00",
          "cheque"),
    Order(104, 0, "wc-processing", GUEST_BILL, GUEST_SHIP, "Rcnry: call before delivery", "192.0.2.20", "24.60",
          "4.60", "kcnry-txn-104", "2026-11-04 12:00:00", "bacs"),
    Order(106, 24, "wc-completed", BOB_BILL, BOB_SHIP, "", "198.51.100.7", "23.80", "3.80", "kcnry-txn-106",
          "2026-11-06 14:00:00", "paypal"),
    Order(107, 0, "wc-pending", NYC_BILL, NYC_SHIP, "", "2001:db8:cafe::17", "20.00", "0.00", "",
          "2026-11-07 15:00:00", "cod"),
]
REFUND_ID, REFUND_PARENT, REFUND_REASON = 105, 101, "Rcnry broke the handle, refund half"
REFUND_KEY, REFUND_DATE = "wc_order_kcnry105key", "2026-11-05 13:00:00"

TEXT, LONG = 65535, 4294967295


def index_text(a):
    return " ".join(x for x in [a.name.first, a.name.last, a.company, a.a1, a.a2, a.city, a.state, a.postcode,
                                a.country, a.email, a.phone] if x)


# --- the dump ---------------------------------------------------------------

HEADER = """-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)
--
-- Host: localhost    Database: shop
-- ------------------------------------------------------
-- Server version	8.4.3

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
"""

FOOTER = """
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-12-01 10:00:00
"""

TABLES = {}


def table(name, cols, keys, rows):
    for r in rows:
        if len(r) != len(cols):
            raise SystemExit("%s: a row of %d cells for %d columns" % (name, len(r), len(cols)))
    TABLES[name] = (cols, keys, rows)


def section(name, which):
    cols, keys, rows = TABLES[name]
    lines = ["  " + c for c in cols] + ["  " + k for k in keys]
    out = "\n--\n-- Table structure for table `%s`\n--\n\nDROP TABLE IF EXISTS `%s`;\n" % (name, name)
    out += "/*!40101 SET @saved_cs_client     = @@character_set_client */;\n"
    out += "/*!50503 SET character_set_client = utf8mb4 */;\n"
    out += "CREATE TABLE `%s` (\n" % name + ",\n".join(lines) + \
        "\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;\n"
    out += "/*!40101 SET character_set_client = @saved_cs_client */;\n"
    out += "\n--\n-- Dumping data for table `%s`\n--\n\nLOCK TABLES `%s` WRITE;\n" % (name, name)
    out += "/*!40000 ALTER TABLE `%s` DISABLE KEYS */;\n" % name
    if rows:
        vals = ["(" + ",".join(getattr(c, which) for c in r) + ")" for r in rows]
        out += "INSERT INTO `%s` VALUES %s;\n" % (name, ",".join(vals))
    out += "/*!40000 ALTER TABLE `%s` ENABLE KEYS */;\nUNLOCK TABLES;\n" % name
    return out


def c(n, t):
    return "`%s` %s" % (n, t)


def pk(*cols):
    return "PRIMARY KEY (" + ",".join("`%s`" % x for x in cols) + ")"


DT0 = "datetime NOT NULL DEFAULT '0000-00-00 00:00:00'"

# --- Action Scheduler 4.1.0 -------------------------------------------------

NOTE_ARGS_NOTE = "Rcnry: please ring the bell twice"
note_args = cat(L('["woocommerce_new_customer_note",[{"order_id":101,"customer_note":"'),
                filler_span(NOTE_ARGS_NOTE), L('"}],"en_US"]'))
created = cat(L('["woocommerce_created_customer",[23,{"first_name":"'), P("Rcnry-Ada", "{{~first asfirst}}"),
              L('","last_name":"'), P("Rcnry-Lovelace", "{{~last aslast}}"),
              L('","source":"caf\\u00e9-checkout-block","user_login":"'), P("rcnry_ada", "{{~login ada}}"),
              L('","user_email":"'), email_span("rcnry.ada@mail.test"),
              L('","role":"customer"},true],"en_US"]'))
assert blen(inp_of(created)) > 191, blen(inp_of(created))
assert blen(inp_of(note_args)) <= 191
CREATED_MD5 = hashlib.md5(inp_of(created).encode()).hexdigest()
NULL_SCHEDULE = 'O:28:"ActionScheduler_NullSchedule":0:{}'
NODATE = "0000-00-00 00:00:00"

table("wp_actionscheduler_actions", [
    c("action_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("hook", "varchar(191) NOT NULL"),
    c("status", "varchar(20) NOT NULL"), c("scheduled_date_gmt", "datetime DEFAULT '0000-00-00 00:00:00'"),
    c("scheduled_date_local", "datetime DEFAULT '0000-00-00 00:00:00'"), c("priority", "tinyint unsigned NOT NULL DEFAULT '10'"),
    c("args", "varchar(191) DEFAULT NULL"), c("schedule", "longtext"), c("group_id", "bigint unsigned NOT NULL DEFAULT '0'"),
    c("attempts", "int NOT NULL DEFAULT '0'"), c("last_attempt_gmt", "datetime DEFAULT '0000-00-00 00:00:00'"),
    c("last_attempt_local", "datetime DEFAULT '0000-00-00 00:00:00'"), c("claim_id", "bigint unsigned NOT NULL DEFAULT '0'"),
    c("extended_args", "varchar(8000) DEFAULT NULL"),
], [pk("action_id"), "KEY `hook_status_scheduled_date_gmt` (`hook`(163),`status`,`scheduled_date_gmt`)"], [
    [N(1), K("woocommerce_send_queued_transactional_email"), K("pending"), K("2026-11-01 09:05:00"),
     K("2026-11-01 09:05:00"), N(10), C(note_args), K(NULL_SCHEDULE), N(1), N(0), K(NODATE), K(NODATE), N(0), NULL],
    [N(2), K("woocommerce_send_queued_transactional_email"), K("pending"), K("2026-11-01 09:05:00"),
     K("2026-11-01 09:05:00"), N(10), R(CREATED_MD5, "{{any 191}}"), K(NULL_SCHEDULE), N(1), N(0), K(NODATE),
     K(NODATE), N(0), C(created)],
    [N(3), K("woocommerce_deliver_webhook_async"), K("complete"), K("2026-11-01 09:01:00"), K("2026-11-01 09:01:00"),
     N(10), K('{"webhook_id":1,"arg":101}'), K(NULL_SCHEDULE), N(1), N(1), K("2026-11-01 09:01:05"),
     K("2026-11-01 09:01:05"), N(0), NULL],
])
table("wp_actionscheduler_claims", [c("claim_id", "bigint unsigned NOT NULL AUTO_INCREMENT"),
                                    c("date_created_gmt", "datetime DEFAULT '0000-00-00 00:00:00'")],
      [pk("claim_id")], [[N(1), K("2026-11-01 09:01:00")]])
table("wp_actionscheduler_groups", [c("group_id", "bigint unsigned NOT NULL AUTO_INCREMENT"),
                                    c("slug", "varchar(255) NOT NULL")],
      [pk("group_id")], [[N(1), K("woocommerce-emails")]])
table("wp_actionscheduler_logs", [
    c("log_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("action_id", "bigint unsigned NOT NULL"),
    c("message", "text NOT NULL"), c("log_date_gmt", "datetime DEFAULT '0000-00-00 00:00:00'"),
    c("log_date_local", "datetime DEFAULT '0000-00-00 00:00:00'"),
], [pk("log_id")], [
    [N(1), N(1), K("action created"), K("2026-11-01 09:00:00"), K("2026-11-01 09:00:00")],
    [N(2), N(3), C(cat(L("action failed via WP Cron: delivery to "), email_span("scnry.fail@scnry-mail.it"),
                       L(" refused"))), K("2026-11-01 09:01:05"), K("2026-11-01 09:01:05")],
])

# --- wp_commentmeta and wp_comments: order notes (D-03), a review (D-16) ----

table("wp_commentmeta", [c("meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT"),
                         c("comment_id", "bigint unsigned NOT NULL DEFAULT '0'"),
                         c("meta_key", "varchar(255) DEFAULT NULL"), c("meta_value", "longtext")],
      [pk("meta_id")], [
    [N(1), N(3), K("is_customer_note"), K("1")],
    [N(2), N(5), K("rating"), K("5")],
    [N(3), N(5), K("verified"), K("1")],
])
SYS_NOTE = ("Payment received from ", "scnry.payer@scnry-mail.it",
            " (Transaction ID kcnry-txn-101). Order status changed from Pending payment to Processing.")
COMMENT_COLS = [
    c("comment_ID", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("comment_post_ID", "bigint unsigned NOT NULL DEFAULT '0'"),
    c("comment_author", "tinytext NOT NULL"), c("comment_author_email", "varchar(100) NOT NULL DEFAULT ''"),
    c("comment_author_url", "varchar(200) NOT NULL DEFAULT ''"), c("comment_author_IP", "varchar(100) NOT NULL DEFAULT ''"),
    c("comment_date", DT0), c("comment_date_gmt", DT0), c("comment_content", "text NOT NULL"),
    c("comment_karma", "int NOT NULL DEFAULT '0'"), c("comment_approved", "varchar(20) NOT NULL DEFAULT '1'"),
    c("comment_agent", "varchar(255) NOT NULL DEFAULT ''"), c("comment_type", "varchar(20) NOT NULL DEFAULT 'comment'"),
    c("comment_parent", "bigint unsigned NOT NULL DEFAULT '0'"), c("user_id", "bigint unsigned NOT NULL DEFAULT '0'"),
]
table("wp_comments", COMMENT_COLS, [pk("comment_ID")], [
    # 1: WooCommerce's own note, with an email in its body (swept).
    [N(1), N(101), K("WooCommerce"), email("woocommerce@scnry-shop.it", 100), K(""), K(""), K("2026-11-01 09:00:05"),
     K("2026-11-01 09:00:05"), C(cat(L(SYS_NOTE[0]), email_span(SYS_NOTE[1]), L(SYS_NOTE[2]))), N(0), K("1"),
     K("WooCommerce"), K("order_note"), N(0), N(0)],
    # 2: WooCommerce's own note, with nothing to sweep.
    [N(2), N(102), K("WooCommerce"), email("woocommerce@scnry-shop.it", 100), K(""), K(""), K("2026-11-02 10:00:05"),
     K("2026-11-02 10:00:05"), K("Order status changed from Processing to Completed."), N(0), K("1"),
     K("WooCommerce"), K("order_note"), N(0), N(0)],
    # 3: a note to the customer that staff wrote in wp-admin.
    [N(3), N(101), R("Rcnry Admin Display", "{{author - staffnote 255}}"), email("rcnry.admin@mail.test", 100), K(""),
     K(""), K("2026-11-01 11:00:00"), K("2026-11-01 11:00:00"), filler("Rcnry: your parcel left the depot", TEXT),
     N(0), K("1"), E("WooCommerce"), K("order_note"), N(0), N(0)],
    # 4: a private staff note.
    [N(4), N(102), R("Rcnry Admin Display", "{{author - staffnote 255}}"), email("rcnry.admin@mail.test", 100), K(""),
     K(""), K("2026-11-02 11:00:00"), K("2026-11-02 11:00:00"),
     filler("Rcnry called: deliver to 12 Rcnry Road after six", TEXT), N(0), K("1"), E("WooCommerce"),
     K("order_note"), N(0), N(0)],
    # 5: a product review.
    [N(5), N(200), R("Rcnry Reviewer", "{{author - reviewer 255}}"), email("rcnry.reviewer@mail.test", 100), K(""),
     ip("198.51.100.99", 100), K("2026-11-08 09:00:00"), K("2026-11-08 09:00:00"),
     filler("Rcnry loves this mug, bought two", TEXT), N(0), K("1"), E("Mozilla/5.0 rcnry-review-ua"), K("review"),
     N(0), N(0)],
])

# --- wp_options: the store address (D-14), emails, and secrets -------------

new_order = a_([
    ("enabled", s_("yes")),
    ("recipient", s_(email_span("rcnry.orders@mail.test"))),
    ("cc", s_(email_span("rcnry.cc@mail.test"))),
    ("bcc", s_(email_span("rcnry.bcc@mail.test"))),
    ("subject", s_("")),
    ("email_type", s_("html")),
])
bacs = a_([(0, a_([
    ("account_name", s_(Z("Rcnry Analytics Ltd"))),
    ("account_number", s_(Z("rcnry-12345678"))),
    ("sort_code", s_(Z("rcnry-12-34-56"))),
    ("bank_name", s_("Kcnry Bank")),
    ("iban", s_(Z("GB33RCNRY0000012345678"))),
    ("bic", s_(Z("RCNRYGB2L"))),
]))])
paypal = a_([
    ("enabled", s_("yes")),
    ("email", s_(email_span("rcnry.paypal@mail.test"))),
    ("receiver_email", s_(email_span("rcnry.receiver@mail.test"))),
    ("identity_token", s_(Z("rcnry-identity-token"))),
    ("api_username", s_(Z("rcnry-api-user"))),
    ("api_password", s_(Z("rcnry-api-password"))),
    ("api_signature", s_(Z("rcnry-api-signature"))),
    ("sandbox_api_username", s_(Z("rcnry-sandbox-user"))),
    ("sandbox_api_password", s_(Z("rcnry-sandbox-password"))),
    ("sandbox_api_signature", s_(Z("rcnry-sandbox-signature"))),
    ("image_url", s_("https://kcnry-shop.test/logo.png")),
])
helper = a_([
    ("auth", a_([
        ("access_token", s_(Z("rcnry-helper-access"))),
        ("access_token_secret", s_(Z("rcnry-helper-secret"))),
        ("site_id", i_(4242)),
        ("user_id", i_(1)),
        ("updated", i_(1700000000)),
    ])),
    ("auth_user_data", a_([("email", s_(email_span("rcnry.helper@mail.test")))])),
])
maxmind = a_([("license_key", s_(Z("rcnry-maxmind-license"))),
              ("database_path", s_("/var/kcnry/GeoLite2-Country.mmdb"))])

table("wp_options", [c("option_id", "bigint unsigned NOT NULL AUTO_INCREMENT"),
                     c("option_name", "varchar(191) NOT NULL DEFAULT ''"),
                     c("option_value", "longtext NOT NULL"), c("autoload", "varchar(20) NOT NULL DEFAULT 'yes'")],
      [pk("option_id"), "UNIQUE KEY `option_name` (`option_name`)"], [
    [N(1), K("siteurl"), K("https://kcnry-shop.test"), K("on")],
    [N(2), K("woocommerce_store_address"), street("12 Rcnry Shop Lane"), K("on")],
    [N(3), K("woocommerce_store_address_2"), street("Rcnry Unit 4"), K("on")],
    [N(4), K("woocommerce_store_city"), city("Rcnry-Shopton"), K("on")],
    [N(5), K("woocommerce_default_country"), K("GB"), K("on")],
    [N(6), K("woocommerce_store_postcode"), postcode("GB", "CB2 1TN", LONG), K("on")],
    [N(7), K("woocommerce_tax_based_on"), K("base"), K("on")],
    [N(8), K("woocommerce_currency"), K("GBP"), K("on")],
    [N(9), K("woocommerce_email_from_address"), email("rcnry.shop@mail.test", LONG), K("on")],
    [N(10), K("woocommerce_email_reply_to_address"), email("rcnry.reply@mail.test", LONG), K("on")],
    [N(11), K("woocommerce_stock_email_recipient"), email("rcnry.stock@mail.test", LONG), K("on")],
    [N(12), K("woocommerce_new_order_settings"), C(new_order), K("on")],
    [N(13), K("woocommerce_bacs_accounts"), C(bacs), K("on")],
    [N(14), K("woocommerce_paypal_settings"), C(paypal), K("on")],
    [N(15), K("woocommerce_share_key"), E("rcnry-share-key-0001"), K("on")],
    [N(16), K("woocommerce_helper_data"), C(helper), K("off")],
    [N(17), K("woocommerce_maxmind_geolocation_settings"), C(maxmind), K("on")],
    [N(18), K("woocommerce_calc_taxes"), K("yes"), K("on")],
])

# --- wp_postmeta: the legacy copy of every order (data sync on) -------------

PM = []


def meta(post, key, cell):
    PM.append([N(1000 + len(PM) + 1), N(post), K(key), cell])


def legacy_addr(oid, kind, a):
    p = "_" + kind + "_"
    meta(oid, p + "first_name", a.name.first_cell(LONG))
    meta(oid, p + "last_name", a.name.last_cell(LONG))
    meta(oid, p + "company", company(a.company))
    meta(oid, p + "address_1", street(a.a1))
    meta(oid, p + "address_2", street(a.a2))
    meta(oid, p + "city", city(a.city))
    meta(oid, p + "state", K(a.state))
    meta(oid, p + "postcode", postcode(a.country, a.postcode, LONG))
    meta(oid, p + "country", K(a.country))
    if kind == "billing":
        meta(oid, p + "email", email(a.email, LONG))
    meta(oid, p + "phone", phone(a.phone, LONG))


def index_cell(a):
    t = index_text(a)
    return E(t) if t else K("")


for o in ORDERS:
    meta(o.id, "_order_key", K(o.key))
    meta(o.id, "_customer_user", K(str(o.customer)))
    meta(o.id, "_payment_method", K(o.method))
    meta(o.id, "_order_currency", K("GBP"))
    meta(o.id, "_order_total", K(o.total))
    meta(o.id, "_order_tax", K(o.tax))
    meta(o.id, "_transaction_id", K(o.txn))
    meta(o.id, "_date_paid", K("1762000000"))
    meta(o.id, "_cart_hash", K("kcnry0cart0hash0%d" % o.id))
    meta(o.id, "_customer_ip_address", ip(o.ip, LONG))
    meta(o.id, "_customer_user_agent", E(o.ua))
    legacy_addr(o.id, "billing", o.bill)
    legacy_addr(o.id, "shipping", o.ship)
    meta(o.id, "_billing_address_index", index_cell(o.bill))
    meta(o.id, "_shipping_address_index", index_cell(o.ship))
    meta(o.id, "_wc_order_attribution_source_type", K("organic"))
    meta(o.id, "_wc_order_attribution_referrer", K("https://kcnry-search.test/"))
    meta(o.id, "_wc_order_attribution_user_agent", E("Mozilla/5.0 rcnry-attribution-%d" % o.id))
    if o.id == 101:
        # An extra checkout field and a block checkout field: kept and swept.
        meta(o.id, "_billing_invoice_email", email("scnry.invoice@scnry-mail.it", LONG))
        meta(o.id, "_wc_other/kcnry-gifts/gift-message",
             C(cat(L("Please wrap it, thanks to "), email_span("scnry.gift@scnry-mail.it"))))
    if o.id == 106:
        # The legacy PayPal Standard keys.
        meta(o.id, "Payer first name", BOB.first_cell(LONG))
        meta(o.id, "Payer last name", BOB.last_cell(LONG))
        meta(o.id, "Payer PayPal address", email("rcnry.bob@mail.test", LONG))
        meta(o.id, "Transaction ID", K("kcnry-txn-106"))
        meta(o.id, "Payment type", K("instant"))
        meta(o.id, "_paypal_capture_id", K("kcnry-capture-106"))
        meta(o.id, "_paypal_order_id", K("kcnry-paypal-order-106"))
# The refund of order 101.
meta(REFUND_ID, "_order_key", K(REFUND_KEY))
meta(REFUND_ID, "_order_currency", K("GBP"))
meta(REFUND_ID, "_order_total", K("-10.00"))
meta(REFUND_ID, "_refund_amount", K("10.00"))
meta(REFUND_ID, "_refund_reason", filler(REFUND_REASON, LONG))
meta(REFUND_ID, "_refunded_by", K("1"))
meta(REFUND_ID, "_refunded_payment", K(""))
# The coupon: its customer emails (D-...) and who used it.
meta(300, "discount_type", K("percent"))
meta(300, "coupon_amount", K("10"))
meta(300, "customer_email", C(a_([(0, s_(email_span("rcnry.vip@mail.test")))])))
meta(300, "usage_count", K("2"))
meta(300, "_used_by", K("23"))
meta(300, "_used_by", email("rcnry.guest@mail.test", LONG))
meta(300, "_used_by_email", C(cat(L("23:"), email_span("rcnry.ada@mail.test"))))
# The product.
meta(200, "_price", K("10.00"))
meta(200, "_sku", K("KCNRY-MUG"))
meta(200, "_downloadable", K("yes"))
table("wp_postmeta", [c("meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT"),
                      c("post_id", "bigint unsigned NOT NULL DEFAULT '0'"),
                      c("meta_key", "varchar(255) DEFAULT NULL"), c("meta_value", "longtext")],
      [pk("meta_id"), "KEY `post_id` (`post_id`)", "KEY `meta_key` (`meta_key`(191))"], PM)

# --- wp_posts ---------------------------------------------------------------

POST_COLS = [
    c("ID", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("post_author", "bigint unsigned NOT NULL DEFAULT '0'"),
    c("post_date", DT0), c("post_date_gmt", DT0), c("post_content", "longtext NOT NULL"), c("post_title", "text NOT NULL"),
    c("post_excerpt", "text NOT NULL"), c("post_status", "varchar(20) NOT NULL DEFAULT 'publish'"),
    c("comment_status", "varchar(20) NOT NULL DEFAULT 'open'"), c("ping_status", "varchar(20) NOT NULL DEFAULT 'open'"),
    c("post_password", "varchar(255) NOT NULL DEFAULT ''"), c("post_name", "varchar(200) NOT NULL DEFAULT ''"),
    c("to_ping", "text NOT NULL"), c("pinged", "text NOT NULL"), c("post_modified", DT0), c("post_modified_gmt", DT0),
    c("post_content_filtered", "longtext NOT NULL"), c("post_parent", "bigint unsigned NOT NULL DEFAULT '0'"),
    c("guid", "varchar(255) NOT NULL DEFAULT ''"), c("menu_order", "int NOT NULL DEFAULT '0'"),
    c("post_type", "varchar(20) NOT NULL DEFAULT 'post'"), c("post_mime_type", "varchar(100) NOT NULL DEFAULT ''"),
    c("comment_count", "bigint NOT NULL DEFAULT '0'"),
]


def post(pid, author, date, content, title, excerpt, status, password, name, parent, ptype, comments=0):
    return [N(pid), N(author), K(date), K(date), K(content), K(title), excerpt, K(status), K("closed"), K("closed"),
            password, K(name), K(""), K(""), K(date), K(date), K(""), N(parent),
            K("https://kcnry-shop.test/?post_type=%s&p=%d" % (ptype, pid)), N(0), K(ptype), K(""), N(comments)]


POSTS = [
    post(200, 1, "2026-10-01 09:00:00", "A mug for kcnry tea.", "Kcnry Mug", K(""), "publish", K(""), "kcnry-mug", 0,
         "product", 1),
    post(300, 1, "2026-10-02 09:00:00", "", "kcnry10", K("Ten percent off"), "publish", K(""), "kcnry10", 0,
         "shop_coupon"),
]
for o in ORDERS:
    POSTS.append(post(o.id, 1, o.date, "", "Order &ndash; %s" % o.date[:10], filler(o.note, TEXT), o.status,
                      K(o.key), "order-%s" % o.date[:10], 0, "shop_order", 2 if o.id in (101, 102) else 0))
POSTS.append(post(REFUND_ID, 1, REFUND_DATE, "", "Refund &ndash; %s" % REFUND_DATE[:10], K(""), "wc-completed",
                  K(REFUND_KEY), "refund-%s" % REFUND_DATE[:10], REFUND_PARENT, "shop_order_refund"))
POSTS.sort(key=lambda r: int(r[0].inp))
table("wp_posts", POST_COLS, [pk("ID"), "KEY `type_status_date` (`post_type`,`post_status`,`post_date`,`ID`)"], POSTS)

# --- wp_usermeta and wp_users ----------------------------------------------

UM = []


def umeta(user, key, cell):
    UM.append([N(3000 + len(UM) + 1), N(user), K(key), cell])


def user_addr(user, kind, a):
    p = kind + "_"
    umeta(user, p + "first_name", a.name.first_cell(LONG))
    umeta(user, p + "last_name", a.name.last_cell(LONG))
    umeta(user, p + "company", company(a.company))
    umeta(user, p + "address_1", street(a.a1))
    umeta(user, p + "address_2", street(a.a2))
    umeta(user, p + "city", city(a.city))
    umeta(user, p + "postcode", postcode(a.country, a.postcode, LONG))
    umeta(user, p + "country", K(a.country))
    umeta(user, p + "state", K(a.state))
    if kind == "billing":
        umeta(user, p + "email", email(a.email, LONG))
    umeta(user, p + "phone", phone(a.phone, LONG))


CART_KEY = "c4ca4238a0b923820dcc509a6f75849b"
CART_ITEM = a_([
    ("key", s_(CART_KEY)),
    ("product_id", i_(200)),
    ("variation_id", i_(0)),
    ("variation", a_([("attribute_fit", s_("Men's \"slim\" fit \\ tall"))])),
    ("quantity", i_(2)),
    ("data_hash", s_("b5c1d5ca8bae6d4896cf1807cdf763f0")),
    ("line_tax_data", a_([("subtotal", a_([(1, s_("4"))])), ("total", a_([(1, s_("4"))]))])),
    ("line_subtotal", s_("20")),
    ("line_subtotal_tax", s_("4")),
    ("line_total", s_("20")),
    ("line_tax", s_("4")),
])
PERSISTENT_CART = a_([("cart", a_([(CART_KEY, CART_ITEM)]))])

for user, name in ((1, ADMIN), (23, ADA), (24, BOB)):
    login = {1: "admin", 23: "ada", 24: "bob"}[user]
    umeta(user, "nickname", R("rcnry_" + login, "{{nick %s nick%s 4294967295}}" % (login, login)))
    umeta(user, "first_name", name.first_cell(LONG))
    umeta(user, "last_name", name.last_cell(LONG))
    umeta(user, "wp_capabilities", K('a:1:{s:%d:"%s";b:1;}' % ((13, "administrator") if user == 1 else (8, "customer"))))
    if user == 1:
        continue
    umeta(user, "_wc_email_verified_wp", email("rcnry.%s@mail.test" % login, LONG))
    umeta(user, "_wc_email_verification_key_wp", E("1700000000:$wp$rcnry-verify-%s" % login))
    umeta(user, "wc_last_active", K("1764460800"))
    umeta(user, "paying_customer", K("1"))
    umeta(user, "last_update", K("1764460800"))
if True:
    user_addr(23, "billing", ADA_BILL)
    user_addr(23, "shipping", ADA_SHIP)
    umeta(23, "_woocommerce_persistent_cart_1", C(PERSISTENT_CART))
    user_addr(24, "billing", BOB_BILL)
    user_addr(24, "shipping", BOB_SHIP)
UM.sort(key=lambda r: (int(r[1].inp), int(r[0].inp)))
table("wp_usermeta", [c("umeta_id", "bigint unsigned NOT NULL AUTO_INCREMENT"),
                      c("user_id", "bigint unsigned NOT NULL DEFAULT '0'"),
                      c("meta_key", "varchar(255) DEFAULT NULL"), c("meta_value", "longtext")],
      [pk("umeta_id"), "KEY `user_id` (`user_id`)"], UM)

table("wp_users", [
    c("ID", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("user_login", "varchar(60) NOT NULL DEFAULT ''"),
    c("user_pass", "varchar(255) NOT NULL DEFAULT ''"), c("user_nicename", "varchar(50) NOT NULL DEFAULT ''"),
    c("user_email", "varchar(100) NOT NULL DEFAULT ''"), c("user_url", "varchar(100) NOT NULL DEFAULT ''"),
    c("user_registered", DT0), c("user_activation_key", "varchar(255) NOT NULL DEFAULT ''"),
    c("user_status", "int NOT NULL DEFAULT '0'"), c("display_name", "varchar(250) NOT NULL DEFAULT ''"),
], [pk("ID")], [
    [N(1), R("rcnry_admin", "{{login admin 60}}"), R("$P$Brcnry-admin.pass", "{{pass 255}}"),
     R("rcnry-admin", "{{slug admin 50}}"), email("rcnry.admin@mail.test", 100),
     R("https://rcnry-admin.test", "{{url 100}}"), K("2020-01-02 03:04:05"), K(""), N(0),
     R("Rcnry Admin Display", "{{name admin 250}}")],
    [N(23), R("rcnry_ada", "{{login ada 60}}"), R("$P$Brcnry-ada.pass", "{{pass 255}}"),
     R("rcnry-ada", "{{slug ada 50}}"), email("rcnry.ada@mail.test", 100), K(""), K("2026-10-15 08:00:00"),
     E("1700000023:$P$Brcnry.key"), N(0), R("Rcnry Ada Display", "{{name ada 250}}")],
    [N(24), R("rcnry_bob", "{{login bob 60}}"), R("$P$Brcnry-bob.pass", "{{pass 255}}"),
     R("rcnry-bob", "{{slug bob 50}}"), email("rcnry.bob@mail.test", 100), K(""), K("2026-10-16 08:00:00"), K(""), N(0),
     R("Rcnry Bob Display", "{{name bob 250}}")],
])

# --- WooCommerce admin and analytics tables (kept) --------------------------

table("wp_wc_admin_note_actions", [
    c("action_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("note_id", "bigint unsigned NOT NULL"),
    c("name", "varchar(255) NOT NULL"), c("label", "varchar(255) NOT NULL"), c("query", "longtext NOT NULL"),
    c("status", "varchar(255) NOT NULL"), c("actioned_text", "varchar(255) NOT NULL"),
    c("nonce_action", "varchar(255) NULL DEFAULT NULL"), c("nonce_name", "varchar(255) NULL DEFAULT NULL"),
], [pk("action_id"), "KEY `note_id` (`note_id`)"], [
    [N(1), N(1), K("learn-more"), K("Learn more"), K("https://kcnry-docs.test/"), K("actioned"), K(""), NULL, NULL],
])
table("wp_wc_admin_notes", [
    c("note_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("name", "varchar(255) NOT NULL"),
    c("type", "varchar(20) NOT NULL"), c("locale", "varchar(20) NOT NULL"), c("title", "longtext NOT NULL"),
    c("content", "longtext NOT NULL"), c("content_data", "longtext NULL"), c("status", "varchar(200) NOT NULL"),
    c("source", "varchar(200) NOT NULL"), c("date_created", DT0), c("date_reminder", "datetime NULL DEFAULT NULL"),
    c("is_snoozable", "tinyint(1) DEFAULT 0 NOT NULL"), c("layout", "varchar(20) DEFAULT '' NOT NULL"),
    c("image", "varchar(200) NULL DEFAULT NULL"), c("is_deleted", "tinyint(1) DEFAULT 0 NOT NULL"),
    c("is_read", "tinyint(1) DEFAULT 0 NOT NULL"), c("icon", "varchar(200) NOT NULL default 'info'"),
], [pk("note_id")], [
    [N(1), K("wc-admin-kcnry-welcome"), K("info"), K("en_US"), K("Kcnry welcome"), K("Welcome to the kcnry shop."),
     K("{}"), K("unactioned"), K("woocommerce-admin"), K("2026-10-01 09:00:00"), NULL, N(0), K("plain"), NULL, N(0),
     N(0), K("info")],
])
table("wp_wc_category_lookup", [c("category_tree_id", "bigint unsigned NOT NULL"), c("category_id", "bigint unsigned NOT NULL")],
      [pk("category_tree_id", "category_id")], [[N(15), N(15)]])

# The customer lookup: one row per registered customer and guest email.
LOOKUP_COLS = [
    c("customer_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("user_id", "bigint unsigned DEFAULT NULL"),
    c("username", "varchar(60) DEFAULT '' NOT NULL"), c("first_name", "varchar(255) NOT NULL"),
    c("last_name", "varchar(255) NOT NULL"), c("email", "varchar(100) NULL default NULL"),
    c("date_last_active", "timestamp NULL default null"), c("date_registered", "timestamp NULL default null"),
    c("country", "char(2) DEFAULT '' NOT NULL"), c("postcode", "varchar(20) DEFAULT '' NOT NULL"),
    c("city", "varchar(100) DEFAULT '' NOT NULL"), c("state", "varchar(100) DEFAULT '' NOT NULL"),
    c("billing_phone", "varchar(100) DEFAULT '' NOT NULL"), c("shipping_phone", "varchar(100) DEFAULT '' NOT NULL"),
]


def lookup(cid, user, login, a, ship_phone, registered):
    return [N(cid), N(user) if user else NULL,
            R("rcnry_" + login, "{{login %s 60}}" % login) if login else K(""),
            a.name.first_cell(255), a.name.last_cell(255), email(a.email, 100), K("2026-11-30 00:00:00"),
            K(registered) if registered else NULL, K(a.country), postcode(a.country, a.postcode, 20), city(a.city),
            K(a.state), phone(a.phone, 100), phone(ship_phone, 100)]


table("wp_wc_customer_lookup", LOOKUP_COLS,
      [pk("customer_id"), "UNIQUE KEY `user_id` (`user_id`)", "KEY `email` (`email`)"], [
    lookup(1, 23, "ada", ADA_BILL, "+1 416-555-0175", "2026-10-15 08:00:00"),
    lookup(2, 24, "bob", BOB_BILL, "", "2026-10-16 08:00:00"),
    lookup(3, 0, "", GUEST_BILL, "", ""),
    lookup(4, 0, "", NYC_BILL, "", ""),
])
table("wp_wc_download_log", [
    c("download_log_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("timestamp", "datetime NOT NULL"),
    c("permission_id", "bigint unsigned NOT NULL"), c("user_id", "bigint unsigned NULL"),
    c("user_ip_address", "varchar(100) NULL DEFAULT ''"),
], [pk("download_log_id"), "KEY `permission_id` (`permission_id`)", "KEY `timestamp` (`timestamp`)"], [
    [N(1), K("2026-11-01 12:00:00"), N(1), N(23), ip("192.0.2.10", 100)],
    [N(2), K("2026-11-04 13:00:00"), N(2), NULL, ip("203.0.113.5", 100)],
])

# --- HPOS ------------------------------------------------------------------

ADDR_COLS = [
    c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("order_id", "bigint unsigned NOT NULL"),
    c("address_type", "varchar(20) NULL"), c("first_name", "text NULL"), c("last_name", "text NULL"),
    c("company", "text NULL"), c("address_1", "text NULL"), c("address_2", "text NULL"), c("city", "text NULL"),
    c("state", "text NULL"), c("postcode", "text NULL"), c("country", "text NULL"), c("email", "varchar(320) NULL"),
    c("phone", "varchar(100) NULL"),
]
ADDRS = []
for o in ORDERS:
    for kind, a in (("billing", o.bill), ("shipping", o.ship)):
        ADDRS.append([N(len(ADDRS) + 1), N(o.id), K(kind), a.name.first_cell(TEXT), a.name.last_cell(TEXT),
                      company(a.company), street(a.a1), street(a.a2), city(a.city), K(a.state),
                      postcode(a.country, a.postcode, TEXT), K(a.country),
                      email(a.email, 320) if kind == "billing" else NULL, phone(a.phone, 100)])
table("wp_wc_order_addresses", ADDR_COLS,
      [pk("id"), "UNIQUE KEY `address_type_order_id` (`address_type`,`order_id`)", "KEY `email` (`email`(191))"], ADDRS)
table("wp_wc_order_coupon_lookup", [
    c("order_id", "bigint unsigned NOT NULL"), c("coupon_id", "bigint NOT NULL"), c("date_created", DT0),
    c("discount_amount", "double DEFAULT 0 NOT NULL"),
], [pk("order_id", "coupon_id")], [[N(102), N(300), K("2026-11-02 10:00:00"), N(5)]])
OP_COLS = [
    c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("order_id", "bigint unsigned NULL"),
    c("created_via", "varchar(100) NULL"), c("woocommerce_version", "varchar(20) NULL"),
    c("prices_include_tax", "tinyint(1) NULL"), c("coupon_usages_are_counted", "tinyint(1) NULL"),
    c("download_permission_granted", "tinyint(1) NULL"), c("cart_hash", "varchar(100) NULL"),
    c("new_order_email_sent", "tinyint(1) NULL"), c("order_key", "varchar(100) NULL"),
    c("order_stock_reduced", "tinyint(1) NULL"), c("date_paid_gmt", "datetime NULL"),
    c("date_completed_gmt", "datetime NULL"), c("shipping_tax_amount", "decimal(26,8) NULL"),
    c("shipping_total_amount", "decimal(26,8) NULL"), c("discount_tax_amount", "decimal(26,8) NULL"),
    c("discount_total_amount", "decimal(26,8) NULL"), c("recorded_sales", "tinyint(1) NULL"),
]
OPS = []
for o in ORDERS:
    OPS.append([N(len(OPS) + 1), N(o.id), K("checkout"), K("11.3.1"), N(0), N(1), N(1), K("kcnry0cart0hash0%d" % o.id),
                N(1), K(o.key), N(1), K(o.date), NULL, N("1.00000000"), N("5.00000000"), N("0.00000000"),
                N("0.00000000"), N(1)])
OPS.append([N(len(OPS) + 1), N(REFUND_ID), K(""), K("11.3.1"), N(0), N(0), N(0), K(""), N(0), K(REFUND_KEY), N(0),
            NULL, NULL, N("0.00000000"), N("0.00000000"), N("0.00000000"), N("0.00000000"), N(0)])
table("wp_wc_order_operational_data", OP_COLS, [pk("id"), "UNIQUE KEY `order_id` (`order_id`)",
                                                 "KEY `order_key` (`order_key`)"], OPS)
table("wp_wc_order_product_lookup", [
    c("order_item_id", "bigint unsigned NOT NULL"), c("order_id", "bigint unsigned NOT NULL"),
    c("product_id", "bigint unsigned NOT NULL"), c("variation_id", "bigint unsigned NOT NULL"),
    c("customer_id", "bigint unsigned NULL"), c("date_created", DT0), c("product_qty", "int NOT NULL"),
    c("product_net_revenue", "double DEFAULT 0 NOT NULL"), c("product_gross_revenue", "double DEFAULT 0 NOT NULL"),
    c("coupon_amount", "double DEFAULT 0 NOT NULL"), c("tax_amount", "double DEFAULT 0 NOT NULL"),
    c("shipping_amount", "double DEFAULT 0 NOT NULL"), c("shipping_tax_amount", "double DEFAULT 0 NOT NULL"),
], [pk("order_item_id")], [
    [N(1), N(101), N(200), N(0), N(1), K("2026-11-01 09:00:00"), N(2), N(20), N(29), N(0), N(4), N(5), N(1)],
])
table("wp_wc_order_stats", [
    c("order_id", "bigint unsigned NOT NULL"), c("parent_id", "bigint unsigned DEFAULT 0 NOT NULL"),
    c("date_created", DT0), c("date_created_gmt", DT0), c("date_paid", "datetime DEFAULT '0000-00-00 00:00:00'"),
    c("date_completed", "datetime DEFAULT '0000-00-00 00:00:00'"), c("num_items_sold", "int DEFAULT 0 NOT NULL"),
    c("total_sales", "double DEFAULT 0 NOT NULL"), c("tax_total", "double DEFAULT 0 NOT NULL"),
    c("shipping_total", "double DEFAULT 0 NOT NULL"), c("net_total", "double DEFAULT 0 NOT NULL"),
    c("returning_customer", "tinyint(1) DEFAULT NULL"), c("status", "varchar(200) NOT NULL"),
    c("customer_id", "bigint unsigned NOT NULL"), c("payment_method", "varchar(100) DEFAULT NULL"),
    c("fulfillment_status", "varchar(50) DEFAULT NULL"),
], [pk("order_id"), "KEY `date_created` (`date_created`)", "KEY `customer_id` (`customer_id`)"],
    [[N(o.id), N(0), K(o.date), K(o.date), K(o.date), NULL, N(2), N(o.total), N(o.tax), N(5), N(20), N(0),
      K(o.status), N({23: 1, 24: 2, 0: 3}[o.customer]), K(o.method), NULL] for o in ORDERS] +
    [[N(REFUND_ID), N(REFUND_PARENT), K(REFUND_DATE), K(REFUND_DATE), NULL, NULL, N(0), N("-10"), N(0), N(0), N("-10"),
      N(0), K("wc-completed"), N(1), K("bacs"), NULL]])
table("wp_wc_order_tax_lookup", [
    c("order_id", "bigint unsigned NOT NULL"), c("tax_rate_id", "bigint unsigned NOT NULL"), c("date_created", DT0),
    c("shipping_tax", "double DEFAULT 0 NOT NULL"), c("order_tax", "double DEFAULT 0 NOT NULL"),
    c("total_tax", "double DEFAULT 0 NOT NULL"),
], [pk("order_id", "tax_rate_id")], [[N(101), N(1), K("2026-11-01 09:00:00"), N(1), N(4), N(5)]])

ORDER_COLS = [
    c("id", "bigint unsigned NOT NULL"), c("status", "varchar(20) NULL"), c("currency", "varchar(10) NULL"),
    c("type", "varchar(20) NULL"), c("tax_amount", "decimal(26,8) NULL"), c("total_amount", "decimal(26,8) NULL"),
    c("customer_id", "bigint unsigned NULL"), c("billing_email", "varchar(320) NULL"),
    c("date_created_gmt", "datetime NULL"), c("date_updated_gmt", "datetime NULL"),
    c("parent_order_id", "bigint unsigned NULL"), c("payment_method", "varchar(100) NULL"),
    c("payment_method_title", "text NULL"), c("transaction_id", "varchar(100) NULL"),
    c("ip_address", "varchar(100) NULL"), c("user_agent", "text NULL"), c("customer_note", "text NULL"),
]
WC_ORDERS = [[N(o.id), K(o.status), K("GBP"), K("shop_order"), N(o.tax + "000000"), N(o.total + "000000"),
              N(o.customer), email(o.bill.email, 320), K(o.date), K(o.date), N(0), K(o.method),
              K({"bacs": "Direct bank transfer", "cheque": "Check payments", "paypal": "PayPal",
                 "cod": "Cash on delivery"}[o.method]), K(o.txn), ip(o.ip, 100), E(o.ua), filler(o.note, TEXT)]
             for o in ORDERS]
WC_ORDERS.append([N(REFUND_ID), K("wc-completed"), K("GBP"), K("shop_order_refund"), N("0.00000000"),
                  N("-10.00000000"), N(0), NULL, K(REFUND_DATE), K(REFUND_DATE), N(REFUND_PARENT), NULL, NULL, NULL,
                  NULL, NULL, NULL])
WC_ORDERS.sort(key=lambda r: int(r[0].inp))
table("wp_wc_orders", ORDER_COLS, [pk("id"), "KEY `status` (`status`)", "KEY `customer_id_billing_email` (`customer_id`,`billing_email`(171))"], WC_ORDERS)

OM = []


def ometa(oid, key, cell):
    OM.append([N(len(OM) + 1), N(oid), K(key), cell])


for o in ORDERS:
    ometa(o.id, "_billing_address_index", index_cell(o.bill))
    ometa(o.id, "_shipping_address_index", index_cell(o.ship))
    ometa(o.id, "_wc_order_attribution_source_type", K("organic"))
    ometa(o.id, "_wc_order_attribution_referrer", K("https://kcnry-search.test/"))
    ometa(o.id, "_wc_order_attribution_user_agent", E("Mozilla/5.0 rcnry-attribution-%d" % o.id))
    if o.id == 101:
        ometa(o.id, "_billing_invoice_email", email("scnry.invoice@scnry-mail.it", TEXT))
        ometa(o.id, "_wc_other/kcnry-gifts/gift-message",
              C(cat(L("Please wrap it, thanks to "), email_span("scnry.gift@scnry-mail.it"))))
    if o.id == 106:
        ometa(o.id, "Payer first name", BOB.first_cell(TEXT))
        ometa(o.id, "Payer last name", BOB.last_cell(TEXT))
        ometa(o.id, "Payer PayPal address", email("rcnry.bob@mail.test", TEXT))
        ometa(o.id, "Transaction ID", K("kcnry-txn-106"))
        ometa(o.id, "Payment type", K("instant"))
        ometa(o.id, "_paypal_capture_id", K("kcnry-capture-106"))
        ometa(o.id, "_paypal_order_id", K("kcnry-paypal-order-106"))
ometa(REFUND_ID, "_refund_amount", K("10.00"))
ometa(REFUND_ID, "_refund_reason", filler(REFUND_REASON, TEXT))
ometa(REFUND_ID, "_refunded_by", K("1"))
table("wp_wc_orders_meta", [c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("order_id", "bigint unsigned NULL"),
                            c("meta_key", "varchar(255)"), c("meta_value", "text NULL")],
      [pk("id"), "KEY `meta_key_value` (`meta_key`(100),`meta_value`(82))", "KEY `order_id_meta_key_meta_value` (`order_id`,`meta_key`(100),`meta_value`(82))"], OM)

table("wp_wc_product_attributes_lookup", [
    c("product_id", "bigint NOT NULL"), c("product_or_parent_id", "bigint NOT NULL"), c("taxonomy", "varchar(32) NOT NULL"),
    c("term_id", "bigint NOT NULL"), c("is_variation_attribute", "tinyint(1) NOT NULL"), c("in_stock", "tinyint(1) NOT NULL"),
], [pk("product_or_parent_id", "term_id", "product_id", "taxonomy")], [[N(200), N(200), K("pa_fit"), N(16), N(0), N(1)]])
table("wp_wc_product_download_directories", [
    c("url_id", "bigint unsigned NOT NULL auto_increment"), c("url", "varchar(256) NOT NULL"),
    c("enabled", "tinyint(1) NOT NULL DEFAULT 0"),
], [pk("url_id"), "KEY `url` (`url`(191))"], [[N(1), K("https://kcnry-shop.test/wp-content/uploads/woocommerce_uploads/"), N(1)]])
table("wp_wc_product_meta_lookup", [
    c("product_id", "bigint NOT NULL"), c("sku", "varchar(100) NULL default ''"),
    c("global_unique_id", "varchar(100) NULL default ''"), c("virtual", "tinyint(1) NULL default 0"),
    c("downloadable", "tinyint(1) NULL default 0"), c("min_price", "decimal(19,4) NULL default NULL"),
    c("max_price", "decimal(19,4) NULL default NULL"), c("onsale", "tinyint(1) NULL default 0"),
    c("stock_quantity", "double NULL default NULL"), c("stock_status", "varchar(100) NULL default 'instock'"),
    c("rating_count", "bigint NULL default 0"), c("average_rating", "decimal(3,2) NULL default 0.00"),
    c("total_sales", "bigint NULL default 0"), c("tax_status", "varchar(100) NULL default 'taxable'"),
    c("tax_class", "varchar(100) NULL default ''"),
], [pk("product_id")], [[N(200), K("KCNRY-MUG"), K(""), N(0), N(1), N("10.0000"), N("10.0000"), N(0), NULL,
                         K("instock"), N(1), N("5.00"), N(4), K("taxable"), K("")]])

RATE_HASHES = {
    "store_api_request_" + hashlib.md5(b"192.0.2.10").hexdigest(): True,
    "stock_notifications_signup_ip_" + hashlib.sha256(b"192.0.2.20").hexdigest(): True,
    "stock_notifications_signup_email_" + hashlib.sha256(b"rcnry.stocksub@mail.test").hexdigest(): True,
    "store_api_request_23": False,
    "add_payment_method_23": False,
}
table("wp_wc_rate_limits", [
    c("rate_limit_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("rate_limit_key", "varchar(200) NOT NULL"),
    c("rate_limit_expiry", "bigint unsigned NOT NULL"), c("rate_limit_remaining", "smallint NOT NULL DEFAULT '0'"),
], [pk("rate_limit_id"), "UNIQUE KEY `rate_limit_key` (`rate_limit_key`(191))"],
    [[N(i + 1), R(k, "{{any 200}}") if hashed else K(k), N(1764460800), N(25)]
     for i, (k, hashed) in enumerate(RATE_HASHES.items())])
table("wp_wc_reserved_stock", [
    c("order_id", "bigint NOT NULL"), c("product_id", "bigint NOT NULL"), c("stock_quantity", "double NOT NULL DEFAULT 0"),
    c("timestamp", DT0), c("expires", DT0),
], [pk("order_id", "product_id")], [[N(107), N(200), N(2), K("2026-11-07 15:00:00"), K("2026-11-07 15:10:00")]])
table("wp_wc_stock_notificationmeta", [
    c("meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("notification_id", "bigint unsigned NOT NULL"),
    c("meta_key", "varchar(255) DEFAULT NULL"), c("meta_value", "longtext"),
], [pk("meta_id"), "KEY `notification_id` (`notification_id`)"], [
    [N(1), N(1), K("verification_action_key"), E("1764460800:$wp$rcnry-verification-key")],
    [N(2), N(1), K("unsubscribe_action_key"), E("1764460800:$wp$rcnry-unsubscribe-key")],
    [N(3), N(1), K("posted_attributes"), K("a:1:{s:13:\"attribute_fit\";s:4:\"slim\";}")],
])
table("wp_wc_stock_notifications", [
    c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("product_id", "bigint unsigned NOT NULL"),
    c("user_id", "bigint unsigned NOT NULL DEFAULT 0"), c("user_email", "varchar(100) NOT NULL"),
    c("status", "varchar(20) NOT NULL"), c("date_created_gmt", "datetime NOT NULL"),
    c("date_modified_gmt", "datetime NULL"), c("date_confirmed_gmt", "datetime NULL"),
    c("date_last_attempt_gmt", "datetime NULL"), c("date_notified_gmt", "datetime NULL"),
    c("date_cancelled_gmt", "datetime NULL"), c("cancellation_source", "varchar(50) NULL"),
], [pk("id"), "KEY `product_id` (`product_id`)", "KEY `user_email` (`user_email`)"], [
    [N(1), N(200), N(0), email("rcnry.stocksub@mail.test", 100), K("active"), K("2026-11-10 09:00:00"), NULL,
     K("2026-11-10 09:05:00"), NULL, NULL, NULL, NULL],
])
table("wp_wc_tax_rate_classes", [
    c("tax_rate_class_id", "bigint unsigned NOT NULL auto_increment"), c("name", "varchar(200) NOT NULL DEFAULT ''"),
    c("slug", "varchar(200) NOT NULL DEFAULT ''"),
], [pk("tax_rate_class_id"), "UNIQUE KEY `slug` (`slug`(191))"], [[N(1), K("Reduced rate"), K("reduced-rate")],
                                                                   [N(2), K("Zero rate"), K("zero-rate")]])
table("wp_wc_webhooks", [
    c("webhook_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("status", "varchar(200) NOT NULL"),
    c("name", "text NOT NULL"), c("user_id", "bigint unsigned NOT NULL"), c("delivery_url", "text NOT NULL"),
    c("secret", "text NOT NULL"), c("topic", "varchar(200) NOT NULL"), c("date_created", DT0),
    c("date_created_gmt", DT0), c("date_modified", DT0), c("date_modified_gmt", DT0),
    c("api_version", "smallint NOT NULL"), c("failure_count", "smallint NOT NULL DEFAULT '0'"),
    c("pending_delivery", "tinyint(1) NOT NULL DEFAULT '0'"),
], [pk("webhook_id"), "KEY `user_id` (`user_id`)"], [
    [N(1), K("active"), filler("Rcnry order sync to the ERP", TEXT), N(1),
     R("https://rcnry-erp.mail.test/hooks/orders?token=rcnry-hook-token", "{{url 65535}}"),
     E("rcnry-webhook-secret-0001"), K("order.created"), K("2026-10-01 09:00:00"), K("2026-10-01 09:00:00"),
     K("2026-10-01 09:00:00"), K("2026-10-01 09:00:00"), N(3), N(0), N(0)],
])

# --- woocommerce_* ---------------------------------------------------------

table("wp_woocommerce_api_keys", [
    c("key_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("user_id", "bigint unsigned NOT NULL"),
    c("description", "varchar(200) NULL"), c("permissions", "varchar(10) NOT NULL"),
    c("consumer_key", "char(64) NOT NULL"), c("consumer_secret", "char(43) NOT NULL"), c("nonces", "longtext NULL"),
    c("truncated_key", "char(7) NOT NULL"), c("last_access", "datetime NULL default null"),
], [pk("key_id"), "KEY `consumer_key` (`consumer_key`)", "KEY `consumer_secret` (`consumer_secret`)"], [
    [N(1), N(1), filler("Rcnry ERP sync key", 200), K("read_write"),
     E("rcnry0000000000000000000000000000000000000000000000000000000001"), E("cs_rcnry0000000000000000000000000000000001"),
     E('a:1:{i:1764460800;a:1:{i:0;s:15:"rcnry-nonce-001";}}'), E("rcnry01"), K("2026-11-30 10:00:00")],
])
table("wp_woocommerce_attribute_taxonomies", [
    c("attribute_id", "bigint unsigned NOT NULL auto_increment"), c("attribute_name", "varchar(200) NOT NULL"),
    c("attribute_label", "varchar(200) NULL"), c("attribute_type", "varchar(20) NOT NULL"),
    c("attribute_orderby", "varchar(20) NOT NULL"), c("attribute_public", "int(1) NOT NULL DEFAULT 1"),
], [pk("attribute_id"), "KEY `attribute_name` (`attribute_name`(20))"], [[N(1), K("fit"), K("Fit"), K("select"),
                                                                          K("menu_order"), N(0)]])
table("wp_woocommerce_downloadable_product_permissions", [
    c("permission_id", "bigint unsigned NOT NULL auto_increment"), c("download_id", "varchar(36) NOT NULL"),
    c("product_id", "bigint unsigned NOT NULL"), c("order_id", "bigint unsigned NOT NULL DEFAULT 0"),
    c("order_key", "varchar(200) NOT NULL"), c("user_email", "varchar(200) NOT NULL"),
    c("user_id", "bigint unsigned NULL"), c("downloads_remaining", "varchar(9) NULL"),
    c("access_granted", DT0), c("access_expires", "datetime NULL default null"),
    c("download_count", "bigint unsigned NOT NULL DEFAULT 0"),
], [pk("permission_id"), "KEY `download_order_key_product` (`product_id`,`order_id`,`order_key`(16),`download_id`)"], [
    [N(1), K("8f14e45f-ceea-467a-9575-kcnry0000001"), N(200), N(101), K("wc_order_kcnry101key"),
     email("rcnry.ada@mail.test", 200), N(23), K(""), K("2026-11-01 09:00:00"), NULL, N(1)],
    [N(2), K("8f14e45f-ceea-467a-9575-kcnry0000001"), N(200), N(104), K("wc_order_kcnry104key"),
     email("rcnry.guest@mail.test", 200), N(0), K(""), K("2026-11-04 12:00:00"), NULL, N(1)],
])
LOG_CONTEXT = '{\n    "webhook_id": 1,\n    "order_id": 101\n}'
table("wp_woocommerce_log", [
    c("log_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("timestamp", "datetime NOT NULL"),
    c("level", "smallint NOT NULL"), c("source", "varchar(200) NOT NULL"), c("message", "longtext NOT NULL"),
    c("context", "longtext NULL"),
], [pk("log_id"), "KEY `level` (`level`)"], [
    [N(1), K("2026-11-01 09:01:05"), N(200), K("webhooks-delivery"), K("Webhook 1 delivered."), K(LOG_CONTEXT)],
    [N(2), K("2026-11-01 09:02:00"), N(400), K("mailer"),
     C(cat(L("Could not send the receipt to "), email_span("scnry.log@scnry-mail.it"))), K("{}")],
])
TAX_DATA = 'a:2:{s:5:"total";a:1:{i:1;s:1:"4";}s:8:"subtotal";a:1:{i:1;s:1:"4";}}'
table("wp_woocommerce_order_itemmeta", [
    c("meta_id", "bigint unsigned NOT NULL auto_increment"), c("order_item_id", "bigint unsigned NOT NULL"),
    c("meta_key", "varchar(255) default NULL"), c("meta_value", "longtext NULL"),
], [pk("meta_id"), "KEY `order_item_id` (`order_item_id`)", "KEY `meta_key` (`meta_key`(32))"], [
    [N(1), N(1), K("_product_id"), K("200")],
    [N(2), N(1), K("_variation_id"), K("0")],
    [N(3), N(1), K("_qty"), K("2")],
    [N(4), N(1), K("_tax_class"), K("")],
    [N(5), N(1), K("_line_subtotal"), K("20")],
    [N(6), N(1), K("_line_subtotal_tax"), K("4")],
    [N(7), N(1), K("_line_total"), K("20")],
    [N(8), N(1), K("_line_tax"), K("4")],
    [N(9), N(1), K("_line_tax_data"), K(TAX_DATA)],
    [N(10), N(1), K("pa_fit"), K("Men's \"slim\" fit")],
    [N(11), N(2), K("method_id"), K("flat_rate")],
    [N(12), N(2), K("instance_id"), K("1")],
    [N(13), N(2), K("cost"), K("5.00")],
    [N(14), N(2), K("total_tax"), K("1.00")],
    [N(15), N(2), K("taxes"), K('a:1:{s:5:"total";a:1:{i:1;s:1:"1";}}')],
    [N(16), N(2), K("Items"), K("Kcnry Mug &times; 2")],
    [N(17), N(3), K("rate_id"), K("1")],
    [N(18), N(3), K("label"), K("VAT")],
    [N(19), N(3), K("compound"), K("")],
    [N(20), N(3), K("tax_amount"), K("4")],
    [N(21), N(3), K("shipping_tax_amount"), K("1")],
    [N(22), N(3), K("rate_percent"), K("20")],
    [N(23), N(4), K("discount_amount"), K("5")],
    [N(24), N(4), K("discount_amount_tax"), K("0")],
    [N(25), N(4), K("coupon_info"), K('[300,"kcnry10","percent",10]')],
])
table("wp_woocommerce_order_items", [
    c("order_item_id", "bigint unsigned NOT NULL auto_increment"), c("order_item_name", "text NOT NULL"),
    c("order_item_type", "varchar(200) NOT NULL default ''"), c("order_id", "bigint unsigned NOT NULL"),
], [pk("order_item_id"), "KEY `order_id` (`order_id`)"], [
    [N(1), K("Kcnry Mug"), K("line_item"), N(101)],
    [N(2), K("Flat rate"), K("shipping"), N(101)],
    [N(3), K("GB-VAT-1"), K("tax"), N(101)],
    [N(4), K("kcnry10"), K("coupon"), N(102)],
])
table("wp_woocommerce_payment_tokenmeta", [
    c("meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("payment_token_id", "bigint unsigned NOT NULL"),
    c("meta_key", "varchar(255) NULL"), c("meta_value", "longtext NULL"),
], [pk("meta_id"), "KEY `payment_token_id` (`payment_token_id`)", "KEY `meta_key` (`meta_key`(32))"], [
    [N(1), N(1), K("card_type"), K("visa")],
    [N(2), N(1), K("last4"), E("7381")],
    [N(3), N(1), K("expiry_year"), E("2031")],
    [N(4), N(1), K("expiry_month"), E("09")],
])
table("wp_woocommerce_payment_tokens", [
    c("token_id", "bigint unsigned NOT NULL auto_increment"), c("gateway_id", "varchar(200) NOT NULL"),
    c("token", "text NOT NULL"), c("user_id", "bigint unsigned NOT NULL DEFAULT '0'"),
    c("type", "varchar(200) NOT NULL"), c("is_default", "tinyint(1) NOT NULL DEFAULT '0'"),
], [pk("token_id"), "KEY `user_id` (`user_id`)"], [[N(1), K("kcnry_gateway"), E("rcnry-card-token-0001"), N(23), K("CC"), N(1)]])


def customer(cid, bill, ship):
    """The serialized customer of a session (R-008), its 28 fields."""
    return a_([
        ("id", s_(str(cid))),
        ("date_modified", s_("2026-11-30T10:00:00+00:00")),
        ("billing_postcode", s_(postcode_span(bill.country, bill.postcode))),
        ("billing_city", s_(city_span(bill.city))),
        ("billing_address_1", s_(street_span(bill.a1))),
        ("billing_address", s_(street_span(bill.a1))),
        ("billing_address_2", s_(street_span(bill.a2))),
        ("billing_state", s_(bill.state)),
        ("billing_country", s_(bill.country)),
        ("shipping_postcode", s_(postcode_span(ship.country, ship.postcode))),
        ("shipping_city", s_(city_span(ship.city))),
        ("shipping_address_1", s_(street_span(ship.a1))),
        ("shipping_address", s_(street_span(ship.a1))),
        ("shipping_address_2", s_(street_span(ship.a2))),
        ("shipping_state", s_(ship.state)),
        ("shipping_country", s_(ship.country)),
        ("is_vat_exempt", s_("")),
        ("calculated_shipping", s_("1")),
        ("billing_first_name", s_(bill.name.first_span())),
        ("billing_last_name", s_(bill.name.last_span())),
        ("billing_company", s_(company_span(bill.company))),
        ("billing_phone", s_(phone_span(bill.phone))),
        ("billing_email", s_(email_span(bill.email))),
        ("shipping_first_name", s_(ship.name.first_span())),
        ("shipping_last_name", s_(ship.name.last_span())),
        ("shipping_company", s_(company_span(ship.company))),
        ("shipping_phone", s_(phone_span(ship.phone))),
        ("meta_data", L("a:0:{}")),
    ])


def session(cid, bill, ship, note, cart):
    pairs = []
    if cart:
        pairs.append(("cart", s_(a_([(CART_KEY, CART_ITEM)]))))
        pairs.append(("cart_totals", s_(a_([("subtotal", s_("20.00")), ("total", s_("29.00"))]))))
        pairs.append(("applied_coupons", s_("a:0:{}")))
        pairs.append(("chosen_shipping_methods", s_(a_([(0, s_("flat_rate:1"))]))))
    pairs.append(("store_api_customer_note", s_(filler_span(note))))
    pairs.append(("customer", s_(customer(cid, bill, ship))))
    return a_(pairs)


GUEST_KEY = "t_kcnry0123456789abcdefghijklmno"
assert len(GUEST_KEY) == 32
table("wp_woocommerce_sessions", [
    c("session_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("session_key", "char(32) NOT NULL"),
    c("session_value", "longtext NOT NULL"), c("session_expiry", "bigint unsigned NOT NULL"),
], [pk("session_id"), "UNIQUE KEY `session_key` (`session_key`)"], [
    [N(1), K("23"), C(session(23, ADA_BILL, ADA_SHIP, "Rcnry: ring twice at the side gate", True)), N(1765065600)],
    [N(2), K(GUEST_KEY), C(session(0, VISITOR_BILL, VISITOR_SHIP, "", False)), N(1765065600)],
])
table("wp_woocommerce_shipping_zone_locations", [
    c("location_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("zone_id", "bigint unsigned NOT NULL"),
    c("location_code", "varchar(200) NOT NULL"), c("location_type", "varchar(40) NOT NULL"),
], [pk("location_id"), "KEY `zone_id` (`zone_id`)", "KEY `location_type_code` (`location_type`(10),`location_code`(20))"], [
    [N(1), N(1), K("GB"), K("country")],
    [N(2), N(1), K("CB*"), K("postcode")],
    [N(3), N(2), K("DE"), K("country")],
    [N(4), N(2), K("10115...10179"), K("postcode")],
    [N(5), N(3), K("CA"), K("country")],
    [N(6), N(3), K("K1A*"), K("postcode")],
    [N(7), N(4), K("GB"), K("country")],
    [N(8), N(5), K("US:CA"), K("state")],
    [N(9), N(6), K("NA"), K("continent")],
    [N(10), N(7), K("EU"), K("continent")],
])
table("wp_woocommerce_shipping_zone_methods", [
    c("zone_id", "bigint unsigned NOT NULL"), c("instance_id", "bigint unsigned NOT NULL auto_increment"),
    c("method_id", "varchar(200) NOT NULL"), c("method_order", "bigint unsigned NOT NULL"),
    c("is_enabled", "tinyint(1) NOT NULL DEFAULT '1'"),
], [pk("instance_id")], [[N(z), N(z), K("flat_rate"), N(1), N(1)] for z in range(1, 8)])
table("wp_woocommerce_shipping_zones", [
    c("zone_id", "bigint unsigned NOT NULL auto_increment"), c("zone_name", "varchar(200) NOT NULL"),
    c("zone_order", "bigint unsigned NOT NULL"),
], [pk("zone_id")], [
    [N(1), K("Cambridge"), N(1)], [N(2), K("Berlin"), N(2)], [N(3), K("Ottawa"), N(3)],
    [N(4), K("United Kingdom"), N(4)], [N(5), K("California"), N(5)], [N(6), K("North America"), N(6)],
    [N(7), K("Europe"), N(7)],
])
table("wp_woocommerce_tax_rate_locations", [
    c("location_id", "bigint unsigned NOT NULL auto_increment"), c("location_code", "varchar(200) NOT NULL"),
    c("tax_rate_id", "bigint unsigned NOT NULL"), c("location_type", "varchar(40) NOT NULL"),
], [pk("location_id"), "KEY `tax_rate_id` (`tax_rate_id`)", "KEY `location_type_code` (`location_type`(10),`location_code`(20))"], [
    [N(1), K("CB1*"), N(2), K("postcode")],
    [N(2), K("SW1A1AA"), N(3), K("postcode")],
    [N(3), K("90001...90099"), N(4), K("postcode")],
    [N(4), K("LOS ANGELES"), N(5), K("city")],
    [N(5), K("K1A0A0...K1A0M9"), N(6), K("postcode")],
    [N(6), K("1012*"), N(7), K("postcode")],
    [N(7), K("AMSTERDAM"), N(7), K("city")],
    [N(8), K("D02X285"), N(8), K("postcode")],
    [N(9), K("10115...10179"), N(9), K("postcode")],
    [N(10), K("80331*"), N(10), K("postcode")],
])
RATES = [
    (1, "GB", "", "20.0000", "VAT", 1), (2, "GB", "", "2.0000", "Cambridge levy", 2),
    (3, "GB", "", "5.0000", "Westminster levy", 2), (4, "US", "CA", "7.2500", "CA state", 1),
    (5, "US", "CA", "2.2500", "LA county", 2), (6, "CA", "ON", "13.0000", "HST", 1),
    (7, "NL", "", "21.0000", "BTW Amsterdam", 1), (8, "IE", "", "23.0000", "VAT Dublin 2", 1),
    (9, "DE", "", "19.0000", "MwSt Berlin", 1), (10, "DE", "", "7.0000", "MwSt Munich", 1),
    (11, "DE", "", "19.0000", "MwSt", 2),
]
table("wp_woocommerce_tax_rates", [
    c("tax_rate_id", "bigint unsigned NOT NULL auto_increment"), c("tax_rate_country", "varchar(2) NOT NULL DEFAULT ''"),
    c("tax_rate_state", "varchar(200) NOT NULL DEFAULT ''"), c("tax_rate", "varchar(8) NOT NULL DEFAULT ''"),
    c("tax_rate_name", "varchar(200) NOT NULL DEFAULT ''"), c("tax_rate_priority", "bigint unsigned NOT NULL"),
    c("tax_rate_compound", "int(1) NOT NULL DEFAULT 0"), c("tax_rate_shipping", "int(1) NOT NULL DEFAULT 1"),
    c("tax_rate_order", "bigint unsigned NOT NULL"), c("tax_rate_class", "varchar(200) NOT NULL DEFAULT ''"),
], [pk("tax_rate_id"), "KEY `tax_rate_country` (`tax_rate_country`)", "KEY `tax_rate_priority` (`tax_rate_priority`)"],
    [[N(i), K(cc), K(st), K(rate), K(name), N(prio), N(0), N(1), N(i - 1), K("")] for i, cc, st, rate, name, prio in RATES])


def write(path, which):
    order = sorted(TABLES)
    with open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write(HEADER)
        for name in order:
            f.write(section(name, which))
        f.write(FOOTER)


if __name__ == "__main__":
    out = sys.argv[1]
    write(os.path.join(out, "woocommerce-11.3.sql"), "inp")
    write(os.path.join(out, "woocommerce-11.3.want.sql"), "tmpl")
    if len(sys.argv) > 2:
        write(sys.argv[2], "sim")
