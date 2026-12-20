package source

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestCratesIndexPath(t *testing.T) {
	for name, want := range map[string]string{
		"a": "1/a", "ab": "2/ab", "abc": "3/a/abc", "Serde": "se/rd/serde", "tokio-util": "to/ki/tokio-util",
	} {
		if got := cratesIndexPath(name); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
}

// cratesIndex serves an index entry for name with the given versions; dl is
// the download template of config.json.
func cratesIndex(t *testing.T, s *server, name, dl string, lines ...map[string]any) {
	var b strings.Builder
	for _, l := range lines {
		l["name"] = name
		j, _ := json.Marshal(l)
		b.Write(j)
		b.WriteByte('\n')
	}
	s.handle("/"+cratesIndexPath(name), []byte(b.String()))
	s.handle("/config.json", []byte(`{"dl": "`+dl+`", "api": "https://crates.io"}`))
}

func TestRefsCrates(t *testing.T) {
	s := newServer(t)
	setVar(t, &CratesIndexURL, s.URL)
	cratesIndex(t, s, "serde", s.URL+"/dl",
		map[string]any{"vers": "1.0.0", "cksum": "x", "yanked": false},
		map[string]any{"vers": "1.0.1", "cksum": "x", "yanked": true},
		map[string]any{"vers": "1.1.0", "cksum": "x", "yanked": false})
	got, err := Refs(Spec{Kind: KindCrates, Name: "serde"}, "")
	if err != nil {
		t.Fatal(err)
	}
	wantRefs(t, got, []Ref{{Name: "1.0.0"}, {Name: "1.1.0"}})
}

func TestFetchCrates(t *testing.T) {
	crate := tarball(t, files(map[string]string{"demo-1.2.0/Cargo.toml": "[package]", "demo-1.2.0/src/lib.rs": "//! demo"}))
	for name, dl := range map[string]string{
		"appended": "/dl",
		"template": "/files/{crate}/{version}.crate",
	} {
		t.Run(name, func(t *testing.T) {
			s := newServer(t)
			setVar(t, &CratesIndexURL, s.URL)
			// The index writes the digest in uppercase; the checksum is lowercase.
			cratesIndex(t, s, "demo", s.URL+dl, map[string]any{"vers": "1.2.0", "cksum": strings.ToUpper(sha256hex(crate)), "yanked": false})
			s.handle("/dl/demo/1.2.0/download", crate)
			s.handle("/files/demo/1.2.0.crate", crate)
			cache := t.TempDir()
			fetch := func() (Fetched, error) {
				return Fetch(Spec{Kind: KindCrates, Name: "demo"}, "1.2.0", "rust", "", cache)
			}
			f, err := fetch()
			if err != nil {
				t.Fatal(err)
			}
			if f.Path != f.Root || read(t, filepath.Join(f.Path, "src/lib.rs")) != "//! demo" {
				t.Errorf("got %+v", f)
			}
			want := "sha256:" + sha256hex(crate)
			wantChecksum(t, f, want)
			before := s.count()
			if f, err = fetch(); err != nil {
				t.Fatal(err)
			}
			if s.count() != before {
				t.Errorf("a cached crate made %d requests", s.count()-before)
			}
			wantChecksum(t, f, want)

			// A cached crate without its checksum is downloaded again.
			archive := map[string]string{"appended": "/dl/demo/1.2.0/download", "template": "/files/demo/1.2.0.crate"}[name]
			redownloadsWithoutTheChecksum(t, s, fetch, want, archive)
			noTemp(t, cache)
		})
	}
}

func TestFetchCratesErrors(t *testing.T) {
	s := newServer(t)
	setVar(t, &CratesIndexURL, s.URL)
	crate := tarball(t, files(map[string]string{"demo-1.0.0/Cargo.toml": ""}))
	bare := tarball(t, files(map[string]string{"bare-1.0.0/src/lib.rs": ""}))
	cratesIndex(t, s, "demo", s.URL+"/dl", map[string]any{"vers": "1.0.0", "cksum": sha256hex([]byte("other"))})
	s.handle("/dl/demo/1.0.0/download", crate)
	cratesIndex(t, s, "bare", s.URL+"/dl", map[string]any{"vers": "1.0.0", "cksum": sha256hex(bare)})
	s.handle("/dl/bare/1.0.0/download", bare)
	cache := t.TempDir()

	_, err := Fetch(Spec{Kind: KindCrates, Name: "demo"}, "1.0.0", "rust", "", cache)
	wantErr(t, err, "crates:demo@1.0.0", "but the registry publishes", "sha256:"+sha256hex([]byte("other")))
	noTemp(t, cache)
	_, err = Fetch(Spec{Kind: KindCrates, Name: "demo"}, "2.0.0", "rust", "", cache)
	wantErr(t, err, "crates:demo@2.0.0", "not found")
	_, err = Fetch(Spec{Kind: KindCrates, Name: "absent"}, "1.0.0", "rust", "", cache)
	wantErr(t, err, "crates:absent", "not found")
	_, err = Fetch(Spec{Kind: KindCrates, Name: "bare"}, "1.0.0", "rust", "", cache)
	wantErr(t, err, "crates:bare@1.0.0", "Cargo.toml")
}
