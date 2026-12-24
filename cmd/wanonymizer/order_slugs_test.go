package main

import (
	"fmt"
	"strings"
	"testing"
)

// slugRow is a row of wp_posts of a type with a slug, which its guid
// holds too.
func slugRow(id int, typ, slug string) string {
	row := postRow(id, "''", "'Kcnry title'")
	row = strings.Replace(row, fmt.Sprintf("'kcnry-post-%d'", id), sqlStr(slug), 1)
	row = strings.Replace(row, fmt.Sprintf("?p=%d", id), typ+"/"+slug+"/", 1)
	return strings.Replace(row, "'post'", sqlStr(typ), 1)
}

// Q-018.AC-03: the slug of an order, a refund, or a subscription with the
// date and time of WooCommerce stays in post_name and in the guid, with
// each suffix that WordPress adds and with the translated word of a site
// in another language, and so does its copy in post meta, a plugin table,
// and a serialized and a JSON value. The report counts nothing.
func TestAnonymizeKeepsOrderSlugsWithTheirDateAndTime(t *testing.T) {
	const slug = "order-apr-01-2018-0844-pm"
	in := stopHeader + postsDDL + insert("wp_posts",
		slugRow(1, "shop_order", slug),
		slugRow(2, "shop_order", "order-may-01-2018-0844-am"),
		slugRow(3, "shop_order", slug+"-2"),
		slugRow(4, "shop_order", slug+"__trashed"),
		slugRow(5, "shop_order", "ordine-apr-01-2018-0844-pm"),
		slugRow(6, "shop_order_refund", "refund-apr-01-2018-0844-pm"),
		slugRow(7, "shop_subscription", "subscription-apr-01-2018-0844-pm")) +
		metaDDL("wp_postmeta", "meta_id", "post_id") +
		insert("wp_postmeta", "(1,4,'_wp_desired_post_slug','"+slug+"')", "(2,1,'acme_slug','"+slug+"')") +
		ddl("wp_acme_log", []string{"`id` int NOT NULL", "`slug` varchar(200) NOT NULL", "`data` longtext NOT NULL", "`doc` longtext NOT NULL"}) +
		insert("wp_acme_log", "(1,'"+slug+"',"+sqlStr(phpArr([]phpElem{{"slug", phpStr(slug)}}))+","+sqlStr(`{"slug":"`+slug+`"}`)+")")
	r, rep, _ := anonymizeDump(t, in)
	tables := []string{"wp_posts", "wp_postmeta", "wp_acme_log"}
	assertRowsKept(t, in, r.stdout, tables...)
	assertNothingSwept(t, rep, tables...)
}
