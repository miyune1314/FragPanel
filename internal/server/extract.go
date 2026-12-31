package server

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func archiveTarget(root, name string) (string, bool, error) {
	if name == "" || strings.Contains(name, `\`) || strings.HasPrefix(name, "/") || strings.HasPrefix(name, "//") {
		return "", false, errors.New("archive entry has an unsafe path")
	}
	if len(name) >= 2 && ((name[0] >= 'A' && name[0] <= 'Z') || (name[0] >= 'a' && name[0] <= 'z')) && name[1] == ':' {
		return "", false, errors.New("archive entry has an unsafe path")
	}
	directory := strings.HasSuffix(name, "/")
	trimmed := strings.TrimSuffix(name, "/")
	for _, part := range strings.Split(trimmed, "/") {
		if part == ".." {
			return "", false, errors.New("archive entry escapes extraction directory")
		}
	}
	clean := path.Clean(trimmed)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
		return "", false, errors.New("archive entry escapes extraction directory")
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", false, err
	}
	if err := os.MkdirAll(rootAbs, 0750); err != nil {
		return "", false, err
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return "", false, err
	}
	target := filepath.Join(rootReal, filepath.FromSlash(clean))
	rel, err := filepath.Rel(rootReal, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false, errors.New("archive entry escapes extraction directory")
	}
	return target, directory, nil
}

func ensureSafeParents(root, parent string) error {
	rel, err := filepath.Rel(root, parent)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return errors.New("archive entry escapes extraction directory")
	}
	current := root
	if rel == "." {
		return nil
	}
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(current, 0750); err != nil && !errors.Is(err, os.ErrExist) {
				return err
			}
			info, err = os.Lstat(current)
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return errors.New("archive entry traverses a non-directory or symbolic link")
		}
	}
	return nil
}

func extractFile(root, target string, source io.Reader, sizeLimit *int64, mode os.FileMode) error {
	if err := ensureSafeParents(root, filepath.Dir(target)); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".fragpanel-extract-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	max := *sizeLimit
	written, copyErr := io.Copy(tmp, io.LimitReader(source, max+1))
	if copyErr != nil {
		_ = tmp.Close()
		return copyErr
	}
	if written > max {
		_ = tmp.Close()
		return errors.New("archive expands beyond the allowed size")
	}
	if err := tmp.Chmod(mode.Perm() & 0777); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	info, err := os.Lstat(target)
	if err == nil && info.IsDir() {
		return fmt.Errorf("archive file conflicts with directory %q", target)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	*sizeLimit -= written
	return nil
}

func extractZip(data []byte, root string, maxExpanded int64) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("read zip: %w", err)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(rootAbs, 0750); err != nil {
		return err
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return err
	}
	remaining := maxExpanded
	for _, entry := range reader.File {
		target, isDir, err := archiveTarget(rootReal, entry.Name)
		if err != nil {
			return err
		}
		if entry.Mode()&os.ModeSymlink != 0 || (!isDir && entry.Mode().Type() != 0 && !entry.Mode().IsRegular()) {
			return fmt.Errorf("zip entry %q is not a regular file or directory", entry.Name)
		}
		if isDir {
			if err := ensureSafeParents(rootReal, target); err != nil {
				return err
			}
			continue
		}
		if entry.UncompressedSize64 > uint64(remaining) {
			return errors.New("archive expands beyond the allowed size")
		}
		file, err := entry.Open()
		if err != nil {
			return err
		}
		mode := entry.Mode()
		if mode.Perm() == 0 {
			mode = 0644
		}
		copyErr := extractFile(rootReal, target, file, &remaining, mode)
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func extractTarGzip(data []byte, root string, maxExpanded int64) error {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("read gzip: %w", err)
	}
	defer gz.Close()
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(rootAbs, 0750); err != nil {
		return err
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return err
	}
	remaining := maxExpanded
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar: %w", err)
		}
		target, _, err := archiveTarget(rootReal, header.Name)
		if err != nil {
			return err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := ensureSafeParents(rootReal, target); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if header.Size < 0 || header.Size > remaining {
				return errors.New("archive expands beyond the allowed size")
			}
			if err := extractFile(rootReal, target, tr, &remaining, os.FileMode(header.Mode)); err != nil {
				return err
			}
		default:
			return fmt.Errorf("tar entry %q uses an unsupported file type", header.Name)
		}
	}
}
