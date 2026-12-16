"""Writes forms.sql, the synthetic site of the M-008 golden tests, and
its templates forms.want.sql (a run from a FILE) and
forms.stdin.want.sql (a run on stdin), with the placeholders of
internal/testutil.

The site runs the five form plugins of R-011 and R-012, each at the
version that M-008 Scope names: Gravity Forms 3.2.3.1 (with its Stripe,
PayPal Checkout, Mailchimp, Signature, reCAPTCHA, and Web API add-ons),
WPForms Pro 2.0.3, Contact Form 7 6.2.6 with Flamingo 2.7.0, Fluent
Forms 7.0.1 with Pro 6.2.4, and Ninja Forms 3.16.3; a second site under
the prefix wp_2_ runs Gravity Forms with another form 1. Every table is
written in mysqldump order (by name), so the Gravity Forms and Fluent
Forms definitions come after their entries. One person, Ada (user 23,
logged in), fills a Gravity Forms entry and draft, a WPForms entry with
its entry fields and two payments, a Contact Form 7 message that
Flamingo stores with its contact, a Fluent Forms submission with its
details, draft, and Stripe transaction, and a Ninja Forms submission,
and holds a WooCommerce order: her name, email, phone, and address get
one replacement everywhere. A guest, Bea, fills a second Gravity Forms
entry with a US address, and a second draft.

Canaries (cmd/wanonymizer/helpers_test.go): rcnry in every value that a
rule replaces, empties, or turns into filler; kcnry in kept values;
scnry in values that the sweep replaces. The values without a marker
(phones, IPs, postcodes, card digits, a base64 payload) are listed in
formValues of m008_helpers_test.go.

The stdin template differs from the FILE one in the entry values whose
form definition comes later in the dump (D-06): the Gravity Forms entry
meta and drafts of both sites and the Fluent Forms entry details and
draft become filler there, each string inside a serialized or JSON
value on its own; and the page's _field_ value of another plugin, whose
post type a stdin run does not know yet, becomes filler with no known
type (D-32). The script prints how many such strings there are, and how
many entry values have no known type on stdin and from a FILE (D-12),
for the counts of m008_helpers_test.go.

Each cell is built once with its input and its templates, so the files
never drift apart; a change to the fixture is a change here. With
SIM_FILE, it also writes an output that meets the FILE template, and
with STDIN_SIM_FILE one that meets the stdin template (match them with
testutil.MatchGoldenInput). A rerun writes the same bytes. Synthetic
values only: every secret is a short fake canary.

Run in this folder: python3 -I gen-forms.py . [SIM_FILE [STDIN_SIM_FILE]]
"""
import base64
import hashlib
import importlib.util
import os
import sys

sys.dont_write_bytecode = True  # no __pycache__ beside the fixtures
HERE = os.path.dirname(os.path.abspath(__file__))
_spec = importlib.util.spec_from_file_location("gen_woocommerce", os.path.join(HERE, "gen-woocommerce.py"))
w = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(w)

K, N, NULL, R, E, X, C, Cell, Part = w.K, w.N, w.NULL, w.R, w.E, w.X, w.C, w.Cell, w.Part
L, P, F, Z, cat, s_, i_, a_, b_ = w.L, w.P, w.F, w.Z, w.cat, w.s_, w.i_, w.a_, w.b_
blen, inp_of, Name = w.blen, w.inp_of, w.Name
c, pk, TEXT, LONG, STREET, CITY = w.c, w.pk, w.TEXT, w.LONG, w.STREET, w.CITY

# --- placeholders of M-008, and their simulated output ------------------------

_SIM = w.SIM


def _after(ph, n):
    f = ph.strip("{}").split(None, n)
    return f[n] if len(f) > n else ""


def sim(ph):
    """The simulated output of a placeholder: those of gen-woocommerce.py,
    and the file names, country-less postcodes, and linked full names of
    M-008."""
    if ph is None:
        return None
    f = ph.strip("{}").split()
    span = ph.startswith("{{~")
    k = f[0].lstrip("~")
    if k == "file":
        orig = _after(ph, 2 if span else 3)
        folder, _, name = orig.rpartition("/")
        dot = name.rfind(".")
        ext = name[dot:] if dot >= 0 else ""
        new = "f" + hashlib.md5(f[1].encode()).hexdigest()[:10] + ext
        return folder + "/" + new if "/" in orig else new
    if k == "postcode" and f[2 if span else 3] == "-":
        orig = _after(ph, 3 if span else 4)
        return "".join(str((int(ch) + 3) % 10) if ch.isdigit() else ch for ch in orig)
    if k == "author" and not span and f[1] != "-":
        g, s, _ = w._user(f[1])
        return g + " " + s
    return _SIM(ph)


w.SIM = sim  # Part looks it up at each call

# --- the mode: the FILE template, or the stdin one ---------------------------

MODE = "file"
COUNT = {"before": 0, "untyped": 0}


def pre(parts):
    """An entry value whose form definition comes later in the dump: on
    stdin, filler of its byte length (D-06), counted."""
    s = inp_of(parts)
    if MODE == "stdin" and s:
        COUNT["before"] += 1
        return w.filler_span(s)
    return parts


def pre_cell(s, mx, cell):
    """pre for a whole SQL value."""
    if MODE == "stdin" and s:
        COUNT["before"] += 1
        return w.filler(s, mx)
    return cell


def untyped(s):
    """An entry value with no known field type: filler, counted (D-12)."""
    COUNT["untyped"] += 1
    return w.filler_span(s)


def untyped_cell(s, mx):
    COUNT["untyped"] += 1
    return w.filler(s, mx)


def stdin_untyped_cell(s, mx):
    """A _field_ value of a post whose type the run does not know yet:
    on stdin, where postmeta comes before posts, read as a form entry
    value with no known type, filler, counted (D-32); kept from a FILE."""
    if MODE == "stdin":
        return untyped_cell(s, mx)
    return K(s)


def stdin_any(parts):
    """A part whose stdin result is no concern of M-008 (a login before
    its users row): any value on stdin."""
    if MODE == "stdin":
        return P(inp_of(parts), "{{~any}}")
    return parts


# --- values by kind -------------------------------------------------------------

w.EMAILS.update({
    "rcnry.bea@mail.test": "bea",
    "rcnry.adapp@mail.test": "adapp",
    "rcnry.siteadmin@mail.test": "siteadmin",
    "rcnry.gfto@mail.test": "gfto",
    "rcnry.gfcc@mail.test": "gfcc",
    "rcnry.gfroute@mail.test": "gfroute",
    "rcnry.gfhelp@mail.test": "gfhelp",
    "rcnry.wpto@mail.test": "wpto",
    "rcnry.wpsender@mail.test": "wpsender",
    "rcnry.wpcc@mail.test": "wpcc",
    "rcnry.wpsum@mail.test": "wpsum",
    "rcnry.wpsum2@mail.test": "wpsum2",
    "rcnry.wpfrom@mail.test": "wpfrom",
    "rcnry.cf7sender@mail.test": "cf7sender",
    "rcnry.cf7to@mail.test": "cf7to",
    "rcnry.cf7cc@mail.test": "cf7cc",
    "rcnry.cf7bcc@mail.test": "cf7bcc",
    "rcnry.cf7sender2@mail.test": "cf7sender2",
    "rcnry.cf7reply@mail.test": "cf7reply",
    "rcnry.ffto@mail.test": "ffto",
    "rcnry.ffroute@mail.test": "ffroute",
    "rcnry.fffrom@mail.test": "fffrom",
    "rcnry.ffbcc@mail.test": "ffbcc",
    "rcnry.ffapprove@mail.test": "ffapprove",
    "rcnry.nfto@mail.test": "nfto",
    "rcnry.nffrom@mail.test": "nffrom",
    "rcnry.nfcc@mail.test": "nfcc",
    "rcnry.nfchunk@mail.test": "nfchunk",
    "rcnry.nfold@mail.test": "nfold",
    "rcnry.gffrom@mail.test": "gffromaddr",
    "rcnry.gfreply@mail.test": "gfreply",
    "rcnry.gfbcc@mail.test": "gfbcc",
    "rcnry.wpreply@mail.test": "wpreply",
    "rcnry.wptplto@mail.test": "wptplto",
    "rcnry.wptplcc@mail.test": "wptplcc",
    "rcnry.wptplsender@mail.test": "wptplsender",
    "rcnry.wptplreply@mail.test": "wptplreply",
    "rcnry.cf7to2@mail.test": "cf7to2",
    "rcnry.ffreply@mail.test": "ffreply",
    "rcnry.ffcc@mail.test": "ffcc",
    "rcnry.ffhelp@mail.test": "ffhelp",
    "rcnry.ffreport@mail.test": "ffreport",
    "rcnry.fflicense@mail.test": "fflicense",
    "rcnry.nfreply@mail.test": "nfreply",
    "rcnry.nfbcc@mail.test": "nfbcc",
    "scnry.ref@scnry-mail.it": "ref",
    "scnry.note@scnry-mail.it": "gfnote",
    "scnry.legal@scnry-mail.it": "legal",
    "scnry.provider@scnry-mail.it": "provider",
})

ADA, ADMIN = w.ADA, w.ADMIN
ADA_EMAIL, BEA_EMAIL = "rcnry.ada@mail.test", "rcnry.bea@mail.test"
ADA_PHONE, BEA_PHONE = "+1 201-555-0142", "(212) 555-0187"
ADA_FULL = "Rcnry-Ada Rcnry-Lovelace"
BEA = Name("Rcnry-Bea", "Rcnry-Guest", "-", "beafirst", "bealast")
EVE = Name("Rcnry-Eve", "Rcnry-Contact", "-", "evefirst", "evelast")
ZOE = Name("Rcnry-Zoë", "", "-", "zoefirst", "")
SITE = "https://kcnry-forms.test"
UPLOADS = SITE + "/wp-content/uploads"


def full_span(n):
    return cat(n.first_span(), L(" "), n.last_span())


def full_cell(mx):
    """Ada's full name as one value: her account's new name (D-02)."""
    return R(ADA_FULL, "{{author ada adafull %d}}" % mx)


def em(s):
    return w.email_span(s)


def ph(s):
    return w.phone_span(s)


def street(s):
    return w.street_span(s)


def city(s):
    return w.city_span(s)


def pc(cc, s):
    return w.postcode_span(cc, s)


def pc_cell(cc, s, mx):
    return w.postcode(cc, s, mx)


def pc_nocountry_cell(s, group, mx):
    """A postcode of an entry with no country: its digits drawn again
    (D-13)."""
    return R(s, "{{postcode %s %d - %s}}" % (group, mx, s))


def fl(s):
    return w.filler_span(s)


def file_span(s, group):
    return P(s, "{{~file %s %s}}" % (group, s))


def file_cell(s, group, mx):
    return R(s, "{{file %s %d %s}}" % (group, mx, s))


def ip_span(s):
    kind, g = w.IPS[s]
    return P(s, "{{~%s %s}}" % (kind, g))


def own_name_span(s, group):
    """A full name of its own (a sender name)."""
    return P(s, "{{~author %s}}" % group)


def any_span(s):
    return P(s, "{{~any}}")


def PUB(s):
    """A gateway's public key or account ID beside its secrets: kept or
    emptied, which no AC pins (R-011 and R-012 class them as links)."""
    return any_span(s)


def any_cell(s, mx):
    return R(s, "{{any %d}}" % mx)


# --- JSON, as PHP's json_encode writes it ------------------------------------


def jesc(s):
    out = []
    for ch in s:
        if ch == '"':
            out.append('\\"')
        elif ch == "\\":
            out.append("\\\\")
        elif ch == "\n":
            out.append("\\n")
        elif ch == "/":
            out.append("\\/")
        elif ord(ch) > 0x7E:
            out.append("\\u%04x" % ord(ch))
        else:
            out.append(ch)
    return "".join(out)


def js(parts):
    """parts, decoded text, as the bytes of a JSON string."""
    out = []
    for p in parts:
        q = Part.__new__(Part)
        q.inp, q.ph = jesc(p.inp), p.ph
        q.out = None if p.out is None else jesc(p.out)
        q.outlen = blen(q.out) if q.out is not None else p.outlen
        q.sim = None if p.sim is None else jesc(p.sim)
        out.append(q)
    return out


class S:
    """A JSON string built of parts of decoded text."""

    def __init__(self, parts):
        self.parts = parts


class Raw:
    """JSON text written as it is (a \\u escape kept in its form)."""

    def __init__(self, text):
        self.text = text


def J(v):
    if isinstance(v, S):
        return cat(L('"'), js(v.parts), L('"'))
    if isinstance(v, Raw):
        return L(v.text)
    if v is None:
        return L("null")
    if v is True:
        return L("true")
    if v is False:
        return L("false")
    if isinstance(v, int):
        return L(str(v))
    if isinstance(v, str):
        return L('"' + jesc(v) + '"')
    if isinstance(v, list):
        out = L("[")
        for i, x in enumerate(v):
            if i:
                out += L(",")
            out += J(x)
        return out + L("]")
    out = L("{")
    for i, (k, x) in enumerate(v.items()):
        if i:
            out += L(",")
        out += L('"' + jesc(k) + '":') + J(x)
    return out + L("}")


def ser(v):
    """A PHP serialized value from Python values (str keys and values
    kept, lists as arrays keyed 0..n-1); parts lists as they are."""
    if isinstance(v, list) and v and isinstance(v[0], Part):
        return v
    if isinstance(v, str):
        return s_(v)
    if v is True or v is False:
        return b_(v)
    if isinstance(v, int):
        return i_(v)
    if v is None:
        return L("N;")
    if isinstance(v, Obj):
        out = L('O:%d:"%s":%d:{' % (blen(v.cls), v.cls, len(v.props)))
        for k, x in v.props.items():
            out += s_(k) + ser(x)
        return out + L("}")
    if isinstance(v, list):
        return a_([(i, ser(x)) for i, x in enumerate(v)])
    return a_([(k, ser(x)) for k, x in v.items()])


class Obj:
    """A PHP object of class cls with public properties, as serialize()
    writes a stdClass that json_decode made (AC-05: class names kept)."""

    def __init__(self, cls, props):
        self.cls, self.props = cls, props


def SS(parts):
    """A serialized string of parts."""
    return s_(parts)


# --- tables ---------------------------------------------------------------------

DATE = "2026-12-01 10:00:00"
POST_COLS = w.POST_COLS


def post(pid, author, content, title, status, name, ptype):
    return [N(pid), N(author), K(DATE), K(DATE), content, title, K(""), K(status), K("closed"), K("closed"), K(""),
            name, K(""), K(""), K(DATE), K(DATE), K(""), N(0),
            K(SITE + "/?post_type=%s&p=%d" % (ptype, pid)), N(0), K(ptype), K(""), N(0)]


def meta_cols(owner):
    return [c("meta_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c(owner, "bigint unsigned NOT NULL DEFAULT '0'"),
            c("meta_key", "varchar(255) DEFAULT NULL"), c("meta_value", "longtext")]


def nf_meta_cols():
    return [c("id", "int NOT NULL AUTO_INCREMENT"), c("parent_id", "int NOT NULL"), c("key", "longtext NOT NULL"),
            c("value", "longtext"), c("meta_key", "longtext"), c("meta_value", "longtext")]


GF_FOLDER = UPLOADS + "/gravity_forms/1-kcnryhash/2026/12/"
GF_CV_URL = GF_FOLDER + "Rcnry-Ada-CV.pdf"
GF_CV_PATH = "/var/www/html/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf"
# The key of a file's own row: the SHA-512 of the file's URL, as
# GF_Field_FileUpload::get_file_upload_path_meta_key_hash makes it
# (3.2.3.1); in the output, the SHA-512 of the new URL (D-23).
GF_FILE_KEY = hashlib.sha512(GF_CV_URL.encode()).hexdigest()
# The resume tokens of the drafts: 32 hex digits, the table's primary key,
# rows in its order; each drawn again by the hash rule (D-24).
GF_DRAFT_ADA = hashlib.md5(b"kcnry-gf-draft-1").hexdigest()
GF_DRAFT_BEA = hashlib.md5(b"kcnry-gf-draft-2").hexdigest()
assert GF_DRAFT_ADA < GF_DRAFT_BEA
WP_FOLDER = UPLOADS + "/wpforms/100-kcnryhash/"
# A WPForms Pro file name as Upload::process_file makes it: the uploader's
# name, sanitized, a 32-hex wp_hash, and the extension.
WP_CV_NAME = "rcnry-ada-cv-" + hashlib.md5(b"kcnry-wp-cv").hexdigest() + ".pdf"
# The protection hash of a protected file (wp_hash of its URL in the
# plugin), in the entry's field and in wpforms_protected_files.
WP_PROTECT_HASH = "rcnryprotect" + "0" * 19 + "1"
FF_CV_URL = UPLOADS + "/fluentform/ff-0a1b2c3d4e5f60718293a4b5c6d7e8f9-ff-Rcnry-Ada-CV.pdf"
TASK_PAYLOAD = base64.b64encode(b'{"to":"rcnry.ada@mail.test","subject":"Your entry","message":"Rcnry-Ada wrote"}').decode()


def build():
    COUNT["before"], COUNT["untyped"] = 0, 0
    T = {}

    def table(name, cols, keys, rows):
        for r in rows:
            if len(r) != len(cols):
                raise SystemExit("%s: a row of %d cells for %d columns" % (name, len(r), len(cols)))
        T[name] = (cols, keys, rows)

    OPTS, PM, UM = [], [], []

    def opt(name, cell, autoload="on"):
        OPTS.append([N(len(OPTS) + 1), K(name), cell, K(autoload)])

    def meta(post_id, key, cell):
        PM.append([N(1000 + len(PM) + 1), N(post_id), K(key), cell])

    # --- Gravity Forms, site 1 -------------------------------------------------
    GF_FIELDS = [
        {"type": "name", "id": 1, "label": "Name", "nameFormat": "advanced",
         "inputs": [{"id": "1.3", "label": "First"}, {"id": "1.6", "label": "Last"}]},
        {"type": "address", "id": 2, "label": "Address",
         "inputs": [{"id": "2.%d" % i, "label": lb} for i, lb in
                    ((1, "Street Address"), (2, "Address Line 2"), (3, "City"), (4, "State"), (5, "ZIP"), (6, "Country"))]},
        {"type": "email", "id": 3, "label": "Email"},
        {"type": "phone", "id": 4, "label": "Phone", "phoneFormat": "international"},
        {"type": "textarea", "id": 5, "label": "Message"},
        {"type": "fileupload", "id": 6, "label": "CV", "multipleFiles": False},
        {"type": "list", "id": 7, "label": "Children", "enableColumns": True,
         "choices": [{"text": "Child", "value": "Child"}, {"text": "Note", "value": "Note"}]},
        {"type": "date", "id": 8, "label": "Date"},
        {"type": "select", "id": 9, "label": "Plan",
         "choices": [{"text": "Kcnry Gold", "value": "Kcnry Gold"}, {"text": "Kcnry Silver", "value": "Kcnry Silver"}]},
        {"type": "consent", "id": 10, "label": "Consent",
         "inputs": [{"id": "10.1"}, {"id": "10.2"}, {"id": "10.3"}]},
        {"type": "hidden", "id": 11, "label": "Campaign"},
        {"type": "creditcard", "id": 12, "label": "Card", "inputs": [{"id": "12.1"}, {"id": "12.4"}]},
        {"type": "signature", "id": 13, "label": "Signature"},
        {"type": "fileupload", "id": 14, "label": "Photos", "multipleFiles": True},
        {"type": "number", "id": 15, "label": "Seats"},
    ]
    GF_DISPLAY = J({"title": "Kcnry contact", "description": "", "labelPlacement": "top_label", "id": 1,
                    "fields": GF_FIELDS, "version": "3.2.3.1", "personalData": {"preventIP": False}})
    GF_REVISION = J({"title": "Kcnry contact", "id": 1,
                     "fields": [{"type": "consent", "id": 10, "label": "Consent",
                                 "description": S(cat(L("Questions: "), em("scnry.legal@scnry-mail.it")))}]})

    gm_rows = []

    def gm(form, entry, key, cell, key_cell=None):
        gm_rows.append([N(len(gm_rows) + 1), N(form), N(entry), key_cell or K(key), cell, K("")])

    msg = "Rcnry: please call me back\nbefore Friday"
    gm(1, 1, "1.3", pre_cell(ADA.first, LONG, ADA.first_cell(LONG)))
    gm(1, 1, "1.6", pre_cell(ADA.last, LONG, ADA.last_cell(LONG)))
    gm(1, 1, "2.1", pre_cell("12 Rcnry Road", LONG, X("12 Rcnry Road", STREET)))
    gm(1, 1, "2.2", pre_cell("Flat Rcnry 3", LONG, X("Flat Rcnry 3", STREET)))
    gm(1, 1, "2.3", pre_cell("Rcnry-Cambridge", LONG, X("Rcnry-Cambridge", CITY)))
    # The postcode row comes before the country row of its entry (M-005's
    # key-set hold, D-13); Gravity Forms stores the country's name.
    gm(1, 1, "2.5", pre_cell("CB1 2AB", LONG, pc_cell("GB", "CB1 2AB", LONG)))
    gm(1, 1, "2.6", pre_cell("United Kingdom", LONG, K("United Kingdom")))
    gm(1, 1, "3", pre_cell(ADA_EMAIL, LONG, w.email(ADA_EMAIL, LONG)))
    gm(1, 1, "4", pre_cell(ADA_PHONE, LONG, w.phone(ADA_PHONE, LONG)))
    gm(1, 1, "5", pre_cell(msg, LONG, w.filler(msg, LONG)))
    gm(1, 1, "6", pre_cell(GF_CV_URL, LONG, file_cell(GF_CV_URL, "adacv", LONG)))
    # A list field: a serialized array of rows, its cells free text.
    gm(1, 1, "7", C(ser([{"Child": SS(pre(fl("Rcnry-Kid Lovelace"))),
                          "Note": SS(pre(fl("Rcnry is allergic to nuts")))}])))
    gm(1, 1, "8", pre_cell("2026-12-01", LONG, K("2026-12-01")))
    gm(1, 1, "9", pre_cell("Kcnry Gold", LONG, K("Kcnry Gold")))
    gm(1, 1, "10.1", pre_cell("1", LONG, K("1")))
    gm(1, 1, "10.2", pre_cell("I agree to the kcnry terms", LONG, K("I agree to the kcnry terms")))
    gm(1, 1, "10.3", pre_cell("1", LONG, K("1")))
    gm(1, 1, "11", pre_cell("Rcnry hidden campaign ref", LONG, w.filler("Rcnry hidden campaign ref", LONG)))
    gm(1, 1, "12.1", pre_cell("XXXXXXXXXXXX9271", LONG, E("XXXXXXXXXXXX9271")))
    gm(1, 1, "12.4", pre_cell("Visa", LONG, K("Visa")))
    gm(1, 1, "13", pre_cell("rcnry-sig-5f2a.png", LONG, file_cell("rcnry-sig-5f2a.png", "adasig", LONG)))
    gm(1, 1, "14", C(J([S(pre(file_span(GF_FOLDER + "rcnry-photo-1.jpg", "adaph1"))),
                        S(pre(file_span(GF_FOLDER + "rcnry-photo-2.jpg", "adaph2")))])))
    gm(1, 1, "15", pre_cell("2", LONG, K("2")))
    # The keys of the add-ons and the plugin: by their names (R-011).
    gm(1, 1, "userregistration_password", E("rcnry-reg-pass-0001"))
    gm(1, 1, "submission_data", C(ser({
        "form_title": "Kcnry contact", "payment_amount": "10.00", "email": SS(em(ADA_EMAIL)),
        "address": SS(street("12 Rcnry Road")), "address2": SS(street("Flat Rcnry 3")),
        "city": SS(city("Rcnry-Cambridge")), "state": "", "zip": SS(pc("GB", "CB1 2AB")), "country": "GB",
        # The card of the payment add-ons: emptied (D-08).
        "card_number": SS(Z("XXXXXXXXXXXX9271")), "card_expiration_date": [SS(Z("12")), SS(Z("2029"))],
        "card_security_code": SS(Z("rcnry-cvc")), "card_name": SS(Z(ADA_FULL)),
    })))
    gb_addr = {"address_line_1": SS(street("12 Rcnry Road")), "address_line_2": SS(street("Flat Rcnry 3")),
               "admin_area_2": SS(city("Rcnry-Cambridge")), "admin_area_1": "",
               "postal_code": SS(pc("GB", "CB1 2AB")), "country_code": "GB"}
    gm(1, 1, "order_data", C(ser({
        "id": "KCNRYPPORDER01", "status": "COMPLETED",
        "payer": {"name": {"given_name": SS(ADA.first_span()), "surname": SS(ADA.last_span())},
                  "email_address": SS(em(ADA_EMAIL)), "payer_id": "KCNRYPAYER01",
                  "phone": {"phone_number": {"national_number": SS(ph(ADA_PHONE))}},
                  "address": gb_addr},
        "payment_source": {"card": {"name": SS(Z(ADA_FULL)), "last_digits": SS(Z("9271")),
                                    "expiry": SS(Z("2029-12")), "brand": "VISA"}},
        "purchase_units": [{"reference_id": "default",
                            "shipping": {"name": {"full_name": SS(full_span(ADA))}, "address": gb_addr}}],
    })))
    # A feed's status: its message emptied, its data emptied whole, its
    # timestamp and status kept (D-09).
    gm(1, 1, "feed_3_status", C(ser([{"timestamp": 1764580000, "status": "success", "code": "",
                                      "message": SS(Z("Rcnry-Ada subscribed as rcnry.ada@mail.test")),
                                      "data": []}])))
    gm(1, 1, "processed_feeds", K('a:1:{s:21:"gravityformsmailchimp";a:1:{i:0;i:3;}}'))
    gm(1, 1, "payment_gateway", K("gravityformsstripe"))
    gm(1, 1, "stripe_customer_id", K("cus_kcnryGf01"))
    gm(1, 1, "payment_element_intent_id", K("pi_kcnryGf01"))
    # The file's own row: the SHA-512 of the file's URL as key, {path, url,
    # file_name} as value, one new file name for all three (D-04); its key
    # the SHA-512 of the new URL (D-23), which the AC-02 test computes.
    gm(1, 1, GF_FILE_KEY, C(ser({"path": SS(file_span(GF_CV_PATH, "adacv")),
                                 "url": SS(file_span(GF_CV_URL, "adacv")),
                                 "file_name": SS(file_span("Rcnry-Ada-CV.pdf", "adacv"))})),
       R(GF_FILE_KEY, "{{any 255}}"))
    # Bea, a guest, with a US address whose state stays.
    bea_msg = "Rcnry: is the Gold plan open to guests"
    gm(1, 2, "1.3", pre_cell(BEA.first, LONG, BEA.first_cell(LONG)))
    gm(1, 2, "1.6", pre_cell(BEA.last, LONG, BEA.last_cell(LONG)))
    gm(1, 2, "2.1", pre_cell("350 Rcnry Avenue", LONG, X("350 Rcnry Avenue", STREET)))
    gm(1, 2, "2.3", pre_cell("Rcnry-New York", LONG, X("Rcnry-New York", CITY)))
    gm(1, 2, "2.4", pre_cell("New York", LONG, K("New York")))
    gm(1, 2, "2.5", pre_cell("10001", LONG, pc_cell("US", "10001", LONG)))
    gm(1, 2, "2.6", pre_cell("United States", LONG, K("United States")))
    gm(1, 2, "3", pre_cell(BEA_EMAIL, LONG, w.email(BEA_EMAIL, LONG)))
    gm(1, 2, "4", pre_cell(BEA_PHONE, LONG, w.phone(BEA_PHONE, LONG)))
    gm(1, 2, "5", pre_cell(bea_msg, LONG, w.filler(bea_msg, LONG)))

    GF_ENTRY_COLS = [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "mediumint unsigned NOT NULL"),
        c("post_id", "bigint unsigned DEFAULT NULL"), c("date_created", "datetime NOT NULL"),
        c("date_updated", "datetime DEFAULT NULL"), c("is_starred", "tinyint NOT NULL DEFAULT '0'"),
        c("is_read", "tinyint NOT NULL DEFAULT '0'"), c("ip", "varchar(45) NOT NULL"),
        c("source_url", "varchar(200) NOT NULL DEFAULT ''"), c("user_agent", "varchar(250) NOT NULL DEFAULT ''"),
        c("currency", "varchar(5) DEFAULT NULL"), c("payment_status", "varchar(15) DEFAULT NULL"),
        c("payment_date", "datetime DEFAULT NULL"), c("payment_amount", "decimal(19,2) DEFAULT NULL"),
        c("payment_method", "varchar(30) DEFAULT NULL"), c("transaction_id", "varchar(50) DEFAULT NULL"),
        c("is_fulfilled", "tinyint DEFAULT NULL"), c("created_by", "bigint unsigned DEFAULT NULL"),
        c("transaction_type", "tinyint DEFAULT NULL"), c("status", "varchar(20) NOT NULL DEFAULT 'active'"),
        c("source_id", "bigint unsigned DEFAULT NULL"),
    ]
    GF_META_COLS = [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "mediumint unsigned NOT NULL DEFAULT '0'"),
        c("entry_id", "bigint unsigned NOT NULL"), c("meta_key", "varchar(255) DEFAULT NULL"),
        c("meta_value", "longtext"), c("item_index", "varchar(60) DEFAULT NULL"),
    ]
    GF_FORM_COLS = [
        c("id", "mediumint unsigned NOT NULL AUTO_INCREMENT"), c("title", "varchar(150) NOT NULL"),
        c("date_created", "datetime NOT NULL"), c("date_updated", "datetime DEFAULT NULL"),
        c("is_active", "tinyint NOT NULL DEFAULT '1'"), c("is_trash", "tinyint NOT NULL DEFAULT '0'"),
    ]
    GF_FORM_META_COLS = [
        c("form_id", "mediumint unsigned NOT NULL"), c("display_meta", "longtext"), c("entries_grid_meta", "longtext"),
        c("confirmations", "longtext"), c("notifications", "longtext"),
    ]

    table("wp_gf_addon_feed", [
        c("id", "mediumint unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "mediumint unsigned NOT NULL"),
        c("is_active", "tinyint NOT NULL DEFAULT '1'"), c("feed_order", "mediumint unsigned NOT NULL DEFAULT '0'"),
        c("meta", "longtext"), c("addon_slug", "varchar(50) DEFAULT NULL"), c("event_type", "varchar(20) DEFAULT NULL"),
    ], [pk("id")], [[N(3), N(1), N(1), N(0),
                     K('{"feedName":"Kcnry Mailchimp","mailchimpList":"kcnrylist","double_optin":"1"}'),
                     K("gravityformsmailchimp"), NULL]])
    table("wp_gf_addon_payment_callback", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("lead_id", "int unsigned NOT NULL"),
        c("addon_slug", "varchar(250) NOT NULL"), c("callback_id", "varchar(250) DEFAULT NULL"),
        c("date_created", "datetime DEFAULT NULL"),
    ], [pk("id")], [[N(1), N(1), K("gravityformsstripe"), K("evt_kcnryGf01"), K(DATE)]])
    table("wp_gf_addon_payment_transaction", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("lead_id", "int unsigned NOT NULL"),
        c("transaction_type", "varchar(30) NOT NULL"), c("transaction_id", "varchar(50) DEFAULT NULL"),
        c("subscription_id", "varchar(50) DEFAULT NULL"), c("is_recurring", "tinyint NOT NULL DEFAULT '0'"),
        c("amount", "decimal(19,2) DEFAULT NULL"), c("date_created", "datetime DEFAULT NULL"),
    ], [pk("id")], [[N(1), N(1), K("payment"), K("ch_kcnryGf01"), NULL, N(0), N("10.00"), K(DATE)]])

    # Ada's draft holds a value of each kind of her form: names, an email,
    # a phone, street and city lines, a country, free text, and a card
    # number (T-04, Scope: by the field kinds).
    draft = J({
        "submitted_values": {"1.3": S(pre(ADA.first_span())), "1.6": S(pre(ADA.last_span())),
                             "3": S(pre(em(ADA_EMAIL))), "4": S(pre(ph(ADA_PHONE))),
                             "2.1": S(pre(street("12 Rcnry Road"))), "2.3": S(pre(city("Rcnry-Cambridge"))),
                             "2.6": S(pre(L("United Kingdom"))), "5": S(pre(fl("Rcnry: a draft message"))),
                             "11": S(pre(fl("Rcnry draft campaign"))), "12.1": S(pre(Z("XXXXXXXXXXXX9271")))},
        "partial_entry": {"id": None, "form_id": 1, "post_id": None, "date_created": "2026-11-30 09:00:00",
                          "ip": S(ip_span("192.0.2.10")), "source_url": SITE + "/contact/",
                          "user_agent": S(Z("Mozilla/5.0 rcnry-draft-ua")), "created_by": "23", "currency": "GBP",
                          "1.3": S(pre(ADA.first_span())), "1.6": S(pre(ADA.last_span())),
                          "3": S(pre(em(ADA_EMAIL)))},
        "field_values": "", "page_number": 1, "files": [], "gform_unique_id": "kcnry5f2a",
    })
    # Bea's draft, a guest's: a second row, so the new resume tokens must
    # differ (D-24).
    bea_draft = J({
        "submitted_values": {"3": S(pre(em(BEA_EMAIL)))},
        "partial_entry": {"id": None, "form_id": 1, "post_id": None, "date_created": "2026-11-30 11:00:00",
                          "ip": S(ip_span("198.51.100.7")), "source_url": SITE + "/contact/",
                          "user_agent": S(Z("Mozilla/5.0 rcnry-draft-ua-2")), "created_by": None, "currency": "GBP",
                          "3": S(pre(em(BEA_EMAIL)))},
        "field_values": "", "page_number": 1, "files": [], "gform_unique_id": "kcnry5f2b",
    })
    table("wp_gf_draft_submissions", [
        c("uuid", "char(32) NOT NULL"), c("email", "varchar(255) DEFAULT NULL"), c("form_id", "mediumint unsigned NOT NULL"),
        c("date_created", "datetime NOT NULL"), c("ip", "varchar(45) NOT NULL"), c("source_url", "longtext NOT NULL"),
        c("submission", "longtext NOT NULL"),
    ], [pk("uuid")], [
        [R(GF_DRAFT_ADA, "{{any 32}}"), w.email(ADA_EMAIL, 255), N(1), K("2026-11-30 09:00:00"),
         w.ip("192.0.2.10", 45), K(SITE + "/contact/"), C(draft)],
        [R(GF_DRAFT_BEA, "{{any 32}}"), w.email(BEA_EMAIL, 255), N(1), K("2026-11-30 11:00:00"),
         w.ip("198.51.100.7", 45), K(SITE + "/contact/"), C(bea_draft)],
    ])

    table("wp_gf_entry", GF_ENTRY_COLS, [pk("id")], [
        [N(1), N(1), NULL, K(DATE), K(DATE), N(0), N(1), w.ip("192.0.2.10", 45),
         C(cat(L(SITE + "/contact/?ref="), em("scnry.ref@scnry-mail.it"))), E("Mozilla/5.0 rcnry-gf-ua-1"), K("GBP"),
         K("Paid"), K(DATE), N("10.00"), K("stripe"), K("ch_kcnryGf01"), N(1), N(23), N(1), K("active"), N(12)],
        [N(2), N(1), NULL, K(DATE), K(DATE), N(0), N(0), w.ip("198.51.100.7", 45), K(SITE + "/contact/"),
         E("Mozilla/5.0 rcnry-gf-ua-2"), K("GBP"), NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, K("active"), N(12)],
    ])
    table("wp_gf_entry_meta", GF_META_COLS, [pk("id"), "KEY `entry_id` (`entry_id`)"], gm_rows)
    table("wp_gf_entry_notes", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("entry_id", "int unsigned NOT NULL"),
        c("user_name", "varchar(250) DEFAULT NULL"), c("user_id", "bigint DEFAULT NULL"),
        c("date_created", "datetime NOT NULL"), c("value", "longtext"), c("note_type", "varchar(50) DEFAULT NULL"),
        c("sub_type", "varchar(50) DEFAULT NULL"),
    ], [pk("id")], [
        # A note by staff: filler, its author a name (M-005 D-03).
        [N(1), N(1), R("Rcnry Admin Display", "{{author - gfstaff 250}}"), N(1), K(DATE),
         w.filler("Rcnry called, she moved to 12 Rcnry Road", LONG), K("user"), NULL],
        # Notes by the plugin and an add-on: kept and swept.
        [N(2), N(1), K("Admin Notification (ID: 5a1b2c3d4e5f6)"), N(0), K(DATE),
         C(cat(L("WordPress successfully passed the notification email to the sending server. Sent to "),
               em("scnry.note@scnry-mail.it"))), K("notification"), K("success")],
        [N(3), N(1), K("Stripe"), N(0), K(DATE),
         K("Payment is complete. Amount: £10.00. Transaction Id: ch_kcnryGf01."), K("success"), K("")],
    ])
    table("wp_gf_form", GF_FORM_COLS, [pk("id")], [[N(1), K("Kcnry contact"), K(DATE), K(DATE), N(1), N(0)]])
    # The admin notification holds a literal address in each address
    # setting (toEmail is the settings screen's copy of to); the user
    # notification only merge tags and a field ID, which keep their bytes.
    gf_to = cat(em("rcnry.gfto@mail.test"), L(", {admin_email}"))
    notifications = J({"5a1b2c3d4e5f6": {
        "id": "5a1b2c3d4e5f6", "isActive": True, "name": "Admin Notification", "event": "form_submission",
        "to": S(gf_to), "toType": "email", "toEmail": S(gf_to),
        "from": S(em("rcnry.gffrom@mail.test")), "fromName": S(own_name_span("Rcnry Forms Desk", "gffrom")),
        "replyTo": S(em("rcnry.gfreply@mail.test")), "cc": S(em("rcnry.gfcc@mail.test")),
        "bcc": S(em("rcnry.gfbcc@mail.test")),
        "subject": "New submission from {Name (First):1.3}", "message": "{all_fields}",
        "routing": [{"fieldId": "9", "operator": "is", "value": "Kcnry Gold",
                     "email": S(em("rcnry.gfroute@mail.test"))}],
    }, "5a1b2c3d4e5f8": {
        "id": "5a1b2c3d4e5f8", "isActive": True, "name": "User Notification", "event": "form_submission",
        "to": "3", "toType": "field", "toField": "3", "from": "{admin_email}", "fromName": "",
        "replyTo": "{Email:3}", "cc": "", "bcc": "",
        "subject": "Thanks, {Name (First):1.3}", "message": "{all_fields}",
    }})
    confirmations = J({"5a1b2c3d4e5f7": {
        "id": "5a1b2c3d4e5f7", "name": "Default Confirmation", "isDefault": True, "type": "message",
        "message": S(cat(L("Thanks {Name (First):1.3}! Questions? Write to "), em("rcnry.gfhelp@mail.test"),
                         L("."))),
        "url": "", "pageId": "", "queryString": "email={Email:3}",
    }})
    table("wp_gf_form_meta", GF_FORM_META_COLS, [pk("form_id")],
          [[N(1), C(GF_DISPLAY), NULL, C(confirmations), C(notifications)]])
    table("wp_gf_form_revisions", [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "mediumint unsigned NOT NULL"),
        c("display_meta", "longtext"), c("date_created", "datetime NOT NULL"),
    ], [pk("id")], [[N(1), N(1), C(GF_REVISION), K(DATE)]])
    table("wp_gf_form_view", [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "mediumint unsigned NOT NULL"),
        c("date_created", "datetime NOT NULL"), c("ip", "char(15) DEFAULT NULL"), c("count", "mediumint unsigned NOT NULL DEFAULT '1'"),
    ], [pk("id")], [[N(1), N(1), K(DATE), K(""), N(12)]])
    table("wp_gf_rest_api_keys", [
        c("key_id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("user_id", "bigint unsigned NOT NULL"),
        c("description", "varchar(200) DEFAULT NULL"), c("permissions", "varchar(10) NOT NULL"),
        c("consumer_key", "char(64) NOT NULL"), c("consumer_secret", "char(43) NOT NULL"), c("nonces", "longtext"),
        c("truncated_key", "char(7) NOT NULL"), c("last_access", "datetime DEFAULT NULL"),
    ], [pk("key_id")], [[N(1), N(1), K("Kcnry ERP key"), K("read"),
                         E("rcnry" + "0" * 58 + "1"), E("cs_rcnry" + "0" * 34 + "1"),
                         E('a:1:{i:1764580000;a:1:{i:0;s:15:"rcnry-nonce-001";}}'), any_cell("kcnry01", 7),
                         K(DATE)]])

    # --- Gravity Forms, site 2 (wp_2_): another form 1 ----------------------
    # Its field 1 is a single-line text and its field 3 a paragraph, where
    # form 1 of site 1 has a name and an email: the run keeps one field
    # table per site.
    S2_DISPLAY = J({"title": "Kcnry site two", "id": 1, "fields": [
        {"type": "text", "id": 1, "label": "Title"}, {"type": "textarea", "id": 3, "label": "Message"}]})
    s2_title, s2_msg = "Rcnry site two title", "Rcnry site two message about the order"
    table("wp_2_gf_entry", GF_ENTRY_COLS, [pk("id")], [
        [N(1), N(1), NULL, K(DATE), K(DATE), N(0), N(0), w.ip("203.0.113.5", 45), K(SITE + "/two/"),
         E("Mozilla/5.0 rcnry-gf2-ua"), NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, K("active"), NULL],
    ])
    table("wp_2_gf_entry_meta", GF_META_COLS, [pk("id")], [
        [N(1), N(1), N(1), K("1"), pre_cell(s2_title, LONG, w.filler(s2_title, LONG)), K("")],
        [N(2), N(1), N(1), K("3"), pre_cell(s2_msg, LONG, w.filler(s2_msg, LONG)), K("")],
    ])
    table("wp_2_gf_form", GF_FORM_COLS, [pk("id")], [[N(1), K("Kcnry site two"), K(DATE), K(DATE), N(1), N(0)]])
    table("wp_2_gf_form_meta", GF_FORM_META_COLS, [pk("form_id")], [[N(1), C(S2_DISPLAY), NULL, K("{}"), K("{}")]])

    # --- WPForms Pro 2.0.3 -------------------------------------------------
    WP_CV = WP_FOLDER + WP_CV_NAME
    WP_PH1, WP_PH2 = WP_FOLDER + "rcnry-photo-one-5f2a1c.jpg", WP_FOLDER + "rcnry-photo-two-5f2a1d.jpg"
    WP_SIG = WP_FOLDER + "rcnry-signature-5f2a1e.png"
    addr_value = "12 Rcnry Road\nFlat Rcnry 3\nRcnry-Cambridge CB1 2AB\nUnited Kingdom"
    wp_msg = "Rcnry: the café order was late"
    wp_company, wp_bio = "Rcnry Analytics Ltd", "Rcnry writes about her day"
    wp_stripe_card = "Rcnry-Ada Rcnry-Lovelace\nVisa ending 4242"
    eve_full = cat(EVE.first_span(), L(" "), EVE.last_span())

    def photo(url, name, orig, group):
        return {"value": S(file_span(url, group)), "file": S(file_span(name, group)),
                "file_original": S(file_span(orig, group + "o")), "file_user_name": S(file_span(orig, group + "o")),
                "ext": "jpg", "attachment_id": 0, "protection_hash": S(Z("rcnryprotect-" + group))}

    wp_fields = J({
        "1": {"name": "Name", "value": S(full_span(ADA)), "id": 1, "type": "name", "first": S(ADA.first_span()),
              "middle": "", "last": S(ADA.last_span())},
        "2": {"name": "Email", "value": S(em(ADA_EMAIL)), "id": 2, "type": "email"},
        "3": {"name": "Phone", "value": S(ph(ADA_PHONE)), "id": 3, "type": "phone"},
        "4": {"name": "Address", "value": S(fl(addr_value)), "id": 4, "type": "address",
              "address1": S(street("12 Rcnry Road")), "address2": S(street("Flat Rcnry 3")),
              "city": S(city("Rcnry-Cambridge")), "state": "", "postal": S(pc("GB", "CB1 2AB")), "country": "GB"},
        "5": {"name": Raw('"Caf\\u00e9 message"'), "value": S(fl(wp_msg)), "id": 5, "type": "textarea"},
        "6": {"name": "CV", "value": S(file_span(WP_CV, "wpcv")), "file": S(file_span(WP_CV_NAME, "wpcv")),
              "file_original": S(file_span("Rcnry Ada CV.pdf", "wpcvo")),
              "file_user_name": S(file_span("Rcnry Ada CV.pdf", "wpcvo")), "ext": "pdf", "attachment_id": 0,
              "protection_hash": S(Z(WP_PROTECT_HASH)), "id": 6, "type": "file-upload"},
        "7": {"name": "Photos", "value": S(cat(file_span(WP_PH1, "wpph1"), L("\n"), file_span(WP_PH2, "wpph2"))),
              "value_raw": [photo(WP_PH1, "rcnry-photo-one-5f2a1c.jpg", "Rcnry photo one.jpg", "wpph1"),
                            photo(WP_PH2, "rcnry-photo-two-5f2a1d.jpg", "Rcnry photo two.jpg", "wpph2")],
              "id": 7, "type": "file-upload"},
        "8": {"name": "Password", "value": S(Z("rcnry-pass-0001")), "id": 8, "type": "password"},
        "9": {"name": "Plan", "value": "Kcnry Gold", "value_raw": "kcnry-gold", "id": 9, "type": "select"},
        "10": {"name": "Date", "value": "12/01/2026", "date": "12/01/2026", "time": "", "unix": 1764547200, "id": 10,
               "type": "date-time"},
        "11": {"name": "Card", "value": S(Z("Rcnry-Ada Rcnry-Lovelace\nxxxx xxxx xxxx 6610\nVisa")), "id": 11,
               "type": "credit-card"},
        "12": {"name": "Ref", "value": S(fl("Rcnry hidden campaign")), "id": 12, "type": "hidden"},
        # An add-on type that the pack does not map (D-12).
        "13": {"name": "Signature", "value": S(untyped(WP_SIG)), "id": 13, "type": "signature"},
        "14": {"name": "Seats", "value": "3", "id": 14, "type": "number"},
        "15": {"name": "Rating", "value": "5", "id": 15, "type": "rating"},
        # Ada, logged in, names another person: names of their own.
        "16": {"name": "Emergency contact", "value": S(eve_full), "id": 16, "type": "name",
               "first": S(EVE.first_span()), "middle": "", "last": S(EVE.last_span())},
        "17": {"name": "Company", "value": S(fl(wp_company)), "id": 17, "type": "text"},
        "18": {"name": "About you", "value": S(fl(wp_bio)), "id": 18, "type": "richtext"},
        "19": {"name": "Stripe card", "value": S(Z(wp_stripe_card)), "id": 19, "type": "stripe-credit-card"},
    })
    table("wp_wpforms_entries", [
        c("entry_id", "bigint NOT NULL AUTO_INCREMENT"), c("form_id", "bigint NOT NULL"), c("post_id", "bigint NOT NULL"),
        c("user_id", "bigint NOT NULL"), c("status", "varchar(20) NOT NULL"), c("type", "varchar(255) NOT NULL"),
        c("viewed", "tinyint(1) DEFAULT '0'"), c("starred", "tinyint(1) DEFAULT '0'"), c("fields", "longtext NOT NULL"),
        c("meta", "longtext NOT NULL"), c("date", "datetime NOT NULL"), c("date_modified", "datetime NOT NULL"),
        c("ip_address", "varchar(128) NOT NULL"), c("user_agent", "varchar(256) NOT NULL"),
        c("user_uuid", "varchar(36) NOT NULL"), c("notes_count", "bigint DEFAULT '0'"),
    ], [pk("entry_id")], [[N(1), N(100), N(12), N(23), K(""), K(""), N(1), N(0), C(wp_fields), K(""), K(DATE), K(DATE),
                           w.ip("192.0.2.10", 128), E("Mozilla/5.0 rcnry-wp-ua"),
                           E("rcnry-0000-4000-8000-000000000001"), N(1)]])
    ef = []

    def efield(field, cell):
        ef.append([N(len(ef) + 1), N(1), N(100), N(field), cell, K(DATE)])

    efield(1, full_cell(LONG))
    efield(2, w.email(ADA_EMAIL, LONG))
    efield(3, w.phone(ADA_PHONE, LONG))
    efield(4, w.filler(addr_value, LONG))
    efield(5, w.filler(wp_msg, LONG))
    efield(6, file_cell(WP_CV, "wpcv", LONG))
    efield(7, C(cat(file_span(WP_PH1, "wpph1"), L("\n"), file_span(WP_PH2, "wpph2"))))
    efield(8, E("rcnry-pass-0001"))
    efield(9, K("Kcnry Gold"))
    efield(10, K("12/01/2026"))
    efield(11, E("Rcnry-Ada Rcnry-Lovelace\nxxxx xxxx xxxx 6610\nVisa"))
    efield(12, w.filler("Rcnry hidden campaign", LONG))
    efield(13, untyped_cell(WP_SIG, LONG))
    efield(14, K("3"))
    efield(15, K("5"))
    efield(16, C(eve_full))
    efield(17, w.filler(wp_company, LONG))
    efield(18, w.filler(wp_bio, LONG))
    efield(19, E(wp_stripe_card))
    # A field deleted from the form since: no field of its entry names it
    # (D-12).
    efield(99, untyped_cell("Rcnry answer to a deleted question", LONG))
    table("wp_wpforms_entry_fields", [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("entry_id", "bigint NOT NULL"), c("form_id", "bigint NOT NULL"),
        c("field_id", "int NOT NULL"), c("value", "longtext NOT NULL"), c("date", "datetime NOT NULL"),
    ], [pk("id")], ef)
    table("wp_wpforms_entry_meta", [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("entry_id", "bigint NOT NULL"), c("form_id", "bigint NOT NULL"),
        c("user_id", "bigint NOT NULL"), c("status", "varchar(255) NOT NULL"), c("type", "varchar(255) NOT NULL"),
        c("data", "longtext NOT NULL"), c("date", "datetime NOT NULL"),
    ], [pk("id")], [
        [N(1), N(1), N(100), N(1), K(""), K("note"), w.filler("Rcnry called about the refund by phone", LONG), K(DATE)],
        [N(2), N(1), N(100), N(0), K(""), K("log"), K("Kcnry entry viewed"), K(DATE)],
        [N(3), N(1), N(100), N(0), K(""), K("page_url"), K(SITE + "/contact/"), K(DATE)],
        [N(4), N(1), N(100), N(0), K(""), K("url_referer"), K("https://kcnry-search.test/"), K(DATE)],
    ])
    # The columns of WPForms Pro 2.0.3 (src/Pro/Db/Files/Restrictions.php):
    # the password hash emptied, the rules (roles allowed) kept.
    table("wp_wpforms_file_restrictions", [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("form_id", "bigint NOT NULL"), c("field_id", "bigint NOT NULL"),
        c("password", "varchar(255) NOT NULL"), c("rules", "longtext NOT NULL"),
    ], [pk("id"), "KEY `form_id` (`form_id`)", "KEY `field_id` (`field_id`)"],
        [[N(1), N(100), N(6), E("$P$Brcnry-restrict-0001"),
          K('a:1:{s:23:"user_roles_restrictions";a:1:{i:0;s:13:"administrator";}}')]])
    table("wp_wpforms_logs", [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("title", "varchar(255) NOT NULL"), c("message", "longtext NOT NULL"),
        c("types", "varchar(255) NOT NULL"), c("create_at", "datetime NOT NULL"), c("form_id", "bigint"),
        c("entry_id", "bigint"), c("user_id", "bigint"),
    ], [pk("id")], [[N(1), K("Kcnry spam entry"),
                     E("Array\n(\n    [email] =&gt; rcnry.ada@mail.test\n    [name] =&gt; Rcnry-Ada\n)"),
                     K("spam"), K(DATE), N(100), N(1), N(0)]])
    pay_fields = J({
        "1": {"name": "Name", "value": S(full_span(ADA)), "id": 1, "type": "name", "first": S(ADA.first_span()),
              "middle": "", "last": S(ADA.last_span())},
        "2": {"name": "Email", "value": S(em(ADA_EMAIL)), "id": 2, "type": "email"},
        "3": {"name": "Phone", "value": S(ph(ADA_PHONE)), "id": 3, "type": "phone"},
        "8": {"name": "Password", "value": S(Z("rcnry-pass-0001")), "id": 8, "type": "password"},
        "17": {"name": "Company", "value": S(fl(wp_company)), "id": 17, "type": "text"},
    })
    pmeta = []

    def pmt(pay, key, cell):
        pmeta.append([N(len(pmeta) + 1), N(pay), K(key), cell])

    pmt(1, "customer_name", full_cell(LONG))
    pmt(1, "customer_email", w.email(ADA_EMAIL, LONG))
    pmt(1, "credit_card_name", E(ADA_FULL))
    pmt(1, "credit_card_last4", E("6610"))
    pmt(1, "credit_card_expires", E("12/2029"))
    pmt(1, "credit_card_method", K("card"))
    pmt(1, "method_type", K("card"))
    pmt(1, "fields", C(pay_fields))
    pmt(1, "ip_address", w.ip("192.0.2.10", LONG))
    pmt(1, "user_agent", E("Mozilla/5.0 rcnry-wp-ua"))
    pmt(1, "user_uuid", E("rcnry-0000-4000-8000-000000000001"))
    pmt(1, "user_id", K("23"))
    pmt(1, "coupon_id", K("0"))
    pmt(1, "log", K('[{"value":"Kcnry payment completed","date":"2026-12-01 10:00:00"}]'))
    pmt(2, "payer_email", w.email(ADA_EMAIL, LONG))
    pmt(2, "payer_name", full_cell(LONG))
    pmt(2, "paypal_email", w.email("rcnry.adapp@mail.test", LONG))
    pmt(2, "venmo_username", any_cell("rcnry-ada-venmo", LONG))
    pmt(2, "country_code", K("GB"))
    pmt(2, "paypal_order_id", K("KCNRYPPWP02"))
    table("wp_wpforms_payment_meta", [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("payment_id", "bigint NOT NULL"),
        c("meta_key", "varchar(255)"), c("meta_value", "longtext"),
    ], [pk("id")], pmeta)
    PAY_COLS = [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("form_id", "bigint NOT NULL"), c("status", "varchar(10) NOT NULL"),
        c("subtotal_amount", "decimal(26,8) NOT NULL"), c("discount_amount", "decimal(26,8) NOT NULL"),
        c("total_amount", "decimal(26,8) NOT NULL"), c("currency", "varchar(3) NOT NULL"), c("entry_id", "bigint NOT NULL"),
        c("gateway", "varchar(20) NOT NULL"), c("type", "varchar(12) NOT NULL"), c("mode", "varchar(4) NOT NULL"),
        c("transaction_id", "varchar(40) NOT NULL"), c("customer_id", "varchar(40) NOT NULL"),
        c("subscription_id", "varchar(40) NOT NULL"), c("subscription_status", "varchar(10) NOT NULL"),
        c("title", "varchar(255) NOT NULL"), c("date_created_gmt", "datetime NOT NULL"),
        c("date_updated_gmt", "datetime NOT NULL"), c("is_published", "tinyint NOT NULL DEFAULT '1'"),
    ]
    table("wp_wpforms_payments", PAY_COLS, [pk("id")], [
        [N(1), N(100), K("completed"), N("10.00000000"), N("0.00000000"), N("10.00000000"), K("GBP"), N(1), K("stripe"),
         K("one-time"), K("live"), K("pi_kcnryWp01"), K("cus_kcnryWp01"), K(""), K(""), full_cell(255), K(DATE), K(DATE),
         N(1)],
        # A PayPal payment whose title is the payer's email.
        [N(2), N(100), K("completed"), N("5.00000000"), N("0.00000000"), N("5.00000000"), K("GBP"), N(1),
         K("paypal_commerce"), K("one-time"), K("live"), K("KCNRYPPWP02"), K(""), K(""), K(""),
         w.email(ADA_EMAIL, 255), K(DATE), K(DATE), N(1)],
    ])
    # The columns of WPForms Pro 2.0.3 (src/Pro/Db/Files/ProtectedFiles.php):
    # a row per protected file of an entry, its file the entry field's
    # file name (the uploader's name and a hash), which gets the entry's
    # new file name (D-04), and its protection hash emptied (Scope).
    table("wp_wpforms_protected_files", [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("entry_id", "bigint NOT NULL"), c("form_id", "bigint NOT NULL"),
        c("restriction_id", "bigint NOT NULL"), c("hash", "varchar(64) NOT NULL"), c("file", "longtext NOT NULL"),
        c("last_usage_at", "datetime NOT NULL"),
    ], [pk("id"), "KEY `entry_id` (`entry_id`)", "KEY `form_id` (`form_id`)", "KEY `restriction_id` (`restriction_id`)",
        "KEY `hash` (`hash`(32))"],
        [[N(1), N(1), N(100), N(1), E(WP_PROTECT_HASH), file_cell(WP_CV_NAME, "wpcv", LONG), K(DATE)]])
    table("wp_wpforms_tasks_meta", [
        c("id", "bigint NOT NULL AUTO_INCREMENT"), c("action", "varchar(255) NOT NULL"), c("data", "longtext NOT NULL"),
        c("date", "datetime NOT NULL"),
    ], [pk("id")], [[N(1), K("wpforms_process_entry_emails_meta"), E(TASK_PAYLOAD), K(DATE)]])

    WP_FORM = J({
        "fields": {"1": {"id": "1", "type": "name", "label": "Name", "format": "first-last"},
                   "2": {"id": "2", "type": "email", "label": "Email"},
                   "3": {"id": "3", "type": "phone", "label": "Phone"}},
        "id": "100", "field_id": 17,
        "settings": {
            "form_title": "Kcnry contact",
            "notifications": {"1": {
                "notification_name": "Default Notification",
                "email": S(cat(em("rcnry.wpto@mail.test"), L(", {admin_email}"))),
                "subject": "New Entry: Kcnry contact",
                "sender_name": S(own_name_span("Rcnry Wp Sender", "wpfrom")),
                "sender_address": S(em("rcnry.wpsender@mail.test")),
                "replyto": '{field_id="2"}',
                "carboncopy": S(em("rcnry.wpcc@mail.test")),
                "message": "{all_fields}",
            }, "2": {
                "notification_name": "Copy to the submitter",
                "email": '{field_id="2"}',
                "subject": "Your entry",
                "sender_name": "",
                "sender_address": "{admin_email}",
                "replyto": S(em("rcnry.wpreply@mail.test")),
                "carboncopy": "",
                "message": "{all_fields}",
            }},
            "confirmations": {"1": {"type": "message", "message": "<p>Thanks, we will reply soon.</p>"}},
        },
        "meta": {"template": "blank"},
    })
    # A form template of the site (post type wpforms-template): its
    # notification settings by the same rules as a form's.
    WP_TEMPLATE = J({
        "fields": {"1": {"id": "1", "type": "email", "label": "Email"}},
        "id": "110", "field_id": 2,
        "settings": {
            "form_title": "Kcnry template",
            "notifications": {"1": {
                "notification_name": "Default Notification",
                "email": S(cat(em("rcnry.wptplto@mail.test"), L(", {admin_email}"))),
                "subject": "New Entry: Kcnry template",
                "sender_name": S(own_name_span("Rcnry Template Sender", "wptplfrom")),
                "sender_address": S(em("rcnry.wptplsender@mail.test")),
                "replyto": S(em("rcnry.wptplreply@mail.test")),
                "carboncopy": S(em("rcnry.wptplcc@mail.test")),
                "message": "{all_fields}",
            }},
        },
        "meta": {"template": "kcnry-template"},
    })

    # --- Contact Form 7 6.2.6 and Flamingo 2.7.0 -------------------------
    CF7_FORM = ("<label> Your name\n    [text* your-name autocomplete:name] </label>\n\n"
                "<label> First name\n    [text your-first autocomplete:given-name] </label>\n\n"
                "<label> Last name\n    [text your-last autocomplete:family-name] </label>\n\n"
                "<label> Your email\n    [email* your-email autocomplete:email] </label>\n\n"
                "<label> Phone\n    [tel your.phone] </label>\n\n"
                "<label> Subject\n    [text* your-subject] </label>\n\n"
                "<label> Your message (optional)\n    [textarea your-message] </label>\n\n"
                "<label> CV\n    [file your-file] </label>\n\n"
                "<label> Topic\n    [select your-topic \"Kcnry billing\" \"Kcnry other\"] </label>\n\n"
                "[acceptance your-consent] Kcnry terms [/acceptance]\n\n"
                "<label> Date\n    [date your-date] </label>\n\n[hidden your-ref]\n\n[submit \"Submit\"]")
    mail = [
        ("active", True), ("subject", '[_site_title] "[your-subject]"'),
        ("sender", cat(L("[_site_title] <"), em("rcnry.cf7sender@mail.test"), L(">"))),
        ("recipient", cat(em("rcnry.cf7to@mail.test"), L(", [_site_admin_email]"))),
        ("body", "From: [your-name] [your-email]\nSubject: [your-subject]\n\n[your-message]"),
        ("additional_headers", cat(L("Reply-To: [your-email]\nCc: "), em("rcnry.cf7cc@mail.test"), L("\nBcc: "),
                                   em("rcnry.cf7bcc@mail.test"))),
        ("attachments", ""), ("use_html", False), ("exclude_blank", False),
    ]
    mail2 = [
        ("active", False), ("subject", '[_site_title] "[your-subject]"'),
        ("sender", cat(L("[_site_title] <"), em("rcnry.cf7sender2@mail.test"), L(">"))),
        ("recipient", cat(L("[your-email], "), em("rcnry.cf7to2@mail.test"))),
        ("body", "Thanks for your message:\n[your-message]"),
        ("additional_headers", cat(L("Reply-To: "), em("rcnry.cf7reply@mail.test"))),
        ("attachments", ""), ("use_html", False), ("exclude_blank", False),
    ]
    messages = [("mail_sent_ok", "Thank you for your message. It has been sent."),
                ("mail_sent_ng", "There was an error trying to send your message.")]
    additional = 'flamingo_email: "[your-email]"\nflamingo_name: "[your-name]"\nflamingo_subject: "[your-subject]"'

    def ser_pairs(pairs):
        return a_([(k, ser(v) if not (isinstance(v, list) and v and isinstance(v[0], Part)) else s_(v))
                   for k, v in pairs])

    def flat(pairs):
        """The values of a property as wpcf7_array_flatten gives them to
        implode: true as 1, false as empty."""
        out = []
        for _, v in pairs:
            if v is True:
                out.append(L("1"))
            elif v is False:
                out.append(L(""))
            elif isinstance(v, str):
                out.append(L(v))
            else:
                out.append(v)
        return out

    lines = [L(CF7_FORM)] + flat(mail) + flat(mail2) + flat(messages) + [L(additional)]
    cf7_content = []
    for i, part in enumerate(lines):
        if i:
            cf7_content += L("\n")
        cf7_content += part

    meta(300, "_form", K(CF7_FORM))
    meta(300, "_mail", C(ser_pairs(mail)))
    meta(300, "_mail_2", C(ser_pairs(mail2)))
    meta(300, "_messages", C(ser(dict(messages))))
    meta(300, "_additional_settings", K(additional))
    meta(300, "_locale", K("en_GB"))
    meta(300, "_hash", K("kcnry0cf70hash0300"))
    # The inbound message of Ada, logged in, as Flamingo stores it.
    subject = "Rcnry question about my order"
    inbound_msg = "Rcnry: my parcel went to the wrong door"
    meta(310, "_subject", w.filler(subject, LONG))
    meta(310, "_from", C(cat(full_span(ADA), L(" <"), em(ADA_EMAIL), L(">"))))
    meta(310, "_from_name", full_cell(LONG))
    meta(310, "_from_email", w.email(ADA_EMAIL, LONG))
    meta(310, "_field_your-name", full_cell(LONG))
    meta(310, "_field_your-first", ADA.first_cell(LONG))
    meta(310, "_field_your-last", ADA.last_cell(LONG))
    meta(310, "_field_your-email", w.email(ADA_EMAIL, LONG))
    # your.phone: sanitize_key drops the dot of the tag name.
    meta(310, "_field_yourphone", w.phone(ADA_PHONE, LONG))
    meta(310, "_field_your-subject", w.filler(subject, LONG))
    meta(310, "_field_your-message", w.filler(inbound_msg, LONG))
    meta(310, "_field_your-file", file_cell("Rcnry-Ada-Letter.pdf", "cf7letter", LONG))
    meta(310, "_field_your-topic", K("Kcnry billing"))
    meta(310, "_field_your-consent", K("1"))
    meta(310, "_field_your-date", K("2026-12-01"))
    meta(310, "_field_your-ref", w.filler("Rcnry hidden contact ref", LONG))
    cf7_names = ["your-name", "your-first", "your-last", "your-email", "your.phone", "your-subject", "your-message",
                 "your-file", "your-topic", "your-consent", "your-date", "your-ref"]
    meta(310, "_fields", K("a:%d:{%s}" % (len(cf7_names), "".join('s:%d:"%s";N;' % (len(n), n) for n in cf7_names))))
    meta(310, "_meta", C(ser({
        "remote_ip": SS(ip_span("192.0.2.10")), "remote_port": "54321",
        "user_agent": SS(Z("Mozilla/5.0 rcnry-cf7-ua")), "url": SITE + "/contact/", "unit_tag": "wpcf7-f300-p12-o1",
        "post_id": "12", "post_name": "contact", "post_title": "Contact", "post_url": SITE + "/contact/",
        "post_author": SS(own_name_span("Rcnry Admin Display", "pageauthor")),
        "post_author_email": SS(em("rcnry.admin@mail.test")), "site_title": "Kcnry Forms",
        "site_url": SITE, "site_admin_email": SS(em("rcnry.siteadmin@mail.test")),
        "user_login": SS(stdin_any(P("rcnry_ada", "{{~login ada}}"))), "user_email": SS(em(ADA_EMAIL)),
        "user_display_name": SS(own_name_span("Rcnry Ada Display", "adadisplay")),
    })))
    akismet = ser({"comment_author": ADA_FULL, "comment_author_email": ADA_EMAIL, "comment_content": inbound_msg,
                   "user_ip": "192.0.2.10", "user_agent": "Mozilla/5.0 rcnry-cf7-ua"})
    meta(310, "_akismet", E(inp_of(akismet)))
    meta(310, "_submission_status", K("mail_sent"))
    meta(310, "_hash", K("kcnry0inbound0hash0310"))
    # The contact of Ada.
    meta(320, "_email", w.email(ADA_EMAIL, LONG))
    meta(320, "_name", full_cell(LONG))
    meta(320, "_props", C(ser({"first_name": SS(ADA.first_span()), "last_name": SS(ADA.last_span()),
                               "name": SS(full_span(ADA))})))
    meta(320, "_last_contacted", K(DATE))

    # --- Ninja Forms 3.16.3: the submission of Ada ------------------------
    NF_FIELDS = [
        (7, "First Name", "firstname_1", "firstname"), (8, "Last Name", "lastname_1", "lastname"),
        (9, "Email", "email_1", "email"), (10, "Phone", "phone_1", "phone"), (11, "Address", "address_1", "address"),
        (12, "City", "city_1", "city"), (13, "Zip", "zip_1", "zip"), (14, "Message", "textarea_1", "textarea"),
        (15, "Children", "repeater_1", "repeater"), (16, "Signature", "signature_1", "signature"),
        (17, "Upload", "file_upload_1", "file_upload"), (18, "Plan", "listselect_1", "listselect"),
        (19, "Date", "date_1", "date"), (20, "Ref", "hidden_1", "hidden"),
        (21, "Address 2", "address2_1", "address2"), (22, "Card", "creditcard_1", "creditcard"),
        (23, "Card number", "creditcardnumber_1", "creditcardnumber"), (24, "CVC", "creditcardcvc_1", "creditcardcvc"),
        (25, "Expiry", "creditcardexpiration_1", "creditcardexpiration"),
        (26, "Name on card", "creditcardfullname_1", "creditcardfullname"),
        (27, "Card zip", "creditcardzip_1", "creditcardzip"), (28, "Password", "password_1", "password"),
        (29, "Confirm password", "passwordconfirm_1", "passwordconfirm"), (30, "reCAPTCHA", "recaptcha_1", "recaptcha"),
        (31, "reCAPTCHA v3", "recaptcha_v3_1", "recaptcha_v3"), (32, "hCaptcha", "hcaptcha_1", "hcaptcha"),
        (33, "Turnstile", "turnstile_1", "turnstile"),
    ]
    nf_msg, nf_note = "Rcnry: ring twice please", "Rcnry repeater note"
    meta(400, "_form_id", K("1"))
    meta(400, "_seq_num", K("1"))
    meta(400, "_field_7", ADA.first_cell(LONG))
    meta(400, "_field_8", ADA.last_cell(LONG))
    meta(400, "_field_9", w.email(ADA_EMAIL, LONG))
    meta(400, "_field_10", w.phone(ADA_PHONE, LONG))
    meta(400, "_field_11", X("12 Rcnry Road", STREET))
    meta(400, "_field_12", X("Rcnry-Cambridge", CITY))
    # No country field in this form: the postcode's digits drawn again.
    meta(400, "_field_13", pc_nocountry_cell("CB1 2AB", "cb12abnone", LONG))
    meta(400, "_field_14", w.filler(nf_msg, LONG))
    # A repeater: its values keyed <childId>_<index>, the child types in
    # the repeater's fields setting; a multibyte name.
    meta(400, "_field_15", C(ser({"15.1_0": {"id": "15.1_0", "value": SS(ZOE.first_span())},
                                  "15.2_0": {"id": "15.2_0", "value": SS(fl(nf_note))}})))
    meta(400, "_field_16", E('{"signature_type":"typed","typed_name":"Rcnry-Ada Rcnry-Lovelace","font":"kcnry"}'))
    # The closed File Uploads add-on: a type the pack does not map.
    meta(400, "_field_17", untyped_cell(UPLOADS + "/ninja-forms/1/rcnry-nf-upload.pdf", LONG))
    meta(400, "_field_18", K("kcnry-gold"))
    meta(400, "_field_19", K("12/01/2026"))
    meta(400, "_field_20", w.filler("Rcnry hidden ref", LONG))
    meta(400, "_field_21", X("Flat Rcnry 3", STREET))
    # Cards, passwords, and captcha responses: emptied (Scope, D-08).
    for fid, v in ((22, "rcnry-nf-card-block"), (23, "rcnry-4111-card-number"), (24, "rcnry-cvc"),
                   (25, "rcnry-12/2029"), (26, ADA_FULL), (27, "rcnry-cb1-zip"), (28, "rcnry-nf-pass-0001"),
                   (29, "rcnry-nf-pass-0001"), (30, "rcnry-nf-recaptcha-response"), (31, "rcnry-nf-recaptcha-v3-response"),
                   (32, "rcnry-nf-hcaptcha-response"), (33, "rcnry-nf-turnstile-response")):
        meta(400, "_field_%d" % fid, E(v))
    meta(400, "paypal_order_id", K("KCNRYNFPP01"))
    meta(400, "paypal_transaction_id", K("KCNRYNFTX01"))
    meta(400, "paypal_status", K("COMPLETED"))
    # A _field_ key of another plugin, on a page: a key without a rule
    # from a FILE; on stdin the page is not known yet, so the value is
    # filler with no known type (D-32).
    meta(12, "_field_kcnry_color", stdin_untyped_cell("kcnry blue", LONG))

    # --- WordPress: posts, users, options ---------------------------------
    POSTS = [
        post(12, 1, K("[contact-form-7 id=\"300\"]"), K("Contact"), "publish", K("contact"), "page"),
        post(100, 1, C(WP_FORM), K("Kcnry contact"), "publish", K("kcnry-contact"), "wpforms"),
        post(110, 1, C(WP_TEMPLATE), K("Kcnry template"), "publish", K("kcnry-template"), "wpforms-template"),
        post(300, 1, C(cf7_content), K("Kcnry contact form"), "publish", K("kcnry-contact-form"),
             "wpcf7_contact_form"),
        # The inbound message's slug is its subject, slugged: emptied
        # (D-22).
        post(310, 23, w.filler("Rcnry-Ada Rcnry-Lovelace rcnry.ada@mail.test " + subject + " " + inbound_msg, LONG),
             w.filler(subject, TEXT), "publish", E("rcnry-question-about-my-order"), "flamingo_inbound"),
        # The contact's slug is its email with @ as -, slugged: made again
        # from the replaced email (D-03), checked by the test.
        post(320, 0, C(cat(em(ADA_EMAIL), L("\n"), full_span(ADA))), w.email(ADA_EMAIL, TEXT),
             "publish", any_cell("rcnry-ada-mail-test", 200), "flamingo_contact"),
        post(400, 23, K(""), K(""), "publish", K("400"), "nf_sub"),
    ]
    um = []
    for user, name, login in ((1, ADMIN, "admin"), (23, ADA, "ada")):
        um.append([N(3000 + len(um) + 1), N(user), K("nickname"),
                   R("rcnry_" + login, "{{nick %s nick%s 4294967295}}" % (login, login))])
        um.append([N(3000 + len(um) + 1), N(user), K("first_name"), name.first_cell(LONG)])
        um.append([N(3000 + len(um) + 1), N(user), K("last_name"), name.last_cell(LONG)])
        um.append([N(3000 + len(um) + 1), N(user), K("wp_capabilities"),
                   K('a:1:{s:%d:"%s";b:1;}' % ((13, "administrator") if user == 1 else (10, "subscriber")))])
    table("wp_usermeta", meta_cols("user_id"), [pk("umeta_id")], [[r[0], r[1], r[2], r[3]] for r in um])
    T["wp_usermeta"][0][0] = c("umeta_id", "bigint unsigned NOT NULL AUTO_INCREMENT")
    table("wp_users", [
        c("ID", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("user_login", "varchar(60) NOT NULL DEFAULT ''"),
        c("user_pass", "varchar(255) NOT NULL DEFAULT ''"), c("user_nicename", "varchar(50) NOT NULL DEFAULT ''"),
        c("user_email", "varchar(100) NOT NULL DEFAULT ''"), c("user_url", "varchar(100) NOT NULL DEFAULT ''"),
        c("user_registered", w.DT0), c("user_activation_key", "varchar(255) NOT NULL DEFAULT ''"),
        c("user_status", "int NOT NULL DEFAULT '0'"), c("display_name", "varchar(250) NOT NULL DEFAULT ''"),
    ], [pk("ID")], [
        [N(1), R("rcnry_admin", "{{login admin 60}}"), R("$P$Brcnry-admin.pass", "{{pass 255}}"),
         R("rcnry-admin", "{{slug admin 50}}"), w.email("rcnry.admin@mail.test", 100), K(""), K("2020-01-02 03:04:05"),
         K(""), N(0), R("Rcnry Admin Display", "{{name admin 250}}")],
        [N(23), R("rcnry_ada", "{{login ada 60}}"), R("$P$Brcnry-ada.pass", "{{pass 255}}"),
         R("rcnry-ada", "{{slug ada 50}}"), w.email(ADA_EMAIL, 100), K(""), K("2026-10-15 08:00:00"), K(""), N(0),
         R("Rcnry Ada Display", "{{name ada 250}}")],
    ])

    # Gravity Forms options and add-on settings (R-011).
    opt("siteurl", K(SITE))
    opt("rg_gforms_key", E("rcnry-gf-license-key-0001"))
    opt("gf_site_key", K("kcnry-gf-site-key"))
    opt("gf_site_secret", E("rcnry-gf-site-secret"))
    opt("gform_installation_wizard_license_key", E("rcnry-gf-wizard-key"))
    opt("rg_gforms_captcha_public_key", K("kcnry-gf-captcha-public"))
    opt("rg_gforms_captcha_private_key", E("rcnry-gf-captcha-private"))
    opt("gravityformsaddon_gravityformsrecaptcha_settings", C(ser({
        "site_key_v2": "kcnry-site-key-v2", "secret_key_v2": SS(Z("rcnry-recaptcha-secret-v2")),
        "site_key_v3": "kcnry-site-key-v3", "secret_key_v3": SS(Z("rcnry-recaptcha-secret-v3"))})))
    opt("gravityformsaddon_gravityformswebapi_settings", C(ser({
        "enabled": "1", "public_key": "kcnry-webapi-public", "private_key": SS(Z("rcnry-webapi-private"))})))
    opt("gravityformsaddon_gravityformsstripe_settings", C(ser({
        "api_mode": "live", "live_publishable_key": SS(PUB("kcnry-gf-live-publishable")), "live_secret_key": SS(Z("sk_live_rcnry-gf")),
        "test_publishable_key": SS(PUB("kcnry-gf-test-publishable")), "test_secret_key": SS(Z("sk_test_rcnry-gf")),
        "live_signing_secret": SS(Z("whsec_rcnry-gf-live")), "test_signing_secret": SS(Z("whsec_rcnry-gf-test")),
        "live_auth_token": {"stripe_user_id": SS(PUB("acct_kcnryGf01")), "refresh_token": SS(Z("rt_rcnry-gf-live"))},
        "test_auth_token": {"stripe_user_id": SS(PUB("acct_kcnryGf02")), "refresh_token": SS(Z("rt_rcnry-gf-test"))}})))
    opt("gravityformsaddon_gravityformsmailchimp_settings", C(ser({
        "access_token": SS(Z("rcnry-mailchimp-access")), "apiKey": SS(Z("rcnry-mailchimp-key-us1")),
        "server_prefix": "us1"})))
    opt("gf_mailchimp_settings", C(ser({"apiKey": SS(Z("rcnry-mailchimp-old-key"))})))
    # With GF_ENCRYPTION_KEY: an opaque encrypted value, emptied whole.
    opt("gravityformsaddon_gravityformsppcp_settings", E('{"encrypted":true,"value":"rcnryEncryptedPpcpSettings0001=="}'))
    # WPForms options (R-012).
    opt("wpforms_license", C(ser({"key": SS(Z("rcnry-wpforms-license")), "type": "pro", "is_expired": False})))
    opt("wpforms_license_key_hash", E("rcnry-wpforms-license-hash"))
    opt("wpforms_product_events_license", E("rcnry-wpforms-events-license"))
    opt("wpforms_crypto_secret_key", E("rcnry-wpforms-crypto-key"))
    opt("wpforms_connect", E("rcnry-wpforms-connect"))
    opt("wpforms_connect_token", E("rcnry-wpforms-connect-token"))
    opt("wpforms_settings", C(ser({
        "recaptcha-type": "v2", "recaptcha-site-key": "kcnry-wp-recaptcha-site",
        "recaptcha-secret-key": SS(Z("rcnry-wp-recaptcha-secret")),
        "hcaptcha-secret-key": SS(Z("rcnry-wp-hcaptcha-secret")),
        "turnstile-secret-key": SS(Z("rcnry-wp-turnstile-secret")),
        "stripe-live-publishable-key": SS(PUB("kcnry-wp-live-publishable")), "stripe-live-secret-key": SS(Z("sk_live_rcnry-wp")),
        "stripe-test-secret-key": SS(Z("sk_test_rcnry-wp")),
        "stripe-webhooks-secret-live": SS(Z("whsec_rcnry-wp-live")),
        "stripe-webhooks-secret-test": SS(Z("whsec_rcnry-wp-test")),
        "square-webhooks-secret-live": SS(Z("rcnry-wp-square-hook")),
        "square-webhooks-secret-sandbox": SS(Z("rcnry-wp-square-hook-sandbox")),
        "geolocation-google-places-api-key": SS(Z("rcnry-wp-places-key")),
        "geolocation-mapbox-search-access-token": SS(Z("rcnry-wp-mapbox-token")),
        "email-summaries-recipients": SS(cat(em("rcnry.wpsum@mail.test"), L(", "), em("rcnry.wpsum2@mail.test"))),
        "email-summaries-from-email": SS(em("rcnry.wpfrom@mail.test")),
    })))
    opt("wpforms_stripe_connections", C(ser({"live": {
        "access_token": SS(Z("rcnry-wp-stripe-access")), "refresh_token": SS(Z("rcnry-wp-stripe-refresh")),
        "account_id": "acct_kcnryWp01"}})))
    opt("wpforms_square_connections", C(ser({"production": {
        "access_token": SS(Z("rcnry-wp-square-access")), "refresh_token": SS(Z("rcnry-wp-square-refresh")),
        "client_id": "kcnry-square-client", "merchant_id": "KCNRYSQMERCHANT"}})))
    opt("wpforms_paypal_commerce_connections", C(ser({"live": {
        "access_token": SS(Z("rcnry-wp-pp-access")), "client_token": SS(Z("rcnry-wp-pp-client-token")),
        "sdk_client_token": SS(Z("rcnry-wp-pp-sdk-token")), "secret": SS(Z("rcnry-wp-pp-secret")),
        "refresh_token": SS(Z("rcnry-wp-pp-refresh")),
        "client_id": "kcnry-pp-client", "merchant_id": "KCNRYPPMERCHANT"}})))
    opt("wpforms_providers", C(ser({
        "drip": {"kcnrydrip01": {"api_token": SS(Z("rcnry-drip-token")), "label": "Kcnry Drip", "date": 1764580000}},
        "mailchimpv3": {"kcnrymc01": {"api_key": SS(Z("rcnry-mc-key-us1")), "label": "Kcnry MC", "date": 1764580000}},
        "constant-contact-v3": {"kcnrycc01": {
            "access_token": SS(Z("rcnry-cc-access")), "refresh_token": SS(Z("rcnry-cc-refresh")),
            "email": SS(em("scnry.provider@scnry-mail.it")), "label": "Kcnry CC", "date": 1764580000}},
    })))
    opt("wpforms_lite_connect", C(ser({"site": {"key": SS(Z("rcnry-lc-site-key")), "nonce": SS(Z("rcnry-lc-nonce"))},
                                       "access_token": SS(Z("rcnry-lc-access"))})))
    opt("wpforms_lite_connect_staging", C(ser({"site": {"key": SS(Z("rcnry-lcs-site-key")),
                                                        "nonce": SS(Z("rcnry-lcs-nonce"))},
                                               "access_token": SS(Z("rcnry-lcs-access"))})))
    # Contact Form 7 (R-011): the secrets under their site keys.
    opt("wpcf7", C(ser({
        "version": "6.2.6", "recaptcha": {"kcnry-recaptcha-site": SS(Z("rcnry-cf7-recaptcha-secret"))},
        "turnstile": {"kcnry-turnstile-site": SS(Z("rcnry-cf7-turnstile-secret"))},
        "sendinblue": {"api_key": SS(Z("rcnry-cf7-brevo-key"))},
        "stripe": {"api_keys": {"publishable": SS(PUB("kcnry-cf7-publishable")), "secret": SS(Z("sk_live_rcnry-cf7"))}},
        "constant_contact": {"client_id": SS(Z("rcnry-cf7-cc-client")), "client_secret": SS(Z("rcnry-cf7-cc-secret")),
                             "access_token": SS(Z("rcnry-cf7-cc-access")),
                             "refresh_token": SS(Z("rcnry-cf7-cc-refresh"))},
        "bulk_validate": {"timestamp": 1764580000, "version": "6.2.6", "count_valid": 1, "count_invalid": 0},
    })))
    # Fluent Forms (R-012).
    opt("_fluentform_reCaptcha_details", C(ser({"siteKey": "kcnry-ff-recaptcha-site",
                                                "secretKey": SS(Z("rcnry-ff-recaptcha-secret")), "api_version": "v2"})))
    opt("_fluentform_hCaptcha_details", C(ser({"siteKey": "kcnry-ff-hcaptcha-site",
                                               "secretKey": SS(Z("rcnry-ff-hcaptcha-secret"))})))
    opt("_fluentform_turnstile_details", C(ser({"siteKey": "kcnry-ff-turnstile-site",
                                                "secretKey": SS(Z("rcnry-ff-turnstile-secret"))})))
    opt("_fluentform_mailchimp_details", C(ser({"apiKey": SS(Z("rcnry-ff-mailchimp-key")), "status": True})))
    opt("_fluentform_openai_settings", E(inp_of(ser({"access_token": "rcnry-ff-openai-key", "status": True}))))
    opt("_fluentform_cleantalk_details", C(ser({"accessKey": SS(Z("rcnry-ff-cleantalk-key")), "status": True})))
    # The sweep's email hint of the option's name reaches its other
    # values: this one holds only its recipients.
    opt("_fluentform_email_report_summary", C(ser({
        "custom_recipients": SS(cat(em("rcnry.ffreport@mail.test"), L(", {wp.admin_email}")))})))
    opt("_fluentform_telegram_settings", C(ser({"bot_token": SS(Z("rcnry-ff-telegram-token")), "chat_id": "kcnry-chat",
                                                 "status": True})))
    opt("fluentform_payment_settings_mollie", C(ser({
        "is_active": "yes", "payment_mode": "live", "live_api_key": SS(Z("live_rcnry-ff-mollie")),
        "test_api_key": SS(Z("test_rcnry-ff-mollie"))})))
    opt("_fluentform_encryption_key", E("rcnry-ff-encryption-key"))
    opt("_fluentform_security_salt", E("rcnry-ff-security-salt"))
    opt("fluentform_stripe_webhook_secret", E("whsec_rcnry-ff"))
    opt("_fluentform_global_form_settings", C(ser({"layout": {"labelPlacement": "top"},
                                                   "misc": {"geo_provider": "ipinfo.io",
                                                            "geo_provider_token": SS(Z("rcnry-ff-geo-token"))}})))
    opt("fluentform_payment_settings_stripe", C(ser({
        "is_active": "yes", "payment_mode": "live", "live_publishable_key": SS(PUB("kcnry-ff-live-publishable")),
        "live_secret_key": SS(Z("v2:rcnry-ff-stripe-live")), "test_publishable_key": SS(PUB("kcnry-ff-test-publishable")),
        "test_secret_key": SS(Z("v2:rcnry-ff-stripe-test")), "live_account_id": "acct_kcnryFf01"})))
    opt("fluentform_payment_settings_paypal", C(ser({
        "is_active": "yes", "paypal_email": SS(em("rcnry.adapp@mail.test")),
        "client_secret": SS(Z("rcnry-ff-paypal-secret"))})))
    opt("_fluentform_activecampaign_settings", C(ser({"apiUrl": "https://kcnry.api-us1.test",
                                                      "apiKey": SS(Z("rcnry-ff-ac-key")), "status": True})))
    opt("_ff_fluentform_pro_license_key", E("rcnry-ff-pro-license"))
    opt("_ff_fluentform_pro_license_status_checking", C(ser({
        "status": "valid", "customer_name": SS(own_name_span("Rcnry Licensee Name", "fflicensee")),
        "customer_email": SS(em("rcnry.fflicense@mail.test")), "expires": "2027-12-01 00:00:00"})))
    # Ninja Forms (R-011).
    opt("ninja_forms_settings", C(ser({
        "recaptcha_site_key": "kcnry-nf-recaptcha-site", "recaptcha_secret_key": SS(Z("rcnry-nf-recaptcha-secret")),
        "recaptcha_secret_key_3": SS(Z("rcnry-nf-recaptcha-secret-3")),
        "hcaptcha_secret_key": SS(Z("rcnry-nf-hcaptcha-secret")),
        "turnstile_secret_key": SS(Z("rcnry-nf-turnstile-secret")),
        "ninja-forms-mail-chimp_license": SS(Z("rcnry-nf-mailchimp-license")), "delete_on_uninstall": 0})))
    opt("nf_paypal_connect", C(ser({"credential": SS(Z("rcnry-nf-paypal-credential")),
                                    "merchant_id": "KCNRYNFMERCHANT"})))
    session = ser({"nf_processing_data": {"fields": {"9": {"value": ADA_EMAIL}, "7": {"value": ADA.first}}},
                   "nf_processing_form_data": {"form_id": 1}, "nf_processing_form_cache": {"id": 1}})
    opt("_wp_session_kcnry01", E(inp_of(session)), "off")
    opt("_wp_session_expires_kcnry01", K("1764600000"), "off")

    table("wp_options", [c("option_id", "bigint unsigned NOT NULL AUTO_INCREMENT"),
                         c("option_name", "varchar(191) NOT NULL DEFAULT ''"),
                         c("option_value", "longtext NOT NULL"), c("autoload", "varchar(20) NOT NULL DEFAULT 'yes'")],
          [pk("option_id"), "UNIQUE KEY `option_name` (`option_name`)"], OPTS)
    PM.sort(key=lambda r: int(r[0].inp))
    table("wp_postmeta", meta_cols("post_id"), [pk("meta_id"), "KEY `post_id` (`post_id`)"], PM)
    table("wp_posts", POST_COLS, [pk("ID")], POSTS)

    # --- Fluent Forms 7.0.1 and Pro 6.2.4 ----------------------------------
    def ff_stripe_addr():
        return {"line1": SS(street("12 Rcnry Road")), "line2": SS(street("Flat Rcnry 3")),
                "city": SS(city("Rcnry-Cambridge")), "state": "", "postal_code": SS(pc("GB", "CB1 2AB")),
                "country": "GB"}

    FF_FIELDS = {"fields": [
        {"index": 0, "element": "input_name", "attributes": {"name": "names"},
         "fields": {"first_name": {"element": "input_text", "attributes": {"name": "first_name"}},
                    "last_name": {"element": "input_text", "attributes": {"name": "last_name"}}}},
        {"index": 1, "element": "input_email", "attributes": {"name": "email"}},
        {"index": 2, "element": "phone", "attributes": {"name": "phone"}},
        {"index": 3, "element": "address", "attributes": {"name": "address_1"},
         "fields": {k: {"element": "select_country" if k == "country" else "input_text", "attributes": {"name": k}}
                    for k in ("address_line_1", "address_line_2", "city", "state", "zip", "country")}},
        {"index": 4, "element": "textarea", "attributes": {"name": "description"}},
        {"index": 5, "element": "input_file", "attributes": {"name": "file-upload"}},
        {"index": 6, "element": "repeater_field", "attributes": {"name": "repeater_field"},
         "fields": [{"element": "input_text", "attributes": {"name": "child_name"}},
                    {"element": "input_number", "attributes": {"name": "child_age"}}]},
        {"index": 7, "element": "select", "attributes": {"name": "dropdown"}},
        {"index": 8, "element": "input_date", "attributes": {"name": "datetime"}},
        {"index": 9, "element": "input_hidden", "attributes": {"name": "hidden"}},
        {"index": 10, "element": "input_password", "attributes": {"name": "password"}},
        # A nested container: its column holds a single-line text.
        {"index": 11, "element": "container",
         "columns": [{"fields": [{"element": "input_text", "attributes": {"name": "input_text"}}]}]},
    ], "submitButton": {"element": "button", "attributes": {"type": "submit"}}}
    ff_desc, ff_hidden, ff_text = "Rcnry: please call before ten", "Rcnry hidden ref", "Rcnry nested answer"
    ff_kid = "Rcnry-Kid One"
    ff_addr = {"address_line_1": S(street("12 Rcnry Road")), "address_line_2": S(street("Flat Rcnry 3")),
               "city": S(city("Rcnry-Cambridge")), "state": "", "zip": S(pc("GB", "CB1 2AB")), "country": "GB"}
    ff_response = J({
        "__fluent_form_embded_post_id": "12", "_wp_http_referer": "/kcnry-contact/",
        "names": {"first_name": S(ADA.first_span()), "last_name": S(ADA.last_span())},
        "email": S(em(ADA_EMAIL)), "phone": S(ph(ADA_PHONE)), "address_1": ff_addr,
        "description": S(fl(ff_desc)), "file-upload": [S(file_span(FF_CV_URL, "ffcv"))],
        "repeater_field": [[S(fl(ff_kid)), "7"]], "dropdown": "Kcnry Gold", "datetime": "2026-12-01",
        "hidden": S(fl(ff_hidden)), "password": S(Z("rcnry-ff-pass-0001")), "input_text": S(fl(ff_text)),
        "g-recaptcha-response": S(Z("rcnry-captcha-response-0001")),
        "h-captcha-response": S(Z("rcnry-hcaptcha-response-0001")),
        "cf-turnstile-response": S(Z("rcnry-turnstile-response-0001")),
        "__stripe_payment_method_id": S(Z("pm_rcnryFf01")),
        "__checkout_billing_address_details": {
            "line1": S(street("12 Rcnry Road")), "line2": S(street("Flat Rcnry 3")), "city": S(city("Rcnry-Cambridge")),
            "state": "", "postal_code": S(pc("GB", "CB1 2AB")), "country": "GB"},
        "__stripe_phone": S(ph(ADA_PHONE)), "__stripe_name": S(full_span(ADA)), "__stripe_email": S(em(ADA_EMAIL)),
    })
    table("wp_ff_scheduled_actions", [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("action", "varchar(255) DEFAULT NULL"),
        c("form_id", "bigint unsigned DEFAULT NULL"), c("origin_id", "bigint unsigned DEFAULT NULL"),
        c("feed_id", "bigint unsigned DEFAULT NULL"), c("type", "varchar(255) DEFAULT 'submission_action'"),
        c("status", "varchar(255) DEFAULT NULL"), c("data", "longtext"), c("note", "tinytext"),
        c("retry_count", "int unsigned DEFAULT '0'"), c("created_at", "timestamp NULL DEFAULT NULL"),
        c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), K("fluentform_mailchimp_feed"), N(1), N(1), N(3), K("submission_action"), K("pending"),
                     E(inp_of(ser({"feed": {"id": 3, "name": "Kcnry Mailchimp"},
                                   "processedValues": {"email": ADA_EMAIL, "first_name": ADA.first}}))),
                     E("Rcnry processing note for Ada"), N(0), K(DATE), K(DATE)]])
    table("wp_fluentform_draft_submissions", [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "int unsigned DEFAULT NULL"),
        c("hash", "varchar(255) NOT NULL"), c("type", "varchar(255) DEFAULT 'step_data'"),
        c("step_completed", "int unsigned NOT NULL"), c("user_id", "int unsigned NOT NULL"),
        c("response", "longtext"), c("source_url", "varchar(255) DEFAULT NULL"), c("browser", "varchar(45) DEFAULT NULL"),
        c("device", "varchar(45) DEFAULT NULL"), c("ip", "varchar(45) DEFAULT NULL"),
        c("created_at", "timestamp NULL DEFAULT NULL"), c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), N(1), E("rcnryffdrafthash0001"), K("step_data"), N(1), N(23),
                     C(J({"names": {"first_name": S(pre(ADA.first_span())), "last_name": S(pre(ADA.last_span()))},
                          "email": S(pre(em(ADA_EMAIL))), "phone": S(pre(ph(ADA_PHONE))),
                          "address_1": {"address_line_1": S(pre(street("12 Rcnry Road"))),
                                        "city": S(pre(city("Rcnry-Cambridge"))), "country": S(pre(L("GB")))},
                          "description": S(pre(fl(ff_desc))), "hidden": S(pre(fl("Rcnry draft ref"))),
                          "input_text": S(pre(fl("Rcnry draft answer"))),
                          "password": S(pre(Z("rcnry-ff-draft-pass")))})),
                     K(SITE + "/kcnry-contact/"), K("Chrome"), K("desktop"), w.ip("192.0.2.10", 45), K(DATE), K(DATE)]])
    det = []

    def detail(name, sub, s, cell):
        det.append([N(len(det) + 1), N(1), N(1), K(name), K(sub), pre_cell(s, LONG, cell)])

    detail("names", "first_name", ADA.first, ADA.first_cell(LONG))
    detail("names", "last_name", ADA.last, ADA.last_cell(LONG))
    detail("email", "", ADA_EMAIL, w.email(ADA_EMAIL, LONG))
    detail("phone", "", ADA_PHONE, w.phone(ADA_PHONE, LONG))
    detail("address_1", "address_line_1", "12 Rcnry Road", X("12 Rcnry Road", STREET))
    detail("address_1", "address_line_2", "Flat Rcnry 3", X("Flat Rcnry 3", STREET))
    detail("address_1", "city", "Rcnry-Cambridge", X("Rcnry-Cambridge", CITY))
    detail("address_1", "zip", "CB1 2AB", pc_cell("GB", "CB1 2AB", LONG))
    detail("address_1", "country", "GB", K("GB"))
    detail("description", "", ff_desc, w.filler(ff_desc, LONG))
    detail("file-upload", "0", FF_CV_URL, file_cell(FF_CV_URL, "ffcv", LONG))
    det.append([N(len(det) + 1), N(1), N(1), K("repeater_field"), K("0"),
                C(ser([SS(pre(fl(ff_kid))), SS(pre(L("7")))]))])
    detail("dropdown", "", "Kcnry Gold", K("Kcnry Gold"))
    detail("datetime", "", "2026-12-01", K("2026-12-01"))
    detail("hidden", "", ff_hidden, w.filler(ff_hidden, LONG))
    detail("input_text", "", ff_text, w.filler(ff_text, LONG))
    detail("password", "", "rcnry-ff-pass-0001", E("rcnry-ff-pass-0001"))
    table("wp_fluentform_entry_details", [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "bigint unsigned DEFAULT NULL"),
        c("submission_id", "bigint unsigned DEFAULT NULL"), c("field_name", "varchar(255) DEFAULT NULL"),
        c("sub_field_name", "varchar(255) DEFAULT NULL"), c("field_value", "longtext"),
    ], [pk("id")], det)
    table("wp_fluentform_form_analytics", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "int unsigned DEFAULT NULL"),
        c("user_id", "int unsigned DEFAULT NULL"), c("source_url", "varchar(255) NOT NULL"),
        c("platform", "char(30) DEFAULT NULL"), c("browser", "char(30) DEFAULT NULL"), c("city", "varchar(100) DEFAULT NULL"),
        c("country", "varchar(100) DEFAULT NULL"), c("ip", "char(15) DEFAULT NULL"), c("count", "int DEFAULT '1'"),
        c("created_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), N(1), N(23), K(SITE + "/kcnry-contact/"), K("desktop"), K("Chrome"), K(""), K("GB"),
                     w.ip("192.0.2.10", 15), N(3), K(DATE)]])
    ff_notification = J({
        "name": "Admin Notification", "sendTo": {
            "type": "email", "email": S(cat(em("rcnry.ffto@mail.test"), L(", {wp.admin_email}"))), "field": "",
            "routing": [{"email": S(em("rcnry.ffroute@mail.test")), "field": "dropdown", "operator": "=",
                         "value": "Kcnry Gold"}]},
        "fromName": S(own_name_span("Rcnry Ff Sender", "fffrom")), "fromEmail": S(em("rcnry.fffrom@mail.test")),
        "replyTo": S(em("rcnry.ffreply@mail.test")), "bcc": S(em("rcnry.ffbcc@mail.test")),
        "cc": S(cat(em("rcnry.ffcc@mail.test"), L(", {inputs.email}"))),
        "subject": "New entry from {inputs.names.first_name}", "message": "<p>{all_data}</p>", "enabled": True,
    })
    ff_approval = J({"status": "yes", "auto_approve": "no",
                     "notification_emails": S(cat(em("rcnry.ffapprove@mail.test"), L(", {wp.admin_email}"))),
                     "email_subject": "Approve an entry of {form_title}"})
    ff_payment = J({"currency": "GBP", "stripe_account_type": "custom",
                    "stripe_custom_config": {"payment_mode": "live", "publishable_key": S(PUB("kcnry-ffform-publishable")),
                                             "secret_key": S(Z("sk_live_rcnry-ffform"))}})
    ff_slack = J({"enabled": True, "webhook": S(Z("https://hooks.slack.test/services/rcnry-ff-hook"))})
    table("wp_fluentform_form_meta", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "int unsigned DEFAULT NULL"),
        c("meta_key", "varchar(255) NOT NULL"), c("value", "longtext"),
    ], [pk("id")], [
        [N(1), N(1), K("formSettings"), C(J({"confirmation": {"redirectTo": "samePage", "messageToShow": S(cat(
            L("Thanks! Questions? Write to "), em("rcnry.ffhelp@mail.test"), L(".")))}}))],
        [N(2), N(1), K("notifications"), C(ff_notification)],
        [N(3), N(1), K("admin_approval_settings"), C(ff_approval)],
        [N(4), N(1), K("_payment_settings"), C(ff_payment)],
        [N(5), N(1), K("slack"), C(ff_slack)],
        [N(6), N(1), K("fluentform_webhook_feed"), C(J({
            "name": "Kcnry webhook", "request_url": S(Z("https://hooks.kcnry.test/rcnry-ff-webhook")),
            "request_method": "POST", "request_format": "json",
            "request_headers": [{"key": S(Z("Authorization")), "value": S(Z("Bearer rcnry-ff-webhook-token"))}],
            "enabled": True}))],
        [N(7), N(1), K("zapier_feed"), C(J({"name": "Kcnry Zapier",
                                             "url": S(Z("https://hooks.zapier.test/rcnry-ff-zap")), "enabled": True}))],
    ])
    table("wp_fluentform_forms", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("title", "varchar(255) NOT NULL"),
        c("status", "varchar(45) DEFAULT 'Draft'"), c("appearance_settings", "text"), c("form_fields", "longtext"),
        c("has_payment", "tinyint(1) NOT NULL DEFAULT '0'"), c("type", "varchar(45) DEFAULT NULL"),
        c("conditions", "text"), c("created_by", "int DEFAULT NULL"),
        c("created_at", "timestamp NULL DEFAULT NULL"), c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), K("Kcnry FF form"), K("published"), NULL, C(J(FF_FIELDS)), N(1), K("form"), NULL, N(1),
                     K(DATE), K(DATE)]])
    table("wp_fluentform_logs", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("parent_source_id", "int unsigned DEFAULT NULL"),
        c("source_type", "varchar(255) DEFAULT NULL"), c("source_id", "int unsigned DEFAULT NULL"),
        c("component", "varchar(255) DEFAULT NULL"), c("status", "char(30) DEFAULT NULL"),
        c("title", "varchar(255) NOT NULL"), c("description", "longtext"), c("created_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), N(1), K("submission_item"), N(1), K("EmailNotification"), K("success"),
                     K("Email Notification broadcasted"),
                     E("Email Notification broadcasted to rcnry.ada@mail.test. Subject: Thanks Rcnry-Ada"), K(DATE)]])
    table("wp_fluentform_order_items", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "int unsigned NOT NULL"),
        c("submission_id", "int unsigned NOT NULL"), c("type", "varchar(255) DEFAULT 'single'"),
        c("parent_holder", "varchar(255) DEFAULT NULL"), c("billing_interval", "varchar(255) DEFAULT NULL"),
        c("item_name", "varchar(255) DEFAULT NULL"), c("quantity", "int DEFAULT '1'"), c("item_price", "int DEFAULT NULL"),
        c("line_total", "int DEFAULT NULL"), c("created_at", "timestamp NULL DEFAULT NULL"),
        c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), N(1), N(1), K("single"), K("kcnry_plan"), NULL, K("Kcnry Gold"), N(1), N(1000), N(1000),
                     K(DATE), K(DATE)]])
    table("wp_fluentform_submission_meta", [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("response_id", "bigint unsigned DEFAULT NULL"),
        c("form_id", "int unsigned DEFAULT NULL"), c("meta_key", "varchar(45) DEFAULT NULL"), c("value", "longtext"),
        c("status", "varchar(45) DEFAULT NULL"), c("user_id", "int unsigned DEFAULT NULL"),
        c("name", "varchar(45) DEFAULT NULL"), c("created_at", "timestamp NULL DEFAULT NULL"),
        c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [
        [N(1), N(1), N(1), K("_notes"), w.filler("Rcnry asked for a call back", LONG), K("info"), N(1),
         R("Rcnry Admin Display", "{{author - ffstaff 45}}"), K(DATE), K(DATE)],
        [N(2), N(1), N(1), K("_entry_uid_hash"), E("rcnryuidhash00000001"), NULL, NULL, NULL, K(DATE), K(DATE)],
        [N(3), N(1), N(1), K("stripe_session_id"), K("cs_kcnryFf01"), NULL, NULL, NULL, K(DATE), K(DATE)],
        [N(4), N(1), N(1), K("__created_user_id"), K("23"), NULL, NULL, NULL, K(DATE), K(DATE)],
    ])
    table("wp_fluentform_submissions", [
        c("id", "bigint unsigned NOT NULL AUTO_INCREMENT"), c("form_id", "int unsigned DEFAULT NULL"),
        c("serial_number", "int unsigned DEFAULT NULL"), c("response", "longtext"),
        c("source_url", "varchar(255) DEFAULT NULL"), c("user_id", "int unsigned DEFAULT NULL"),
        c("status", "varchar(45) DEFAULT 'unread'"), c("is_favourite", "tinyint(1) NOT NULL DEFAULT '0'"),
        c("browser", "varchar(45) DEFAULT NULL"), c("device", "varchar(45) DEFAULT NULL"),
        c("ip", "varchar(45) DEFAULT NULL"), c("city", "varchar(45) DEFAULT NULL"), c("country", "varchar(45) DEFAULT NULL"),
        c("payment_status", "varchar(45) DEFAULT NULL"), c("payment_method", "varchar(45) DEFAULT NULL"),
        c("payment_type", "varchar(45) DEFAULT NULL"), c("currency", "varchar(45) DEFAULT NULL"),
        c("payment_total", "float DEFAULT NULL"), c("total_paid", "float DEFAULT NULL"),
        c("created_at", "timestamp NULL DEFAULT NULL"), c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), N(1), N(1), C(ff_response), C(cat(L(SITE + "/kcnry-contact/?ref="),
                                                             em("scnry.ref@scnry-mail.it"))),
                     N(23), K("read"), N(0), K("Chrome"), K("desktop"), w.ip("192.0.2.10", 45), NULL, K("GB"),
                     K("paid"), K("stripe"), K("product"), K("GBP"), N(1000), N(1000), K(DATE), K(DATE)]])
    table("wp_fluentform_subscriptions", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("submission_id", "int unsigned DEFAULT NULL"),
        c("form_id", "int unsigned DEFAULT NULL"), c("payment_total", "int DEFAULT '0'"),
        c("item_name", "varchar(255) DEFAULT NULL"), c("status", "varchar(255) DEFAULT 'pending'"),
        c("vendor_customer_id", "varchar(255) DEFAULT NULL"), c("vendor_subscription_id", "varchar(255) DEFAULT NULL"),
        c("vendor_plan_id", "varchar(255) DEFAULT NULL"), c("vendor_response", "longtext"),
        c("created_at", "timestamp NULL DEFAULT NULL"), c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [
        # A Stripe subscription: its invoice with the customer's address
        # and shipping block.
        [N(1), N(1), N(1), N(1000), K("Kcnry Gold"), K("active"), K("cus_kcnryFf01"), K("sub_kcnryFf01"),
         K("price_kcnryFf01"),
         C(ser({"id": "in_kcnryFf01", "customer": "cus_kcnryFf01", "customer_email": SS(em(ADA_EMAIL)),
                "customer_name": SS(full_span(ADA)), "customer_phone": SS(ph(ADA_PHONE)),
                "customer_address": ff_stripe_addr(),
                "customer_shipping": {"name": SS(full_span(ADA)), "phone": SS(ph(ADA_PHONE)), "address": ff_stripe_addr()},
                "status": "paid"})), K(DATE), K(DATE)],
        # A PayPal subscription: its subscriber block.
        [N(2), N(1), N(1), N(500), K("Kcnry Silver"), K("active"), K(""), K("I-KCNRYPPSUB01"), K("P-KCNRYPPPLAN01"),
         C(ser({"id": "I-KCNRYPPSUB01", "status": "ACTIVE", "plan_id": "P-KCNRYPPPLAN01",
                "subscriber": {"email_address": SS(em(ADA_EMAIL)), "payer_id": "KCNRYPAYER02",
                               "name": {"given_name": SS(ADA.first_span()), "surname": SS(ADA.last_span())},
                               "shipping_address": {"name": {"full_name": SS(full_span(ADA))}, "address": {
                                   "address_line_1": SS(street("12 Rcnry Road")),
                                   "address_line_2": SS(street("Flat Rcnry 3")),
                                   "admin_area_2": SS(city("Rcnry-Cambridge")), "admin_area_1": "",
                                   "postal_code": SS(pc("GB", "CB1 2AB")), "country_code": "GB"}}}})),
         K(DATE), K(DATE)],
    ])
    # The Stripe charge as Fluent Forms stores it: the object that
    # json_decode made, a stdClass at each level, serialized (AC-05:
    # class names kept), with the charges list of its payment intent.
    def charge():
        return Obj("stdClass", {
            "id": "ch_kcnryFf01",
            "billing_details": Obj("stdClass", {
                "name": SS(full_span(ADA)), "email": SS(em(ADA_EMAIL)), "phone": SS(ph(ADA_PHONE)),
                "address": Obj("stdClass", {"line1": SS(street("12 Rcnry Road")), "line2": SS(street("Flat Rcnry 3")),
                                            "city": SS(city("Rcnry-Cambridge")), "state": "",
                                            "postal_code": SS(pc("GB", "CB1 2AB")), "country": "GB"})}),
            "payment_method_details": Obj("stdClass", {"card": Obj("stdClass", {
                "brand": "visa", "last4": SS(Z("8731")), "fingerprint": SS(Z("rcnryFpFf0001")),
                "exp_month": SS(Z("12")), "exp_year": SS(Z("2029"))})}),
            "receipt_email": SS(em(ADA_EMAIL)),
        })
    note = charge()
    note.props["charges"] = Obj("stdClass", {"object": "list", "data": [charge()]})
    pay_note = ser(note)
    table("wp_fluentform_transactions", [
        c("id", "int unsigned NOT NULL AUTO_INCREMENT"), c("transaction_hash", "varchar(255) DEFAULT NULL"),
        c("payer_name", "varchar(255) DEFAULT NULL"), c("payer_email", "varchar(255) DEFAULT NULL"),
        c("billing_address", "varchar(255) DEFAULT NULL"), c("shipping_address", "varchar(255) DEFAULT NULL"),
        c("form_id", "int unsigned NOT NULL"), c("user_id", "int unsigned DEFAULT NULL"),
        c("submission_id", "int unsigned DEFAULT NULL"), c("subscription_id", "int unsigned DEFAULT NULL"),
        c("transaction_type", "varchar(255) DEFAULT 'onetime'"), c("payment_method", "varchar(255) DEFAULT NULL"),
        c("card_last_4", "int DEFAULT NULL"), c("card_brand", "varchar(255) DEFAULT NULL"),
        c("charge_id", "varchar(255) DEFAULT NULL"), c("payment_total", "int DEFAULT '1'"),
        c("status", "varchar(255) DEFAULT NULL"), c("currency", "varchar(255) DEFAULT NULL"),
        c("payment_mode", "varchar(255) DEFAULT NULL"), c("payment_note", "longtext"),
        c("created_at", "timestamp NULL DEFAULT NULL"), c("updated_at", "timestamp NULL DEFAULT NULL"),
    ], [pk("id")], [[N(1), any_cell("kcnryffhash0001", 255), full_cell(255), w.email(ADA_EMAIL, 255),
                     any_cell("12 Rcnry Road, Flat Rcnry 3, Rcnry-Cambridge, CB1 2AB, GB", 255),
                     any_cell("12 Rcnry Road, Rcnry-Cambridge, CB1 2AB, GB", 255), N(1), N(23), N(1), NULL,
                     K("onetime"), K("stripe"), E("8731"), K("visa"), K("ch_kcnryFf01"), N(1000), K("paid"), K("GBP"),
                     K("live"), C(pay_note), K(DATE), K(DATE)]])

    # --- Ninja Forms definitions -------------------------------------------
    table("wp_nf3_action_meta", nf_meta_cols(), [pk("id")], [])
    am = T["wp_nf3_action_meta"][2]

    def action_meta(key, cell_fn):
        # Each setting twice in its row: key and value, meta_key and
        # meta_value.
        am.append([N(len(am) + 1), N(1), K(key), cell_fn(), K(key), cell_fn()])

    action_meta("to", lambda: C(cat(em("rcnry.nfto@mail.test"), L(",{wp:admin_email}"))))
    action_meta("reply_to", lambda: w.email("rcnry.nfreply@mail.test", LONG))
    action_meta("from_name", lambda: R("Rcnry Nf Sender", "{{author - nffrom %d}}" % LONG))
    action_meta("from_address", lambda: w.email("rcnry.nffrom@mail.test", LONG))
    action_meta("cc", lambda: w.email("rcnry.nfcc@mail.test", LONG))
    action_meta("bcc", lambda: C(cat(em("rcnry.nfbcc@mail.test"), L(",{field:email_1}"))))
    action_meta("email_subject", lambda: K("Kcnry submission from {field:firstname_1}"))
    action_meta("email_message", lambda: K("{fields_table}"))
    table("wp_nf3_actions", [
        c("id", "int NOT NULL AUTO_INCREMENT"), c("title", "longtext"), c("key", "longtext"), c("type", "longtext"),
        c("active", "tinyint DEFAULT '1'"), c("parent_id", "int NOT NULL"), c("created_at", "timestamp NULL DEFAULT NULL"),
        c("updated_at", "datetime DEFAULT NULL"), c("label", "longtext"),
    ], [pk("id")], [[N(1), K("Email Notification"), K("email_1"), K("email"), N(1), N(1), K(DATE), K(DATE),
                     K("Email Notification")]])
    chunk = J({"actions": [{"type": "email", "to": S(cat(em("rcnry.nfchunk@mail.test"), L(",{wp:admin_email}"))),
                            "reply_to": S(em("rcnry.nfreply@mail.test")),
                            "from_name": S(own_name_span("Rcnry Nf Sender", "nffrom")),
                            "from_address": S(em("rcnry.nffrom@mail.test")), "cc": S(em("rcnry.nfcc@mail.test")),
                            "bcc": S(cat(em("rcnry.nfbcc@mail.test"), L(",{field:email_1}")))}]})
    table("wp_nf3_chunks", [c("id", "int NOT NULL AUTO_INCREMENT"), c("name", "varchar(200) NOT NULL"),
                            c("value", "longtext")], [pk("id")], [[N(1), K("nf_form_1_publishing_0"), C(chunk)]])
    table("wp_nf3_field_meta", nf_meta_cols(), [pk("id")], [])
    fm = T["wp_nf3_field_meta"][2]
    rep_fields = ('a:2:{i:0;a:3:{s:2:"id";s:4:"15.1";s:4:"type";s:9:"firstname";s:5:"label";s:10:"Child name";}'
                  'i:1;a:3:{s:2:"id";s:4:"15.2";s:4:"type";s:7:"textbox";s:5:"label";s:10:"Child note";}}')
    for fid, key, val in ((15, "fields", rep_fields), (9, "placeholder", "kcnry@example.test"),
                          (18, "options", 'a:1:{i:0;a:2:{s:5:"label";s:10:"Kcnry Gold";s:5:"value";s:10:"kcnry-gold";}}')):
        fm.append([N(len(fm) + 1), N(fid), K(key), K(val), K(key), K(val)])
    table("wp_nf3_fields", [
        c("id", "int NOT NULL AUTO_INCREMENT"), c("label", "longtext"), c("key", "longtext"), c("type", "longtext"),
        c("parent_id", "int NOT NULL"), c("created_at", "timestamp NULL DEFAULT NULL"), c("updated_at", "datetime DEFAULT NULL"),
        c("field_label", "longtext"), c("field_key", "longtext"), c("order", "int DEFAULT NULL"),
        c("required", "bit(1) DEFAULT NULL"), c("default_value", "longtext"), c("label_pos", "varchar(15) DEFAULT NULL"),
        c("personally_identifiable", "bit(1) DEFAULT NULL"),
    ], [pk("id")], [[N(fid), K(label), K(key), K(ftype), N(1), K(DATE), K(DATE), K(label), K(key), N(i), N(0), K(""),
                     K("above"), N(0)] for i, (fid, label, key, ftype) in enumerate(NF_FIELDS)])
    table("wp_nf3_form_meta", nf_meta_cols(), [pk("id")], [
        [N(1), N(1), K("title"), K("Kcnry NF form"), K("title"), K("Kcnry NF form")],
        [N(2), N(1), K("seq_num"), K("2"), K("seq_num"), K("2")],
    ])
    table("wp_nf3_forms", [
        c("id", "int NOT NULL AUTO_INCREMENT"), c("title", "longtext"), c("key", "longtext"),
        c("created_at", "timestamp NULL DEFAULT NULL"), c("updated_at", "datetime DEFAULT NULL"), c("views", "int DEFAULT NULL"),
        c("subs", "int DEFAULT NULL"), c("form_title", "longtext"), c("default_label_pos", "varchar(15) DEFAULT NULL"),
        c("show_title", "bit(1) DEFAULT NULL"), c("clear_complete", "bit(1) DEFAULT NULL"),
        c("hide_complete", "bit(1) DEFAULT NULL"), c("logged_in", "bit(1) DEFAULT NULL"), c("seq_num", "int DEFAULT NULL"),
    ], [pk("id")], [[N(1), K("Kcnry NF form"), K("kcnry_nf"), K(DATE), K(DATE), N(10), N(1), K("Kcnry NF form"),
                     K("above"), N(1), N(1), N(1), N(0), N(2)]])
    # The 2.9 upgrade's copy of the form: its action settings a serialized
    # string inside the serialized cache (double serialization).
    old_action = ser({"type": "email", "to": SS(em("rcnry.nfold@mail.test")),
                      "reply_to": SS(em("rcnry.nfreply@mail.test")),
                      "from_name": SS(own_name_span("Rcnry Nf Sender", "nffrom")),
                      "from_address": SS(em("rcnry.nffrom@mail.test")), "cc": SS(em("rcnry.nfcc@mail.test")),
                      "bcc": SS(cat(em("rcnry.nfbcc@mail.test"), L(",{field:email_1}")))})
    cache = ser({"settings": {"title": "Kcnry NF form"}, "actions": [SS(old_action)]})
    table("wp_nf3_upgrades", [c("id", "int NOT NULL"), c("cache", "longtext"), c("stage", "int NOT NULL DEFAULT '0'"),
                              c("maintenance", "bit(1) DEFAULT NULL")], [pk("id")], [[N(1), C(cache), N(2), N(0)]])

    # --- WooCommerce: Ada's order (HPOS) -----------------------------------
    table("wp_wc_order_addresses", w.ADDR_COLS, [pk("id")], [
        [N(1), N(101), K("billing"), ADA.first_cell(TEXT), ADA.last_cell(TEXT), K(""), X("12 Rcnry Road", STREET),
         X("Flat Rcnry 3", STREET), X("Rcnry-Cambridge", CITY), K(""), pc_cell("GB", "CB1 2AB", TEXT), K("GB"),
         w.email(ADA_EMAIL, 320), w.phone(ADA_PHONE, 100)],
    ])
    table("wp_wc_orders", w.ORDER_COLS, [pk("id")], [
        [N(101), K("wc-processing"), K("GBP"), K("shop_order"), N("0.00000000"), N("10.00000000"), N(23),
         w.email(ADA_EMAIL, 320), K(DATE), K(DATE), N(0), K("bacs"), K("Direct bank transfer"), K(""),
         w.ip("192.0.2.10", 100), E("Mozilla/5.0 rcnry-woo-ua"), K("")],
    ])
    return T


def section(T, name, which):
    cols, keys, rows = T[name]
    lines = ["  " + x for x in cols] + ["  " + k for k in keys]
    out = "\n--\n-- Table structure for table `%s`\n--\n\nDROP TABLE IF EXISTS `%s`;\n" % (name, name)
    out += "/*!40101 SET @saved_cs_client     = @@character_set_client */;\n"
    out += "/*!50503 SET character_set_client = utf8mb4 */;\n"
    out += "CREATE TABLE `%s` (\n" % name + ",\n".join(lines) + \
        "\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;\n"
    out += "/*!40101 SET character_set_client = @saved_cs_client */;\n"
    out += "\n--\n-- Dumping data for table `%s`\n--\n\nLOCK TABLES `%s` WRITE;\n" % (name, name)
    out += "/*!40000 ALTER TABLE `%s` DISABLE KEYS */;\n" % name
    if rows:
        vals = ["(" + ",".join(getattr(x, which) for x in r) + ")" for r in rows]
        out += "INSERT INTO `%s` VALUES %s;\n" % (name, ",".join(vals))
    out += "/*!40000 ALTER TABLE `%s` ENABLE KEYS */;\nUNLOCK TABLES;\n" % name
    return out


def text(T, which):
    return w.HEADER.replace("Database: shop", "Database: forms") + \
        "".join(section(T, name, which) for name in sorted(T)) + w.FOOTER


def write(path, data):
    with open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write(data)


if __name__ == "__main__":
    out = sys.argv[1]
    MODE = "file"
    file_tables = build()
    untyped_file = COUNT["untyped"]
    MODE = "stdin"
    stdin_tables = build()
    inp = text(file_tables, "inp")
    if text(stdin_tables, "inp") != inp:
        raise SystemExit("the stdin build changed the input")
    write(os.path.join(out, "forms.sql"), inp)
    write(os.path.join(out, "forms.want.sql"), text(file_tables, "tmpl"))
    write(os.path.join(out, "forms.stdin.want.sql"), text(stdin_tables, "tmpl"))
    if len(sys.argv) > 2:
        write(sys.argv[2], text(file_tables, "sim"))
    if len(sys.argv) > 3:
        write(sys.argv[3], text(stdin_tables, "sim"))
    print("entry values filled before their definition on stdin: %d; with no known type: %d on stdin, %d from a FILE"
          % (COUNT["before"], COUNT["untyped"], untyped_file))
