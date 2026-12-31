// Package users holds the rules for the users table of WordPress.
package users

import (
	"regexp"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/replace"
)

type rule func(r *replace.Replacer, value string, limit int) (string, error)

// The ten columns of the table, in small letters. A nil rule keeps the
// column as it is.
var rules = map[string]rule{
	"id":                  nil,
	"user_login":          (*replace.Replacer).Email, // reads a login without @ as words
	"user_pass":           empty,
	"user_nicename":       (*replace.Replacer).Words,
	"user_email":          (*replace.Replacer).Email,
	"user_url":            (*replace.Replacer).URL,
	"user_registered":     nil,
	"user_activation_key": empty,
	"user_status":         nil,
	"display_name":        displayName,
}

var email = regexp.MustCompile(`^[^\s@]+@[^\s@]+$`)

// displayName reads a name that is an email as a whole like a login, because
// WordPress uses the login when a user gives no name. In Rose @ Paris, the
// sign stays between two words.
func displayName(r *replace.Replacer, value string, limit int) (string, error) {
	if email.MatchString(value) {
		return r.Email(value, limit)
	}
	return r.Words(value, limit)
}

func empty(*replace.Replacer, string, int) (string, error) { return "", nil }

// Rules returns the rules for one run. A table is a users table when it has
// all ten columns, with any name. It can have more columns, and these stay.
func Rules(r *replace.Replacer) dump.Rules {
	return func(columns []dump.Column) []dump.Change {
		changes := make([]dump.Change, len(columns))
		found := map[string]bool{}
		for i, column := range columns {
			name := strings.ToLower(column.Name)
			change, ok := rules[name]
			if !ok {
				continue
			}
			found[name] = true
			if change != nil {
				changes[i] = func(value string) (string, error) { return change(r, value, column.Length) }
			}
		}
		if len(found) < len(rules) {
			return nil
		}
		return changes
	}
}
