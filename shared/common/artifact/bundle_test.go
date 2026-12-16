package artifact

import (
	"archive/tar"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func tarOf(t *testing.T, write func(tw *tar.Writer)) []byte {
	t.Helper()
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	write(tw)
	_ = tw.Close()
	return b.Bytes()
}

func TestReadTarReadsWhatWriteTarWrote(t *testing.T) {
	t.Parallel()
	in := []File{{Path: "index.md", Data: []byte("# Plan\n")}, {Path: "img/a.png", Data: []byte{0, 1, 2}}}
	var b bytes.Buffer
	if err := WriteTar(&b, in); err != nil {
		t.Fatal(err)
	}
	out, err := ReadTar(&b)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0].Path != "img/a.png" || string(out[1].Data) != "# Plan\n" {
		t.Errorf("ReadTar = %+v", out)
	}
}

func TestReadTarRefusesWhatIsNotAPlainFolder(t *testing.T) {
	t.Parallel()
	file := func(name string, body string) func(tw *tar.Writer) {
		return func(tw *tar.Writer) {
			_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
			_, _ = tw.Write([]byte(body))
		}
	}
	cases := map[string][]byte{
		"escape": tarOf(t, file("../x", "a")),
		"hidden": tarOf(t, file(".env", "a")),
		"symlink": tarOf(t, func(tw *tar.Writer) {
			_ = tw.WriteHeader(&tar.Header{Name: "l", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink})
		}),
		"dir": tarOf(t, func(tw *tar.Writer) { _ = tw.WriteHeader(&tar.Header{Name: "d/", Typeflag: tar.TypeDir}) }),
		"twice": tarOf(t, func(tw *tar.Writer) {
			file("a.md", "x")(tw)
			file("a.md", "y")(tw)
		}),
		"empty":     tarOf(t, func(*tar.Writer) {}),
		"not tar":   []byte("hello, this is not a tar stream at all, it is just text that goes on and on"),
		"truncated": tarOf(t, file("a.md", strings.Repeat("x", 4096)))[:700],
	}
	for name, body := range cases {
		if _, err := ReadTar(bytes.NewReader(body)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestReadTarRefusesTooManyOrTooLarge(t *testing.T) {
	t.Parallel()
	many := make([]File, MaxFiles+1)
	for i := range many {
		many[i] = File{Path: fmt.Sprintf("f%03d.txt", i), Data: []byte("x")}
	}
	var b bytes.Buffer
	_ = WriteTar(&b, many)
	if _, err := ReadTar(&b); err == nil || !strings.Contains(err.Error(), "files") {
		t.Errorf("%d files: %v", len(many), err)
	}
	b.Reset()
	_ = WriteTar(&b, []File{{Path: "big.bin", Data: make([]byte, MaxBytes+1)}})
	if _, err := ReadTar(&b); err == nil {
		t.Error("a file over the limit was accepted")
	}
}

func TestFindSecretNamesTheFileAndLineNeverTheValue(t *testing.T) {
	t.Parallel()
	value := "supersecretvalue-123"
	files := []File{
		{Path: "index.md", Data: []byte("# Plan\n")},
		{Path: "data.csv", Data: []byte("a,b\nkey," + value + "\n")},
	}
	s := FindSecret(files, [][]byte{[]byte(value), []byte("short")})
	if s == nil || s.Path != "data.csv" || s.Line != 2 {
		t.Fatalf("FindSecret = %+v", s)
	}
	if strings.Contains(s.Error(), value) {
		t.Errorf("the error shows the value: %s", s.Error())
	}
	shaped := []File{{Path: "a.md", Data: []byte("one\ntwo\nghp_" + strings.Repeat("a", 24))}}
	if s := FindSecret(shaped, nil); s == nil || s.Line != 3 {
		t.Errorf("a token shape: %+v", s)
	}
	if s := FindSecret([]File{{Path: "keys/credentials.json", Data: []byte("{}")}}, nil); s == nil || s.Line != 0 {
		t.Errorf("a secret's file name: %+v", s)
	}
	if s := FindSecret([]File{{Path: "a.md", Data: []byte("short is fine")}}, [][]byte{[]byte("short")}); s != nil {
		t.Errorf("a value under 8 bytes matched: %+v", s)
	}
}
