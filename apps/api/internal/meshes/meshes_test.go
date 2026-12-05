package meshes

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// binarySTL builds a minimal valid binary STL with one triangle.
func binarySTL() []byte {
	buf := make([]byte, 84+50)
	binary.LittleEndian.PutUint32(buf[80:84], 1)
	return buf
}

const asciiSTL = `solid cube
  facet normal 0 0 -1
    outer loop
      vertex 0 0 0
      vertex 1 0 0
      vertex 0 1 0
    endloop
  endfacet
endsolid cube
`

func TestSniffAcceptsRealFormats(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want Format
	}{
		{"model.stl", binarySTL(), FormatSTL},
		{"model.STL", []byte(asciiSTL), FormatSTL},
		{"model.ply", []byte("ply\nformat ascii 1.0\nend_header\n"), FormatPLY},
		{"model.obj", []byte("v 0 0 0\nv 1 0 0\nf 1 2 3\n"), FormatOBJ},
	}
	for _, tc := range cases {
		format, err := Sniff(tc.name, tc.data)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if format != tc.want {
			t.Fatalf("%s: format = %q, want %q", tc.name, format, tc.want)
		}
	}
}

func TestSniffRejectsMismatchAndGarbage(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"model.obj", binarySTL()},                  // binary bytes labelled obj
		{"model.stl", []byte("this is not a mesh")}, // text labelled stl
		{"model.txt", []byte("hello")},              // unsupported extension
		{"model.stl", nil},                          // empty file
	}
	for _, tc := range cases {
		if _, err := Sniff(tc.name, tc.data); err == nil {
			t.Fatalf("%s: expected rejection", tc.name)
		}
	}
}

func TestStoragePathStaysInsideDataDir(t *testing.T) {
	path, err := StoragePath("/data/meshinspect", "6ba7b810-9dad-11d1-80b4-00c04fd430c8", FormatSTL)
	if err != nil {
		t.Fatalf("storage path: %v", err)
	}
	if filepath.Dir(path) != filepath.Join("/data/meshinspect", "meshes", "6ba7b810-9dad-11d1-80b4-00c04fd430c8") {
		t.Fatalf("unexpected path %q", path)
	}
	if !strings.HasSuffix(path, "source.stl") {
		t.Fatalf("path %q does not end in source.stl", path)
	}
}

func TestStoragePathRejectsTraversal(t *testing.T) {
	for _, bad := range []string{"../etc", "a/b", "", "not-a-uuid"} {
		if _, err := StoragePath("/data", bad, FormatSTL); err == nil {
			t.Fatalf("accepted mesh id %q", bad)
		}
	}
}

func TestSaveWritesFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "nested", "source.stl")
	if err := Save(dir, target, bytes.NewReader([]byte("payload"))); err != nil {
		t.Fatalf("save: %v", err)
	}
	stored, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(stored) != "payload" {
		t.Fatalf("stored %q", stored)
	}
}

func TestSaveRejectsSecondWriteToSamePath(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "source.stl")
	if err := Save(dir, target, bytes.NewReader([]byte("one"))); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := Save(dir, target, bytes.NewReader([]byte("two"))); err == nil {
		t.Fatal("second save overwrote an existing mesh file")
	}
}
