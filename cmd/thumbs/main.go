// Command thumbs generates resized copies of the location cards so the page
// doesn't ship 1200px PNGs to display them at 80-400px. The source PNGs in
// web/static/images/location-cards are left untouched; output is gitignored
// and must be generated before `go build` because static/ is embedded.
//
// The cards are fully opaque, so they are written as JPEG (much smaller than
// PNG for painted art). Images are only regenerated when the source is newer than the output.
package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

const (
	srcDir = "web/static/images/location-cards"
	outDir = "web/static/images/location-thumbs"
)

// Widths are 2x the largest CSS size they're used at, for high-DPI screens.
var sizes = map[string]int{
	"sm": 300, // .location-card.small (150px) and .tiny (80px)
	"md": 800, // .location-card (400px)
}

func main() {
	srcs, err := filepath.Glob(filepath.Join(srcDir, "*.png"))
	if err != nil {
		log.Fatal(err)
	}
	if len(srcs) == 0 {
		log.Fatalf("no PNGs found in %s (run from repo root)", srcDir)
	}

	generated := 0
	for name, width := range sizes {
		dir := filepath.Join(outDir, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
		for _, src := range srcs {
			dst := filepath.Join(dir, strings.TrimSuffix(filepath.Base(src), ".png")+".jpg")
			if upToDate(src, dst) {
				continue
			}
			if err := resize(src, dst, width); err != nil {
				log.Fatalf("%s: %v", src, err)
			}
			generated++
		}
	}
	if generated > 0 {
		fmt.Printf("thumbs: generated %d images in %s\n", generated, outDir)
	}
}

func upToDate(src, dst string) bool {
	s, err := os.Stat(src)
	if err != nil {
		return false
	}
	d, err := os.Stat(dst)
	if err != nil {
		return false
	}
	return !d.ModTime().Before(s.ModTime())
}

func resize(src, dst string, width int) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return err
	}

	b := img.Bounds()
	if b.Dx() <= width {
		width = b.Dx()
	}
	height := b.Dy() * width / b.Dx()
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Src, nil)

	// Write to a temp file and rename, so an interrupted run can't leave a
	// truncated file that looks up to date.
	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := jpeg.Encode(tmp, out, &jpeg.Options{Quality: 85}); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}
