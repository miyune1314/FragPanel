package configfiles

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const MaxFileSize = 1 << 20

type File struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

func Allowed(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".cfg", ".txt", ".json":
		return true
	default:
		return false
	}
}

// Resolve validates a relative path and also rejects symlinks that leave root.
func Resolve(root, relative string) (string, error) {
	if relative == "" || filepath.IsAbs(relative) || filepath.VolumeName(relative) != "" || strings.HasPrefix(relative, "/") || strings.Contains(relative, `\`) {
		return "", errors.New("path must be relative")
	}
	if len(relative) >= 2 && ((relative[0] >= 'a' && relative[0] <= 'z') || (relative[0] >= 'A' && relative[0] <= 'Z')) && relative[1] == ':' {
		return "", errors.New("path must be relative")
	}
	for _, part := range strings.Split(filepath.ToSlash(relative), "/") {
		if part == ".." {
			return "", errors.New("path traversal is not allowed")
		}
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("path traversal is not allowed")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rootReal, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(rootReal, clean)
	if !within(rootReal, candidate) {
		return "", errors.New("path escapes instance directory")
	}
	probe := candidate
	for {
		resolved, resolveErr := filepath.EvalSymlinks(probe)
		if resolveErr == nil {
			if !within(rootReal, resolved) {
				return "", errors.New("path escapes instance directory")
			}
			if probe == candidate {
				return resolved, nil
			}
			break
		}
		if !errors.Is(resolveErr, fs.ErrNotExist) {
			return "", resolveErr
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			return "", resolveErr
		}
		probe = parent
	}
	return candidate, nil
}

func within(root, candidate string) bool {
	rel, err := filepath.Rel(root, candidate)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func List(root string) ([]File, error) {
	base := root
	configDir := filepath.Join(root, "game", "csgo", "cfg")
	if info, err := os.Stat(configDir); err == nil && info.IsDir() {
		base = configDir
	}
	items := make([]File, 0)
	err := filepath.WalkDir(base, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if current == base {
			return nil
		}
		relFromBase, err := filepath.Rel(base, current)
		if err != nil {
			return nil
		}
		if len(strings.Split(filepath.Clean(relFromBase), string(filepath.Separator))) > 6 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !Allowed(entry.Name()) {
			return nil
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, current)
		if err == nil {
			items = append(items, File{Path: filepath.ToSlash(rel), Size: info.Size()})
		}
		if len(items) >= 1000 {
			return filepath.SkipAll
		}
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return items, nil
	}
	return items, err
}

func Read(root, relative string) (string, error) {
	if !Allowed(relative) {
		return "", errors.New("unsupported file extension")
	}
	full, err := Resolve(root, relative)
	if err != nil {
		return "", err
	}
	f, err := os.Open(full)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("not a regular file")
	}
	if info.Size() > MaxFileSize {
		return "", fmt.Errorf("file exceeds %d bytes", MaxFileSize)
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxFileSize {
		return "", fmt.Errorf("file exceeds %d bytes", MaxFileSize)
	}
	return string(data), nil
}

func Write(root, relative, content string) error {
	if !Allowed(relative) {
		return errors.New("unsupported file extension")
	}
	if len(content) > MaxFileSize {
		return fmt.Errorf("file exceeds %d bytes", MaxFileSize)
	}
	full, err := Resolve(root, relative)
	if err != nil {
		return err
	}
	if info, err := os.Lstat(full); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return errors.New("symbolic links are not allowed")
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.WriteFile(full, []byte(content), 0600); err != nil {
		return err
	}
	return nil
}
