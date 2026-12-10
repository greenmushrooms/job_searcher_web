package handlers

import (
	"reflect"
	"testing"
)

func TestPlaceholders(t *testing.T) {
	cases := []struct {
		body string
		want []string
	}{
		{"I am based in Toronto and [reason for interest in Scotiabank].", []string{"[reason for interest in Scotiabank]"}},
		{"[a] then [b] then [a] again", []string{"[a]", "[b]"}},
		{"No placeholders here.", nil},
		{"Not across lines [open\nclose] nor empty []", nil},
	}
	for _, c := range cases {
		if got := placeholders(c.body); !reflect.DeepEqual(got, c.want) {
			t.Errorf("placeholders(%q) = %q, want %q", c.body, got, c.want)
		}
	}
}
