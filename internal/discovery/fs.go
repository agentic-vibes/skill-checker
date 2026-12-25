package discovery

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/agentic-vibes/skill-checker/internal/config"
)

var ErrUnsafe = errors.New("unsafe path")
var ErrLimit = errors.New("scan limit reached")

type Budget struct{ Entries, Reads, Bytes int }
type Tree struct {
	*os.Root
	Config config.Config
	*Budget
}

func (t Tree) StatLocal(p string) (os.FileInfo, error) {
	if !config.Local(p) {
		return nil, ErrUnsafe
	}
	var info os.FileInfo
	part := "."
	for _, s := range strings.Split(filepath.ToSlash(p), "/") {
		if strings.HasPrefix(strings.ToLower(s), ".env") {
			return nil, ErrUnsafe
		}
		part = filepath.Join(part, s)
		v, e := t.Lstat(part)
		if e != nil {
			return nil, e
		}
		if v.Mode()&os.ModeSymlink != 0 || !v.IsDir() && !v.Mode().IsRegular() {
			return nil, ErrUnsafe
		}
		info = v
	}
	return info, nil
}

func (t Tree) Read(p string) (string, error) {
	info, e := t.StatLocal(p)
	if e != nil {
		return "", e
	}
	max := t.Config.Limits.Bytes
	if t.Reads >= t.Config.Limits.Files || info.Size() > int64(max) || t.Bytes+int(info.Size()) > 128<<20 {
		return "", ErrLimit
	}
	t.Reads++
	f, e := t.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if e != nil {
		return "", e
	}
	if len(b) > max || !utf8.Valid(b) {
		return "", ErrLimit
	}
	t.Bytes += len(b)
	return string(b), nil
}

func (t Tree) EntriesAt(dir string, depth int) ([]os.DirEntry, error) {
	if t.Entries > t.Config.Limits.Files || depth > t.Config.Limits.Depth {
		return nil, ErrLimit
	}
	if _, e := t.StatLocal(dir); e != nil {
		return nil, e
	}
	f, e := t.Open(dir)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	list, e := f.ReadDir(t.Config.Limits.Files - t.Entries + 1)
	if e != nil && e != io.EOF {
		return nil, e
	}
	t.Entries += len(list)
	if t.Entries > t.Config.Limits.Files {
		return nil, ErrLimit
	}
	slices.SortFunc(list, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return list, nil
}

func (t Tree) Discover(dir string, depth int, single bool, skill func(string, []os.DirEntry), unsafe func(string), missing func(string, []os.DirEntry)) error {
	list, e := t.EntriesAt(dir, depth)
	if e != nil {
		return e
	}
	found := ""
	for _, v := range list {
		if strings.EqualFold(v.Name(), "SKILL.md") {
			found = v.Name()
			if found == "SKILL.md" {
				break
			}
		}
	}
	if found != "" {
		skill(filepath.Join(dir, found), list)
		return nil
	}
	if single {
		skill(filepath.Join(dir, "SKILL.md"), list)
		return nil
	}
	missing(dir, list)
	for _, v := range list {
		p := filepath.Join(dir, v.Name())
		if t.Config.Skip(filepath.ToSlash(p)) || strings.HasPrefix(strings.ToLower(v.Name()), ".env") {
			continue
		}
		if v.Type()&os.ModeSymlink != 0 {
			unsafe(p)
			continue
		}
		if v.IsDir() {
			if e = t.Discover(p, depth+1, false, skill, unsafe, missing); e != nil {
				return e
			}
		}
	}
	return nil
}
