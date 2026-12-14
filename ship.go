package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Enumerate every kind of public file explicitly. Never archive the checkout,
// the source data, or an old export lying in dist.
var publicPath = regexp.MustCompile(`^(index\.html|bible\.js|type\.(css|js)|fonts/(literata|inter)-(OFL\.txt|(latin|greek|cyrillic)(-ext)?\.woff2)|bible/(index\.html|reader\.(css|js)|books\.json)|catalog\.json|links\.json|saints/[0-9]{2}\.json|reader\.json|days/[0-9]{2}-[0-9]{2}/index\.html|months/[0-9]{4}-[0-9]{2}\.json|icons/[a-zA-Z0-9_-]+\.webp|bible/[A-Z0-9]+-[0-9]+\.json)$`)

func isPublicAsset(name string) bool {
	return publicPath.MatchString(name) || slices.Contains(appAssets, name)
}

func (s site) publish() error {
	if len(s) > 1000 {
		fmt.Fprintf(os.Stderr, "Warning: %d files exceeds the Pages drag-and-drop limit. Use Wrangler or select fewer years.\n", len(s))
	}
	var names []string
	for name, data := range s {
		if !isPublicAsset(name) || len(data) == 0 || len(data) > 25<<20 {
			return fmt.Errorf("invalid Pages asset %s (%d bytes)", name, len(data))
		}
		names = append(names, name)
	}
	slices.Sort(names)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, name := range names {
		w, err := z.Create(name)
		if err != nil {
			return err
		}
		if _, err = w.Write(s[name]); err != nil {
			return err
		}
	}
	if err := z.Close(); err != nil {
		return err
	}
	// Remove obsolete generated assets when the requested year range shrinks.
	if err := os.MkdirAll("dist", 0755); err != nil {
		return err
	}
	if err := fs.WalkDir(os.DirFS("dist"), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("unexpected symlink in dist: %s", name)
		}
		if !d.IsDir() && (isPublicAsset(name) || name == "serif.woff2") && s[name] == nil {
			return os.Remove("dist/" + name)
		}
		return nil
	}); err != nil {
		return err
	}
	for _, name := range names {
		if err := os.MkdirAll("dist/"+path.Dir(name), 0755); err != nil {
			return err
		}
		if err := os.WriteFile("dist/"+name, s[name], 0644); err != nil {
			return err
		}
	}
	return os.WriteFile("cloudflare.zip", buf.Bytes(), 0644)
}

func verifyFiles(z *zip.Reader, disk fs.FS) error {
	names := map[string]bool{}
	for _, f := range z.File {
		if !isPublicAsset(f.Name) || names[f.Name] || f.UncompressedSize64 > 25<<20 {
			return fmt.Errorf("unexpected ZIP entry %s", f.Name)
		}
		names[f.Name] = true
		data, err := fs.ReadFile(disk, f.Name)
		if err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		raw, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return err
		}
		if !bytes.Equal(raw, data) {
			return fmt.Errorf("ZIP differs from dist/%s", f.Name)
		}
	}
	for _, name := range append([]string{"index.html", "bible.js", "reader.json", "catalog.json", "links.json", "bible/index.html", "bible/books.json", "bible/reader.js", "bible/reader.css", "type.js", "type.css", "fonts/inter-OFL.txt", "fonts/literata-OFL.txt"}, appAssets...) {
		if !names[name] {
			return fmt.Errorf("missing %s", name)
		}
	}
	return fs.WalkDir(disk, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && !names[name] {
			return fmt.Errorf("dist/%s missing from ZIP", name)
		}
		return nil
	})
}

func inspect(addr string) error {
	z, err := zip.OpenReader("cloudflare.zip")
	if err != nil {
		return err
	}
	defer z.Close()
	if err := verifyFiles(&z.Reader, os.DirFS("dist")); err != nil {
		return err
	}
	type total struct {
		count           int
		raw, compressed uint64
	}
	totals := map[string]total{}
	for _, f := range z.File {
		section, _, _ := strings.Cut(f.Name, "/")
		t := totals[section]
		t.count++
		t.raw += f.UncompressedSize64
		t.compressed += f.CompressedSize64
		totals[section] = t
	}
	for _, key := range []string{"index.html", "manifest.webmanifest", "sw.js", "app", "bible.js", "type.css", "type.js", "fonts", "catalog.json", "links.json", "reader.json", "saints", "days", "months", "bible", "icons"} {
		t := totals[key]
		fmt.Printf("%-14s %4d files  %9d bytes  %9d compressed\n", key, t.count, t.raw, t.compressed)
	}
	data, err := os.ReadFile("cloudflare.zip")
	if err != nil {
		return err
	}
	fmt.Printf("cloudflare.zip · %d files verified against dist/ · %d bytes\nSHA256 (ZIP) %x\n", len(z.File), len(data), sha256.Sum256(data))
	if addr == "" {
		return nil
	}
	fmt.Printf("Previewing the ZIP at http://%s/  (Ctrl+C to stop)\n", addr)
	files := http.FileServer(http.FS(&z.Reader))
	s := http.Server{Addr: addr, ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		// ZIP entries cannot rewind after MIME sniffing on hosts without a .webmanifest type.
		if r.URL.Path == "/manifest.webmanifest" {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		files.ServeHTTP(w, r)
	})}
	return s.ListenAndServe()
}
