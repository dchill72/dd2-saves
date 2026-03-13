package backup

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"
)

// Metadata is stored alongside each tar.gz as a .yaml file.
type Metadata struct {
	Timestamp     time.Time `yaml:"timestamp"`
	CharacterName string    `yaml:"character_name"`
	Filename      string    `yaml:"filename"`
}

// Backup pairs a Metadata value with the paths of its two files on disk.
type Backup struct {
	Meta     Metadata
	YamlPath string
	TarPath  string
}

// Dir returns the directory where backups are stored (~/.config/dd2-saves).
func Dir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config/dd2-saves")
}

// List returns all valid backups sorted newest-first.
func List() ([]Backup, error) {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var backups []Backup
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		yamlPath := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(yamlPath)
		if err != nil {
			continue
		}
		var meta Metadata
		if err := yaml.Unmarshal(data, &meta); err != nil {
			continue
		}
		backups = append(backups, Backup{
			Meta:     meta,
			YamlPath: yamlPath,
			TarPath:  filepath.Join(dir, meta.Filename),
		})
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].Meta.Timestamp.After(backups[j].Meta.Timestamp)
	})
	return backups, nil
}

// Create compresses the contents of savePath into a new tar.gz backup.
func Create(savePath, characterName string) (*Backup, error) {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	ts := time.Now()
	safe := sanitize(characterName)
	filename := fmt.Sprintf("%s-%s.tar.gz", ts.Format("20060102-150405"), safe)
	tarPath := filepath.Join(dir, filename)

	if err := compress(savePath, tarPath); err != nil {
		return nil, fmt.Errorf("compress: %w", err)
	}

	meta := Metadata{
		Timestamp:     ts,
		CharacterName: characterName,
		Filename:      filename,
	}

	yamlName := strings.TrimSuffix(filename, ".tar.gz") + ".yaml"
	yamlPath := filepath.Join(dir, yamlName)

	data, _ := yaml.Marshal(meta)
	if err := os.WriteFile(yamlPath, data, 0o644); err != nil {
		os.Remove(tarPath)
		return nil, fmt.Errorf("write yaml: %w", err)
	}

	return &Backup{Meta: meta, YamlPath: yamlPath, TarPath: tarPath}, nil
}

// Restore extracts the tar.gz from b into savePath, overwriting existing files.
func Restore(b *Backup, savePath string) error {
	return extract(b.TarPath, savePath)
}

// Delete removes both the tar.gz and yaml files for b.
func Delete(b *Backup) error {
	if err := os.Remove(b.TarPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Remove(b.YamlPath)
}

// sanitize converts a character name into a filesystem-safe string.
func sanitize(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			sb.WriteRune(r)
		case unicode.IsSpace(r):
			sb.WriteRune('_')
		}
	}
	if sb.Len() == 0 {
		return "unnamed"
	}
	return sb.String()
}

func compress(srcDir, destFile string) error {
	f, err := os.Create(destFile)
	if err != nil {
		return err
	}
	defer f.Close()

	gw := gzip.NewWriter(f)
	defer gw.Close()

	tw := tar.NewWriter(gw)
	defer tw.Close()

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			return err
		}
		hdr := &tar.Header{
			Name:    e.Name(),
			Size:    fi.Size(),
			Mode:    int64(fi.Mode()),
			ModTime: fi.ModTime(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		file, err := os.Open(filepath.Join(srcDir, e.Name()))
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, file)
		file.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func extract(tarFile, destDir string) error {
	f, err := os.Open(tarFile)
	if err != nil {
		return err
	}
	defer f.Close()

	gr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		// Prevent path traversal attacks.
		if strings.Contains(hdr.Name, "..") || filepath.IsAbs(hdr.Name) {
			continue
		}

		destPath := filepath.Join(destDir, hdr.Name)
		out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, tr)
		out.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}
