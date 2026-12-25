package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfConditionAddress is the address in each condition of gfConditionsJSON
// and gfConditionsPHP.
const gfConditionAddress = "ann.smith@rcnry-mail.it"

// gfConditionPaths are the places of a condition's value by the key of
// their store: Gravity Forms saves the condition under conditionalLogic
// and, as each field of the settings screen, under a second key.
var gfConditionPaths = map[string][]string{
	"notifications": {"5a1/conditionalLogic/rules/0/value", "5a1/notification_conditional_logic_object/rules/0/value"},
	"confirmations": {"5a2/conditionalLogic/rules/0/value", "5a2/confirmation_conditional_logic_object/rules/0/value"},
}

// gfConditionsJSON returns the notifications and the confirmations of a
// form, each with one condition in both of its places.
func gfConditionsJSON() (notifications, confirmations string) {
	const logic = `{"actionType":"show","logicType":"all","rules":[{"fieldId":"3","operator":"is","value":"` + gfConditionAddress + `"}]}`
	return `{"5a1":{"id":"5a1","name":"Kcnry Admin","to":"{admin_email}","conditionalLogic":` + logic +
			`,"notification_conditional_logic":"1","notification_conditional_logic_object":` + logic + `}}`,
		`{"5a2":{"id":"5a2","name":"Kcnry Thanks","type":"message","message":"Thanks","conditionalLogic":` + logic +
			`,"confirmation_conditional_logic":"1","confirmation_conditional_logic_object":` + logic + `}}`
}

// gfConditionsPHP is a PHP-serialized display_meta with the conditions of
// gfConditionsJSON.
func gfConditionsPHP() string {
	logic := phpArr([]phpElem{{"rules", gfPHPList(phpArr([]phpElem{
		{"fieldId", phpStr("3")}, {"operator", phpStr("is")}, {"value", phpStr(gfConditionAddress)}}))}})
	return phpArr([]phpElem{
		{"title", phpStr("Kcnry")},
		{"notifications", phpArr([]phpElem{{"5a1", phpArr([]phpElem{
			{"conditionalLogic", logic}, {"notification_conditional_logic_object", logic}})}})},
		{"confirmations", phpArr([]phpElem{{"5a2", phpArr([]phpElem{
			{"conditionalLogic", logic}, {"confirmation_conditional_logic_object", logic}})}})},
	})
}

// Q-022.AC-01 (Q-022 F-01; risk: personal data stays in the output, P×I
// 9): Gravity Forms saves the condition of a notification and of a
// confirmation in two places, conditionalLogic and a second key of the
// settings screen (notification_conditional_logic_object,
// confirmation_conditional_logic_object). In a default and a --strict
// run, an address in either place of a copy in display_meta gets the
// replacement that it gets in the notifications column, in gf_form_meta
// and in gf_form_revisions, in JSON and in PHP-serialized data.
func TestBothConditionsOfADisplayMetaCopyGetTheReplacementOfTheColumn(t *testing.T) {
	notifications, confirmations := gfConditionsJSON()
	json := `{"title":"Kcnry","fields":[],"notifications":` + notifications + `,"confirmations":` + confirmations + `}`
	php := gfConditionsPHP()
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", "(1," + sqlStr(json) + ",NULL," + sqlStr(confirmations) + "," + sqlStr(notifications) + ")," +
			"(2," + sqlStr(php) + ",NULL,'{}','{}')"},
		{"wp_gf_form_revisions", "(1,1," + sqlStr(json) + ",'2026-12-01 10:00:00'),(2,2," + sqlStr(php) + ",'2026-12-01 10:00:00')"},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta conditions "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			row := wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")
			columns := map[string]map[string]string{"notifications": jsonStrings(t, row[4]), "confirmations": jsonStrings(t, row[3])}
			want := columns["notifications"][gfConditionPaths["notifications"][0]]
			if why := emailIn("", "")(want); why != "" {
				t.Fatalf("the notifications column holds %q: %s", want, why)
			}
			for _, store := range sortedKeys(gfConditionPaths) {
				for _, path := range gfConditionPaths[store] {
					if got := columns[store][path]; got != want {
						t.Errorf("the %s column, %s: %q, want %q", store, path, got, want)
					}
				}
			}
			for _, c := range []struct {
				table string
				col   int
			}{{"wp_gf_form_meta", 1}, {"wp_gf_form_revisions", 2}} {
				phpCopy := map[string]string{}
				phpLeaves(mustPHP(t, c.table+" display_meta", wooRowByID(t, r.stdout, c.table, "2")[c.col]), "", phpCopy)
				copies := map[string]map[string]string{
					"JSON": jsonStrings(t, wooRowByID(t, r.stdout, c.table, "1")[c.col]),
					"PHP":  phpCopy,
				}
				for _, form := range sortedKeys(copies) {
					for _, store := range sortedKeys(gfConditionPaths) {
						for _, path := range gfConditionPaths[store] {
							if got := copies[form][store+"/"+path]; got != want {
								t.Errorf("%s display_meta (%s), %s/%s: %q, want %q as in the column", c.table, form, store, path, got, want)
							}
						}
					}
				}
			}
			assertNoCopiedValue(t, r, raw)
		})
	}
}
