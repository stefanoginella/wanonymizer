package main

import (
	"hash/fnv"
	"math/rand/v2"
	"strconv"
)

// tableSpec is a table of a mix: its name, the column lines of its
// CREATE TABLE, its weight in the bytes beyond the smallest dump, and
// the source of its rows.
type tableSpec struct {
	name    string
	columns string
	weight  int
	source  func(r *rand.Rand, seed uint64) rowSource
}

// rowSource gives the rows of a table, one at a time.
type rowSource interface {
	// next appends the table's next row, "(…)", to b.
	next(b []byte) []byte
}

// newRand returns the random stream of table name under seed.
func newRand(seed uint64, name string) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	return rand.New(rand.NewPCG(seed, h.Sum64())) //nolint:gosec // G404: synthetic data, drawn from a seed on purpose
}

// mix64 is splitmix64's finalizer: a well-spread hash of x.
func mix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

// person is the name of user id under seed, the same in every table.
func person(seed uint64, id int) (first, last string) {
	h := mix64(seed ^ mix64(uint64(id))) //nolint:gosec // G115: a row id, never negative
	return firstNames[h%uint64(len(firstNames))], lastNames[(h>>32)%uint64(len(lastNames))]
}

// appendLower appends s in lower case (ASCII).
func appendLower(b []byte, s string) []byte {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b = append(b, c)
	}
	return b
}

// appendUserEmail appends the email of user id: first.lastID@mail.test.
func appendUserEmail(b []byte, seed uint64, id int) []byte {
	first, last := person(seed, id)
	b = appendLower(b, first)
	b = append(b, '.')
	b = appendLower(b, last)
	b = strconv.AppendInt(b, int64(id), 10)
	return append(b, "@mail.test"...)
}

// appendGuestEmail appends the email of a guest, drawn from r.
func appendGuestEmail(b []byte, r *rand.Rand, first, last string) []byte {
	b = appendLower(b, first)
	b = append(b, '.')
	b = appendLower(b, last)
	b = strconv.AppendInt(b, int64(r.IntN(100000)), 10)
	return append(b, "@mail.test"...)
}

// appendPhone appends a North American number in the exchange 555, in
// one of the ways people write it.
func appendPhone(b []byte, r *rand.Rand) []byte {
	area := areaCodes[r.IntN(len(areaCodes))]
	line := r.IntN(10000)
	switch r.IntN(5) {
	case 0:
		b = append(b, '(')
		b = append(b, area...)
		b = append(b, ") 555-"...)
	case 1:
		b = append(b, area...)
		b = append(b, "-555-"...)
	case 2:
		b = append(b, area...)
		b = append(b, ".555."...)
	case 3:
		b = append(b, "+1 "...)
		b = append(b, area...)
		b = append(b, " 555 "...)
	default:
		b = append(b, "+1 ("...)
		b = append(b, area...)
		b = append(b, ") 555-"...)
	}
	return append2(b, line/100, line%100)
}

// append2 appends each of ns as two digits.
func append2(b []byte, ns ...int) []byte {
	for _, n := range ns {
		b = append(b, byte('0'+n/10%10), byte('0'+n%10))
	}
	return b
}

// appendDate appends an ISO date from 2015 to 2026.
func appendDate(b []byte, r *rand.Rand) []byte {
	b = strconv.AppendInt(b, int64(2015+r.IntN(12)), 10)
	b = append(b, '-')
	b = append2(b, 1+r.IntN(12))
	b = append(b, '-')
	return append2(b, 1+r.IntN(28))
}

// appendDateTime appends an ISO date and time from 2015 to 2026.
func appendDateTime(b []byte, r *rand.Rand) []byte {
	b = appendDate(b, r)
	b = append(b, ' ')
	b = append2(b, r.IntN(24))
	b = append(b, ':')
	b = append2(b, r.IntN(60))
	b = append(b, ':')
	return append2(b, r.IntN(60))
}

// appendWords appends n words of the word list, the first capitalized
// when capital is set.
func appendWords(b []byte, r *rand.Rand, n int, capital bool) []byte {
	for i := range n {
		if i > 0 {
			b = append(b, ' ')
		}
		w := words[r.IntN(len(words))]
		if i == 0 && capital {
			b = append(b, w[0]-('a'-'A'))
			b = append(b, w[1:]...)
		} else {
			b = append(b, w...)
		}
	}
	return b
}

// appendSentence appends a sentence of words.
func appendSentence(b []byte, r *rand.Rand) []byte {
	b = appendWords(b, r, 5+r.IntN(10), true)
	return append(b, '.')
}

// appendDateSentence appends a sentence with an ISO date inside it.
func appendDateSentence(b []byte, r *rand.Rand) []byte {
	b = appendWords(b, r, 3+r.IntN(5), true)
	b = append(b, " on "...)
	b = appendDate(b, r)
	b = append(b, ' ')
	b = appendWords(b, r, 2+r.IntN(6), false)
	return append(b, '.')
}

// appendParagraph appends a paragraph of 2 to 4 sentences, one with an
// ISO date. With extras, one in five also holds a date and time, a date
// in parentheses, or a phone number; the last two the phone matcher
// reads.
func appendParagraph(b []byte, r *rand.Rand, extras bool) []byte {
	n := 2 + r.IntN(3)
	dated := r.IntN(n)
	for i := range n {
		if i > 0 {
			b = append(b, ' ')
		}
		if i == dated {
			b = appendDateSentence(b, r)
		} else {
			b = appendSentence(b, r)
		}
	}
	if !extras {
		return b
	}
	switch k := r.IntN(20); {
	case k < 2:
		b = append(b, " Doors open "...)
		b = appendDate(b, r)
		b = append(b, ' ')
		b = append2(b, 8+r.IntN(4))
		b = append(b, ":00."...)
	case k < 3:
		b = append(b, " Last checked ("...)
		b = appendDate(b, r)
		b = append(b, ")."...)
	case k < 4:
		b = append(b, " Call us at "...)
		b = appendPhone(b, r)
		b = append(b, " to order."...)
	}
	return b
}

// appendSQLString appends s as a quoted SQL string, escaped as mysqldump
// escapes it.
func appendSQLString(b, s []byte) []byte {
	b = append(b, '\'')
	for _, c := range s {
		switch c {
		case 0:
			b = append(b, '\\', '0')
		case '\'', '"', '\\':
			b = append(b, '\\', c)
		case '\n':
			b = append(b, '\\', 'n')
		case '\r':
			b = append(b, '\\', 'r')
		case 0x1a:
			b = append(b, '\\', 'Z')
		default:
			b = append(b, c)
		}
	}
	return append(b, '\'')
}

// appendQuoted appends s as a quoted SQL string; s needs no escape.
func appendQuoted[T string | []byte](b []byte, s T) []byte {
	b = append(b, '\'')
	b = append(b, s...)
	return append(b, '\'')
}

func appendIntComma(b []byte, n int) []byte {
	b = strconv.AppendInt(b, int64(n), 10)
	return append(b, ',')
}

// appendIP appends an IPv4 address of a documentation range.
func appendIP(b []byte, r *rand.Rand) []byte {
	b = append(b, [...]string{"192.0.2.", "198.51.100.", "203.0.113."}[r.IntN(3)]...)
	return strconv.AppendInt(b, int64(1+r.IntN(254)), 10)
}

const usersColumns = "  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
	"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
	"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
	"  `user_email` varchar(100) NOT NULL DEFAULT '',\n" +
	"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
	"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
	"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
	"  `user_status` int NOT NULL DEFAULT '0',\n" +
	"  `display_name` varchar(250) NOT NULL DEFAULT '',\n" +
	"  PRIMARY KEY (`ID`),\n" +
	"  KEY `user_login_key` (`user_login`),\n" +
	"  KEY `user_nicename` (`user_nicename`),\n" +
	"  KEY `user_email` (`user_email`)"

var usersTable = tableSpec{name: "wp_users", columns: usersColumns, weight: 3, source: newUsers}

// users gives the rows of wp_users: user 1, 2, … with the names of
// person.
type users struct {
	r    *rand.Rand
	seed uint64
	id   int
}

func newUsers(r *rand.Rand, seed uint64) rowSource { return &users{r: r, seed: seed} }

func (u *users) next(b []byte) []byte {
	u.id++
	first, last := person(u.seed, u.id)
	b = append(b, '(')
	b = appendIntComma(b, u.id)
	b = append(b, '\'')
	b = appendLower(b, first)
	b = appendLower(b, last)
	b = strconv.AppendInt(b, int64(u.id), 10)
	b = append(b, "','$P$B"...)
	const hashRunes = "./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	for range 30 {
		b = append(b, hashRunes[u.r.IntN(len(hashRunes))])
	}
	b = append(b, "','"...)
	b = appendLower(b, first)
	b = append(b, '-')
	b = appendLower(b, last)
	b = append(b, '-')
	b = strconv.AppendInt(b, int64(u.id), 10)
	b = append(b, "','"...)
	b = appendUserEmail(b, u.seed, u.id)
	b = append(b, "','"...)
	if u.r.IntN(4) == 0 {
		b = append(b, "https://"...)
		b = appendLower(b, first)
		b = appendLower(b, last)
		b = append(b, ".test"...)
	}
	b = append(b, "','"...)
	b = appendDateTime(b, u.r)
	b = append(b, "','',0,'"...)
	b = append(b, first...)
	b = append(b, ' ')
	b = append(b, last...)
	return append(b, "')"...)
}

const metaColumns = "  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `meta_key` varchar(255) DEFAULT NULL,\n" +
	"  `meta_value` longtext,\n" +
	"  PRIMARY KEY (`umeta_id`),\n" +
	"  KEY `user_id` (`user_id`),\n" +
	"  KEY `meta_key` (`meta_key`(191))"

var usermetaTable = tableSpec{name: "wp_usermeta", columns: metaColumns, weight: 5, source: newUsermeta}

// usermetaKeys are the keys of each user's rows, WordPress's and
// WooCommerce's.
var usermetaKeys = [...]string{
	"nickname", "first_name", "last_name", "description", "wp_capabilities",
	"billing_first_name", "billing_last_name", "billing_email", "billing_phone", "billing_city",
}

// usermeta gives the rows of wp_usermeta: the keys of usermetaKeys for
// user 1, 2, …
type usermeta struct {
	r    *rand.Rand
	seed uint64
	id   int
	val  []byte
}

func newUsermeta(r *rand.Rand, seed uint64) rowSource { return &usermeta{r: r, seed: seed} }

func (m *usermeta) next(b []byte) []byte {
	m.id++
	user := (m.id-1)/len(usermetaKeys) + 1
	key := usermetaKeys[(m.id-1)%len(usermetaKeys)]
	first, last := person(m.seed, user)
	v := m.val[:0]
	switch key {
	case "nickname":
		v = appendLower(v, first)
		v = appendLower(v, last)
		v = strconv.AppendInt(v, int64(user), 10)
	case "first_name", "billing_first_name":
		v = append(v, first...)
	case "last_name", "billing_last_name":
		v = append(v, last...)
	case "description":
		v = appendDateSentence(v, m.r)
	case "wp_capabilities":
		v = append(v, `a:1:{s:8:"customer";b:1;}`...)
	case "billing_email":
		v = appendUserEmail(v, m.seed, user)
	case "billing_phone":
		v = appendPhone(v, m.r)
	case "billing_city":
		v = append(v, [...]string{"Springfield", "Riverton", "Lakeside", "Fairview", "Greenville"}[m.r.IntN(5)]...)
	}
	m.val = v
	b = append(b, '(')
	b = appendIntComma(b, m.id)
	b = appendIntComma(b, user)
	b = appendQuoted(b, key)
	b = append(b, ',')
	b = appendSQLString(b, v)
	return append(b, ')')
}

const postsColumns = "  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `post_author` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `post_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
	"  `post_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
	"  `post_content` longtext NOT NULL,\n" +
	"  `post_title` text NOT NULL,\n" +
	"  `post_excerpt` text NOT NULL,\n" +
	"  `post_status` varchar(20) NOT NULL DEFAULT 'publish',\n" +
	"  `comment_status` varchar(20) NOT NULL DEFAULT 'open',\n" +
	"  `ping_status` varchar(20) NOT NULL DEFAULT 'open',\n" +
	"  `post_password` varchar(255) NOT NULL DEFAULT '',\n" +
	"  `post_name` varchar(200) NOT NULL DEFAULT '',\n" +
	"  `to_ping` text NOT NULL,\n" +
	"  `pinged` text NOT NULL,\n" +
	"  `post_modified` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
	"  `post_modified_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
	"  `post_content_filtered` longtext NOT NULL,\n" +
	"  `post_parent` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `guid` varchar(255) NOT NULL DEFAULT '',\n" +
	"  `menu_order` int NOT NULL DEFAULT '0',\n" +
	"  `post_type` varchar(20) NOT NULL DEFAULT 'post',\n" +
	"  `post_mime_type` varchar(100) NOT NULL DEFAULT '',\n" +
	"  `comment_count` bigint NOT NULL DEFAULT '0',\n" +
	"  PRIMARY KEY (`ID`),\n" +
	"  KEY `post_name` (`post_name`(191)),\n" +
	"  KEY `type_status_date` (`post_type`,`post_status`,`post_date`,`ID`),\n" +
	"  KEY `post_parent` (`post_parent`),\n" +
	"  KEY `post_author` (`post_author`)"

var postsTable = tableSpec{name: "wp_posts", columns: postsColumns, weight: 55, source: newPosts}

// posts gives the rows of wp_posts: each post, then 1 to 3 revisions of
// it, which repeat its first paragraphs, the last one all of them.
type posts struct {
	r       *rand.Rand
	id      int    // the last ID given
	post    int    // the ID of the current post
	author  int    // its author
	kind    string // its post type
	date    []byte // its date
	title   []byte // its title
	content []byte // its content
	ends    []int  // the end of each of its paragraphs in content
	revs    int    // its revisions
	rev     int    // its revisions given so far
}

func newPosts(r *rand.Rand, _ uint64) rowSource { return &posts{r: r} }

func (p *posts) next(b []byte) []byte {
	p.id++
	if p.rev == p.revs {
		p.newPost()
		return p.row(b, p.id, len(p.content), "publish", p.kind, 0)
	}
	p.rev++
	keep := max(1, len(p.ends)-(p.revs-p.rev))
	return p.row(b, p.id, p.ends[keep-1], "inherit", "revision", p.post)
}

// newPost draws the next post.
func (p *posts) newPost() {
	r := p.r
	p.post = p.id
	p.author = 1 + r.IntN(1+p.post/50)
	p.kind = postTypes[r.IntN(len(postTypes))]
	p.date = appendDateTime(p.date[:0], r)
	p.title = appendWords(p.title[:0], r, 3+r.IntN(5), true)
	c := p.content[:0]
	p.ends = p.ends[:0]
	for i := range 3 + r.IntN(5) {
		if i > 0 {
			c = append(c, "\n\n"...)
		}
		if i > 0 && r.IntN(4) == 0 {
			c = append(c, "<!-- wp:heading -->\n<h2 class=\"wp-block-heading\">"...)
			c = appendWords(c, r, 2+r.IntN(4), true)
			c = append(c, "</h2>\n<!-- /wp:heading -->\n\n"...)
		}
		c = append(c, "<!-- wp:paragraph -->\n<p>"...)
		c = appendParagraph(c, r, true)
		c = append(c, "</p>\n<!-- /wp:paragraph -->"...)
		p.ends = append(p.ends, len(c))
	}
	p.content = c
	p.revs = 1 + r.IntN(3)
	p.rev = 0
}

// row appends the row of id: the current post's content up to end.
func (p *posts) row(b []byte, id, end int, status, kind string, parent int) []byte {
	b = append(b, '(')
	b = appendIntComma(b, id)
	b = appendIntComma(b, p.author)
	b = appendQuoted(b, p.date)
	b = append(b, ',')
	b = appendQuoted(b, p.date)
	b = append(b, ',')
	b = appendSQLString(b, p.content[:end])
	b = append(b, ',')
	b = appendSQLString(b, p.title)
	b = append(b, ",'',"...)
	b = appendQuoted(b, status)
	if parent == 0 {
		b = append(b, ",'open','open','','"...)
		b = appendSlug(b, p.title)
	} else {
		b = append(b, ",'closed','closed','','"...)
		b = strconv.AppendInt(b, int64(parent), 10)
		b = append(b, "-revision-v1"...)
	}
	b = append(b, "','','',"...)
	b = appendQuoted(b, p.date)
	b = append(b, ',')
	b = appendQuoted(b, p.date)
	b = append(b, ",'',"...)
	b = appendIntComma(b, parent)
	b = append(b, "'https://shop.test/?p="...)
	b = strconv.AppendInt(b, int64(id), 10)
	b = append(b, "',0,"...)
	b = appendQuoted(b, kind)
	b = append(b, ",'',"...)
	if parent == 0 {
		b = strconv.AppendInt(b, int64(p.r.IntN(6)), 10)
	} else {
		b = append(b, '0')
	}
	return append(b, ')')
}

// appendSlug appends title in lower case, with hyphens for spaces.
func appendSlug(b, title []byte) []byte {
	for _, c := range title {
		switch {
		case c == ' ':
			b = append(b, '-')
		case 'A' <= c && c <= 'Z':
			b = append(b, c+'a'-'A')
		default:
			b = append(b, c)
		}
	}
	return b
}

const postmetaColumns = "  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `post_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `meta_key` varchar(255) DEFAULT NULL,\n" +
	"  `meta_value` longtext,\n" +
	"  PRIMARY KEY (`meta_id`),\n" +
	"  KEY `post_id` (`post_id`),\n" +
	"  KEY `meta_key` (`meta_key`(191))"

var postmetaTable = tableSpec{name: "wp_postmeta", columns: postmetaColumns, weight: 5, source: newPostmeta}

var postmetaKeys = [...]string{"_edit_lock", "_edit_last", "_thumbnail_id", "_acme_store_contact"}

// postmeta gives the rows of wp_postmeta: the keys of postmetaKeys for
// post 1, 5, 9, …
type postmeta struct {
	r   *rand.Rand
	id  int
	val []byte
}

func newPostmeta(r *rand.Rand, _ uint64) rowSource { return &postmeta{r: r} }

func (m *postmeta) next(b []byte) []byte {
	m.id++
	post := (m.id-1)/len(postmetaKeys)*4 + 1
	key := postmetaKeys[(m.id-1)%len(postmetaKeys)]
	v := m.val[:0]
	switch key {
	case "_edit_lock":
		v = strconv.AppendInt(v, int64(1600000000+m.r.IntN(200000000)), 10)
		v = append(v, ":1"...)
	case "_edit_last":
		v = append(v, '1')
	case "_thumbnail_id":
		v = strconv.AppendInt(v, int64(post+1), 10)
	default:
		v = append(v, "Store contact: "...)
		v = appendPhone(v, m.r)
		v = append(v, ", open since "...)
		v = appendDate(v, m.r)
	}
	m.val = v
	b = append(b, '(')
	b = appendIntComma(b, m.id)
	b = appendIntComma(b, post)
	b = appendQuoted(b, key)
	b = append(b, ',')
	b = appendSQLString(b, v)
	return append(b, ')')
}

const commentsColumns = "  `comment_ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `comment_post_ID` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `comment_author` tinytext NOT NULL,\n" +
	"  `comment_author_email` varchar(100) NOT NULL DEFAULT '',\n" +
	"  `comment_author_url` varchar(200) NOT NULL DEFAULT '',\n" +
	"  `comment_author_IP` varchar(100) NOT NULL DEFAULT '',\n" +
	"  `comment_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
	"  `comment_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
	"  `comment_content` text NOT NULL,\n" +
	"  `comment_karma` int NOT NULL DEFAULT '0',\n" +
	"  `comment_approved` varchar(20) NOT NULL DEFAULT '1',\n" +
	"  `comment_agent` varchar(255) NOT NULL DEFAULT '',\n" +
	"  `comment_type` varchar(20) NOT NULL DEFAULT 'comment',\n" +
	"  `comment_parent` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  PRIMARY KEY (`comment_ID`),\n" +
	"  KEY `comment_post_ID` (`comment_post_ID`),\n" +
	"  KEY `comment_author_email` (`comment_author_email`(10))"

var commentsTable = tableSpec{name: "wp_comments", columns: commentsColumns, weight: 10, source: newComments}

// comments gives the rows of wp_comments: half by users, half by guests,
// some with a phone number in their text.
type comments struct {
	r    *rand.Rand
	seed uint64
	id   int
	text []byte
}

func newComments(r *rand.Rand, seed uint64) rowSource { return &comments{r: r, seed: seed} }

func (c *comments) next(b []byte) []byte {
	c.id++
	r := c.r
	user := 0
	var first, last string
	if r.IntN(2) == 0 {
		user = 1 + r.IntN(1+c.id/3)
		first, last = person(c.seed, user)
	} else {
		first, last = firstNames[r.IntN(len(firstNames))], lastNames[r.IntN(len(lastNames))]
	}
	b = append(b, '(')
	b = appendIntComma(b, c.id)
	b = appendIntComma(b, 1+4*r.IntN(1+c.id/4))
	b = append(b, '\'')
	b = append(b, first...)
	b = append(b, ' ')
	b = append(b, last...)
	b = append(b, "','"...)
	if user > 0 {
		b = appendUserEmail(b, c.seed, user)
	} else {
		b = appendGuestEmail(b, r, first, last)
	}
	b = append(b, "','',"...)
	b = append(b, '\'')
	b = appendIP(b, r)
	b = append(b, "','"...)
	date := len(b)
	b = appendDateTime(b, r)
	b = append(b, "','"...)
	b = append(b, b[date:date+19]...)
	b = append(b, "',"...)
	t := appendDateSentence(c.text[:0], r)
	for range r.IntN(3) {
		t = append(t, ' ')
		t = appendSentence(t, r)
	}
	if r.IntN(10) == 0 {
		t = append(t, " You can reach me at "...)
		t = appendPhone(t, r)
		t = append(t, '.')
	}
	c.text = t
	b = appendSQLString(b, t)
	b = append(b, ",0,'1',"...)
	b = appendQuoted(b, userAgents[r.IntN(len(userAgents))])
	b = append(b, ",'comment',0,"...)
	b = strconv.AppendInt(b, int64(user), 10)
	return append(b, ')')
}

const formEntriesColumns = "  `id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `form_id` int NOT NULL,\n" +
	"  `entry` longtext NOT NULL,\n" +
	"  `ip` varchar(45) NOT NULL DEFAULT '',\n" +
	"  `created_at` datetime NOT NULL,\n" +
	"  PRIMARY KEY (`id`),\n" +
	"  KEY `form_id` (`form_id`)"

var formEntriesTable = tableSpec{name: "wp_acme_form_entries", columns: formEntriesColumns, weight: 20, source: newFormEntries}

// formEntries gives the rows of a contact form plugin's table: each
// entry a name, an email, a phone number, a date, and a message of two
// paragraphs, as text or as JSON keyed by field ID.
type formEntries struct {
	r     *rand.Rand
	id    int
	entry []byte
}

func newFormEntries(r *rand.Rand, _ uint64) rowSource { return &formEntries{r: r} }

// appendMessage appends the message of a form entry: two paragraphs.
func appendMessage(b []byte, r *rand.Rand) []byte {
	b = appendParagraph(b, r, false)
	b = append(b, ' ')
	return appendParagraph(b, r, false)
}

func (f *formEntries) next(b []byte) []byte {
	f.id++
	r := f.r
	first, last := firstNames[r.IntN(len(firstNames))], lastNames[r.IntN(len(lastNames))]
	e := f.entry[:0]
	if r.IntN(2) == 0 {
		e = append(e, "Name: "...)
		e = append(e, first...)
		e = append(e, ' ')
		e = append(e, last...)
		e = append(e, "\nEmail: "...)
		e = appendGuestEmail(e, r, first, last)
		e = append(e, "\nPhone: "...)
		e = appendPhone(e, r)
		e = append(e, "\nPreferred date: "...)
		e = appendDate(e, r)
		e = append(e, "\nMessage: "...)
		e = appendMessage(e, r)
	} else {
		e = append(e, `{"1":"`...)
		e = append(e, first...)
		e = append(e, ' ')
		e = append(e, last...)
		e = append(e, `","2":"`...)
		e = appendGuestEmail(e, r, first, last)
		e = append(e, `","3":"`...)
		e = appendPhone(e, r)
		e = append(e, `","4":"`...)
		e = appendDate(e, r)
		e = append(e, `","5":"`...)
		e = appendMessage(e, r)
		e = append(e, `"}`...)
	}
	f.entry = e
	b = append(b, '(')
	b = appendIntComma(b, f.id)
	b = appendIntComma(b, 1+r.IntN(5))
	b = appendSQLString(b, e)
	b = append(b, ",'"...)
	b = appendIP(b, r)
	b = append(b, "','"...)
	b = appendDateTime(b, r)
	return append(b, "')"...)
}
