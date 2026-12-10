// Command mkicon draws the PC Closer app icon and writes every format:
//
//	go run ./tools/mkicon
//
// The icon is a rounded square with a diagonal turquoise-to-blue gradient and
// a white power symbol. It writes packaging/icons/pc-closer.{png,ico,icns}
// and the in-app logo assets/app-icon.png. Run it from the repository root.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

const masterSize = 1024

var (
	gradientStart = color.NRGBA{R: 34, G: 211, B: 238, A: 255} // #22d3ee
	gradientEnd   = color.NRGBA{R: 37, G: 99, B: 235, A: 255}  // #2563eb
)

func main() {
	master := drawIcon(masterSize)
	icons := filepath.Join("packaging", "icons")
	check(os.MkdirAll(icons, 0o755))
	check(writePNG(filepath.Join(icons, "pc-closer.png"), master))
	check(writeICO(filepath.Join(icons, "pc-closer.ico"), master, []int{16, 20, 24, 32, 40, 48, 64, 128, 256}))
	check(writeICNS(filepath.Join(icons, "pc-closer.icns"), master))
	check(writePNG(filepath.Join("assets", "app-icon.png"), resize(master, 256)))
	fmt.Println("wrote packaging/icons and assets/app-icon.png")
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// drawIcon renders the badge at size × size pixels.
func drawIcon(size int) *image.NRGBA {
	s := float32(size)
	margin := s * 0.06 // a small transparent margin, as desktop icons usually have
	side := s - 2*margin
	radius := side * 0.32

	// Badge: gradient clipped to a rounded square.
	badge := vector.NewRasterizer(size, size)
	roundedRect(badge, margin, margin, side, side, radius)
	mask := image.NewAlpha(image.Rect(0, 0, size, size))
	badge.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})

	icon := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			a := mask.AlphaAt(x, y).A
			if a == 0 {
				continue
			}
			t := float64(x+y) / float64(2*(size-1))
			c := mix(gradientStart, gradientEnd, t)
			c.A = a
			icon.SetNRGBA(x, y, c)
		}
	}

	// Power symbol on the design's 24-unit grid; 24 units span 13/22 of the
	// badge and are centred on it.
	unit := side * (13.0 / 22.0) / 24
	origin := margin + (side-24*unit)/2
	at := func(x, y float64) (float32, float32) {
		return origin + float32(x)*unit, origin + float32(y)*unit
	}
	half := 1.3 // half of the 2.6-unit stroke
	glyph := vector.NewRasterizer(size, size)

	// Arc through (7,6) and (17,6) with radius 7.75, centre below the chord,
	// drawn around the bottom, with round caps.
	r := 7.75
	cx, cy := 12.0, 6+math.Sqrt(r*r-25)
	start := math.Atan2(6-cy, 17-cx)
	end := math.Atan2(6-cy, 7-cx)
	if end < start {
		end += 2 * math.Pi
	}
	const steps = 256
	for i := 0; i <= steps; i++ { // outer edge
		a := start + (end-start)*float64(i)/steps
		x, y := at(cx+(r+half)*math.Cos(a), cy+(r+half)*math.Sin(a))
		if i == 0 {
			glyph.MoveTo(x, y)
		} else {
			glyph.LineTo(x, y)
		}
	}
	for i := steps; i >= 0; i-- { // inner edge, back
		a := start + (end-start)*float64(i)/steps
		x, y := at(cx+(r-half)*math.Cos(a), cy+(r-half)*math.Sin(a))
		glyph.LineTo(x, y)
	}
	glyph.ClosePath()
	for _, a := range []float64{start, end} {
		x, y := at(cx+r*math.Cos(a), cy+r*math.Sin(a))
		circle(glyph, x, y, float32(half)*unit)
	}
	// Vertical line from (12,4) to (12,12) with round caps.
	x0, y0 := at(12-half, 4)
	x1, y1 := at(12+half, 12)
	rect(glyph, x0, y0, x1, y1)
	for _, y := range []float64{4, 12} {
		x, py := at(12, y)
		circle(glyph, x, py, float32(half)*unit)
	}
	glyphMask := image.NewAlpha(image.Rect(0, 0, size, size))
	glyph.Draw(glyphMask, glyphMask.Bounds(), image.Opaque, image.Point{})

	// Paint the symbol white over the badge.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			a := glyphMask.AlphaAt(x, y).A
			if a == 0 {
				continue
			}
			c := icon.NRGBAAt(x, y)
			k := float64(a) / 255
			c.R = uint8(math.Round(float64(c.R)*(1-k) + 255*k))
			c.G = uint8(math.Round(float64(c.G)*(1-k) + 255*k))
			c.B = uint8(math.Round(float64(c.B)*(1-k) + 255*k))
			icon.SetNRGBA(x, y, c)
		}
	}
	return icon
}

func mix(a, b color.NRGBA, t float64) color.NRGBA {
	m := func(p, q uint8) uint8 { return uint8(math.Round(float64(p) + (float64(q)-float64(p))*t)) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: 255}
}

// The shapes below are all wound clockwise, so overlapping parts merge.

func roundedRect(z *vector.Rasterizer, x, y, w, h, r float32) {
	const k = 0.5523 // control-point factor for a quarter circle
	z.MoveTo(x+r, y)
	z.LineTo(x+w-r, y)
	z.CubeTo(x+w-r+k*r, y, x+w, y+r-k*r, x+w, y+r)
	z.LineTo(x+w, y+h-r)
	z.CubeTo(x+w, y+h-r+k*r, x+w-r+k*r, y+h, x+w-r, y+h)
	z.LineTo(x+r, y+h)
	z.CubeTo(x+r-k*r, y+h, x, y+h-r+k*r, x, y+h-r)
	z.LineTo(x, y+r)
	z.CubeTo(x, y+r-k*r, x+r-k*r, y, x+r, y)
	z.ClosePath()
}

func rect(z *vector.Rasterizer, x0, y0, x1, y1 float32) {
	z.MoveTo(x0, y0)
	z.LineTo(x1, y0)
	z.LineTo(x1, y1)
	z.LineTo(x0, y1)
	z.ClosePath()
}

func circle(z *vector.Rasterizer, cx, cy, r float32) {
	roundedRect(z, cx-r, cy-r, 2*r, 2*r, r)
}

func resize(src image.Image, size int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	return dst
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	check(png.Encode(&buf, img))
	return buf.Bytes()
}

func writePNG(path string, img image.Image) error {
	return os.WriteFile(path, encodePNG(img), 0o644)
}

// writeICO stores PNG images of each size in a Windows icon file.
func writeICO(path string, master image.Image, sizes []int) error {
	var header, body bytes.Buffer
	binary.Write(&header, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for _, size := range sizes {
		data := encodePNG(resize(master, size))
		dim := uint8(size)
		if size >= 256 {
			dim = 0 // 0 means 256
		}
		header.Write([]byte{dim, dim, 0, 0})
		binary.Write(&header, binary.LittleEndian, [2]uint16{1, 32})
		binary.Write(&header, binary.LittleEndian, [2]uint32{uint32(len(data)), uint32(offset)})
		body.Write(data)
		offset += len(data)
	}
	return os.WriteFile(path, append(header.Bytes(), body.Bytes()...), 0o644)
}

// writeICNS stores PNG images in a macOS icon file, normal and Retina sizes.
func writeICNS(path string, master image.Image) error {
	entries := []struct {
		kind string
		size int
	}{
		{"ic11", 32}, {"ic12", 64}, {"ic07", 128}, {"ic13", 256},
		{"ic08", 256}, {"ic14", 512}, {"ic09", 512}, {"ic10", 1024},
	}
	var body bytes.Buffer
	for _, e := range entries {
		data := encodePNG(resize(master, e.size))
		body.WriteString(e.kind)
		binary.Write(&body, binary.BigEndian, uint32(8+len(data)))
		body.Write(data)
	}
	var file bytes.Buffer
	file.WriteString("icns")
	binary.Write(&file, binary.BigEndian, uint32(8+body.Len()))
	file.Write(body.Bytes())
	return os.WriteFile(path, file.Bytes(), 0o644)
}
