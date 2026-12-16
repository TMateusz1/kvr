package store

import (
	"net/url"
	"testing"
)

func TestSQLiteDSN(t *testing.T) {
	q := url.Values{"_txlock": {"immediate"}}
	cases := []struct {
		name    string
		slashed string
		want    string
	}{
		{
			name:    "unix path with spaces and hash",
			slashed: "/tmp/Google Drive/słówka #1.db",
			want:    "file:///tmp/Google%20Drive/s%C5%82%C3%B3wka%20%231.db?_txlock=immediate",
		},
		{
			name:    "windows drive path",
			slashed: "C:/Users/me/Google Drive/słówka #1.db",
			want:    "file:///C:/Users/me/Google%20Drive/s%C5%82%C3%B3wka%20%231.db?_txlock=immediate",
		},
		{
			name:    "windows unc path",
			slashed: "//fileserver/share/kvr/flashcards.db",
			want:    "file://fileserver/share/kvr/flashcards.db?_txlock=immediate",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sqliteDSN(tc.slashed, q); got != tc.want {
				t.Errorf("sqliteDSN(%q) = %q, want %q", tc.slashed, got, tc.want)
			}
		})
	}
}
