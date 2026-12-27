package native

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func writeArchive(pkg, archive string) (err error) {
	if err = os.MkdirAll(filepath.Dir(archive), 0755); err != nil {
		return err
	}
	f, err := os.Create(archive)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}()
	w := zip.NewWriter(f)
	err = filepath.WalkDir(pkg, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(pkg, path)
		if err != nil {
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		h := &zip.FileHeader{Name: filepath.ToSlash(rel), Method: zip.Deflate}
		h.SetModTime(time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC))
		h.SetMode(mode(info))
		out, err := w.CreateHeader(h)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = out.Write(data)
		return err
	})
	closeErr := w.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func validateArchive(path, pkg string, record packageRecord) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if digest(data) != record.Archive {
		return fmt.Errorf("archive checksum mismatch")
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer r.Close()
	if len(r.File) != len(record.Files) {
		return fmt.Errorf("duplicate or missing ZIP member")
	}
	seen := map[string]bool{}
	for _, file := range r.File {
		if !safeName(file.Name) || seen[file.Name] {
			return fmt.Errorf("unsafe ZIP member: %s", file.Name)
		}
		seen[file.Name] = true
		if _, ok := record.Files[file.Name]; !ok {
			return fmt.Errorf("unexpected ZIP member: %s", file.Name)
		}
		if !file.Mode().IsRegular() || (file.Mode().Perm() != 0644 && file.Mode().Perm() != 0755) {
			return fmt.Errorf("unsupported ZIP member mode: %s", file.Name)
		}
		info, err := os.Stat(filepath.Join(pkg, file.Name))
		if err != nil {
			return err
		}
		if file.Mode().Perm() != mode(info) {
			return fmt.Errorf("ZIP mode mismatch: %s", file.Name)
		}
		reader, err := file.Open()
		if err != nil {
			return err
		}
		// Limit decompression to the corresponding regular file's length.
		content, readErr := io.ReadAll(io.LimitReader(reader, info.Size()+1))
		closeErr := reader.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		if digest(content) != record.Files[file.Name] {
			return fmt.Errorf("ZIP content mismatch: %s", file.Name)
		}
	}
	return nil
}
