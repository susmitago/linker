package surgeconf

import (
	"slices"
	"testing"
)

func TestQuotedValuesAndComments(t *testing.T) {
	text := "\ufeff[Proxy]\r\nDemo = http, example.invalid, 8080, password=\"fake,#; // value\" # comment\r\n[Proxy Group]\r\nRemote = select, policy-path=https://example.invalid/list#fragment // comment\r\n[URL Rewrite]\r\n^https://example.invalid/ - reject\r\n"
	entries, err := Parse(text)
	if err != nil || len(entries) != 3 || !LooksLike(text) {
		t.Fatal("sections, BOM or CRLF were not recognized")
	}
	fields, err := Fields(entries[0].Value)
	if err != nil || len(fields) != 4 || Value(fields[3][len("password="):]) != "fake,#; // value" {
		t.Fatal("quoted delimiters were treated as comments or fields")
	}
	if entries[1].Value != "select, policy-path=https://example.invalid/list#fragment" {
		t.Fatal("URL fragment was treated as a comment")
	}
	if _, err := Fields(`http, host, 80, password="unfinished`); err == nil {
		t.Fatal("unterminated quote accepted")
	}
}

func TestApostrophesInNames(t *testing.T) {
	text := "[Proxy]\nDad's phone = http, example.invalid, 8080, username=O'Brien, password='a, b' # comment\n[Proxy Group]\nAll = select, Dad's phone, Kids' tablet, 小明's, DIRECT // comment\n[Rule]\nDOMAIN,example.invalid,Dad's phone // comment\n"
	entries, err := Parse(text)
	if err != nil || len(entries) != 3 {
		t.Fatalf("got %d entries, error %v", len(entries), err)
	}
	want := [][]string{
		{"http", "example.invalid", "8080", "username=O'Brien", "password='a, b'"},
		{"select", "Dad's phone", "Kids' tablet", "小明's", "DIRECT"},
		{"DOMAIN", "example.invalid", "Dad's phone"},
	}
	for i, e := range entries {
		fields, err := Fields(e.Value)
		if err != nil || !slices.Equal(fields, want[i]) {
			t.Errorf("line %d: got %q, error %v; want %q", e.Line, fields, err, want[i])
		}
	}
	if entries[0].Key != "Dad's phone" {
		t.Errorf("name is %q", entries[0].Key)
	}
}
