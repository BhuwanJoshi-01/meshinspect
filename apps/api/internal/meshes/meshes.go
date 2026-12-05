// Package meshes validates uploaded mesh files and places them on disk
// under uuid directories. The user's filename is never used for paths, so
// a crafted name cannot escape the data directory.
package meshes

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Format is a supported mesh file format.
type Format string

// The formats MeshInspect accepts.
const (
	FormatSTL Format = "stl"
	FormatOBJ Format = "obj"
	FormatPLY Format = "ply"
)

// FormatFromExtension maps a lower-case file extension to a format.
func FormatFromExtension(ext string) (Format, bool) {
	switch strings.TrimPrefix(ext, ".") {
	case "stl":
		return FormatSTL, true
	case "obj":
		return FormatOBJ, true
	case "ply":
		return FormatPLY, true
	default:
		return "", false
	}
}

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Sniff identifies the real format of a buffer, independent of the
// filename, so a mislabelled file is rejected instead of stored.
func Sniff(name string, data []byte) (Format, error) {
	ext, ok := FormatFromExtension(strings.ToLower(filepath.Ext(name)))
	if !ok {
		return "", fmt.Errorf("unsupported extension %q: expected .stl, .obj or .ply", filepath.Ext(name))
	}
	if !matchesSniff(ext, data) {
		return "", fmt.Errorf("file content does not look like a %s file", ext)
	}
	return ext, nil
}

func matchesSniff(format Format, data []byte) bool {
	switch format {
	case FormatPLY:
		// PLY starts with the magic line "ply".
		return len(data) > 3 && string(data[:3]) == "ply"
	case FormatOBJ:
		// Text-only format: reject NUL bytes and require a recognisable
		// first directive.
		if len(data) == 0 {
			return false
		}
		if strings.ContainsRune(string(data), 0) {
			return false
		}
		first := strings.ToLower(strings.TrimSpace(string(data[:min(len(data), 256)])))
		for _, directive := range []string{"v ", "vn ", "vt ", "f ", "o ", "g ", "s ", "mtlib", "usemtl", "#"} {
			if strings.HasPrefix(first, directive) {
				return true
			}
		}
		return false
	case FormatSTL:
		return isBinarySTL(data) || isASCIISTL(data)
	default:
		return false
	}
}

// isBinarySTL checks the header-declared triangle count against the file
// size: 84-byte header plus 50 bytes per triangle.
func isBinarySTL(data []byte) bool {
	if len(data) < 84 {
		return false
	}
	count := uint32(data[80]) | uint32(data[81])<<8 | uint32(data[82])<<16 | uint32(data[83])<<24
	return int64(84)+int64(count)*50 == int64(len(data))
}

// isASCIISTL accepts text files that open with "solid" and contain facets.
// Binary STL files can also start with "solid", which is why the binary
// check runs first.
func isASCIISTL(data []byte) bool {
	if len(data) < 20 || !strings.HasPrefix(strings.ToLower(string(data[:5])), "solid") {
		return false
	}
	lower := strings.ToLower(string(data))
	return strings.Contains(lower, "facet normal") && strings.Contains(lower, "endloop")
}

// Checksum returns the hex sha256 of the data.
func Checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// StoragePath returns the path a mesh with this id and format is stored
// under, and refuses anything that is not a bare uuid or that would escape
// the data directory.
func StoragePath(dataDir, meshID string, format Format) (string, error) {
	if !uuidPattern.MatchString(meshID) {
		return "", errors.New("invalid mesh id")
	}
	dir := filepath.Clean(filepath.Join(dataDir, "meshes", meshID))
	base := filepath.Clean(filepath.Join(dir, "source."+string(format)))
	cleanRoot := filepath.Clean(dataDir)
	if !strings.HasPrefix(base, cleanRoot+string(filepath.Separator)) {
		return "", errors.New("storage path escapes data directory")
	}
	return base, nil
}

// Save writes data to path under dataDir, creating the directory first.
func Save(dataDir, path string, data io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create storage file: %w", err)
	}
	defer f.Close()
	if _, err := io.Copy(f, data); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write mesh: %w", err)
	}
	return nil
}
