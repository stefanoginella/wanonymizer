package main

import (
	"bytes"
	"crypto/md5" //nolint:gosec // G501: Action Scheduler's own digest of long args, no secret
	"encoding/hex"
	"strconv"
	"testing"
)

// extAction is a scheduled action that a test adds to the extensions
// fixture (M-007): its ID, its hook, and its args as JSON. Args over 191
// characters sit in extended_args with their MD5 in args, as Action
// Scheduler stores them.
type extAction struct {
	id   int
	hook string
	args string
}

// row returns the action as a row of the fixture's
// wp_actionscheduler_actions INSERT.
func (a extAction) row() string {
	args, ext := sqlStr(a.args), "NULL"
	if len(a.args) > 191 {
		sum := md5.Sum([]byte(a.args)) //nolint:gosec // G401: the digest Action Scheduler keeps
		args, ext = "'"+hex.EncodeToString(sum[:])+"'", sqlStr(a.args)
	}
	return "(" + strconv.Itoa(a.id) + "," + sqlStr(a.hook) + ",'pending','2026-12-01 09:05:00','2026-12-01 09:05:00',10," +
		args + `,'O:28:\"ActionScheduler_NullSchedule\":0:{}',0,0,'0000-00-00 00:00:00','0000-00-00 00:00:00',0,` + ext + ")"
}

// extWithActions returns the extensions fixture with the actions added
// after its last scheduled action, action 8.
func extWithActions(t *testing.T, actions ...extAction) []byte {
	t.Helper()
	in := readTestdata(t, extFixture+".sql")
	start := bytes.Index(in, []byte("INSERT INTO `wp_actionscheduler_actions` VALUES "))
	if start < 0 {
		t.Fatal("the fixture has no wp_actionscheduler_actions INSERT")
	}
	end := start + bytes.Index(in[start:], []byte(");\n")) + 1
	var rows bytes.Buffer
	for _, a := range actions {
		rows.WriteString("," + a.row())
	}
	return append(append(append([]byte(nil), in[:end]...), rows.Bytes()...), in[end:]...)
}
