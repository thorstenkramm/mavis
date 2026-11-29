package web

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path"
	"strings"

	_ "golang.org/x/image/webp"
)

// Bound startup allocations separately from the compressed file size.
const maxIconPixels = 8 << 20

func siteIconContentType(name string, data []byte) string {
	typ := http.DetectContentType(data)
	switch typ {
	case "image/png", "image/jpeg", "image/gif":
		if validRaster(data, maxIconPixels) {
			return typ
		}
	case "image/webp":
		if validWebP(data) {
			return typ
		}
	case "image/x-icon":
		if validICO(data) {
			return typ
		}
	default:
		if strings.EqualFold(path.Ext(name), ".svg") && validSVG(data) {
			return "image/svg+xml"
		}
	}
	return ""
}

func validRaster(data []byte, budget int) bool {
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Height <= 0 || c.Width <= 0 || c.Width > budget/c.Height {
		return false
	}
	_, _, err = image.Decode(bytes.NewReader(data))
	return err == nil
}

// Parse through EOF: a matching tag inside another document, a truncated root,
// and a second root element are not standalone SVG images.
func validSVG(data []byte) bool {
	d := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	seen, depth := false, 0
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return seen && depth == 0
		}
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				if seen || t.Name.Local != "svg" || t.Name.Space != "http://www.w3.org/2000/svg" {
					return false
				}
				seen = true
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(t)) != 0 {
				return false
			}
		}
	}
}

// ICO directory entries point to either a PNG or a Windows icon bitmap. For
// bitmaps, verify that the header, palette, pixel rows and mask fit the entry.
func validICO(data []byte) bool {
	if len(data) < 6 || string(data[:4]) != "\x00\x00\x01\x00" {
		return false
	}
	le := binary.LittleEndian
	count := int(le.Uint16(data[4:]))
	end := 6 + 16*count
	if count == 0 || end > len(data) {
		return false
	}
	budget := maxIconPixels
	for i := 6; i < end; i += 16 {
		e := data[i : i+16]
		w, h := int(e[0]), int(e[1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		budget -= w * h
		off, size := uint64(le.Uint32(e[12:])), uint64(le.Uint32(e[8:]))
		if budget < 0 || off < uint64(end) || off+size > uint64(len(data)) {
			return false
		}
		body := data[off : off+size]
		if bytes.HasPrefix(body, []byte("\x89PNG\r\n\x1a\n")) {
			c, _, err := image.DecodeConfig(bytes.NewReader(body))
			if err != nil || c.Width != w || c.Height != h || !validRaster(body, w*h) {
				return false
			}
		} else if !validIconBitmap(body, w, h) {
			return false
		}
	}
	return true
}

func validIconBitmap(body []byte, w, h int) bool {
	if len(body) < 40 {
		return false
	}
	le := binary.LittleEndian
	header := uint64(le.Uint32(body))
	if header < 40 || header > uint64(len(body)) || le.Uint32(body[4:]) != uint32(w) || le.Uint32(body[8:]) != uint32(2*h) || le.Uint16(body[12:]) != 1 {
		return false
	}
	bits := int(le.Uint16(body[14:]))
	colors := uint64(le.Uint32(body[32:]))
	switch bits {
	case 1, 4, 8:
		if colors == 0 {
			colors = 1 << bits
		}
		if colors > 1<<bits {
			return false
		}
	case 16, 24, 32:
	default:
		return false
	}
	compression := le.Uint32(body[16:])
	if compression == 3 && (bits == 16 || bits == 32) {
		if header == 40 {
			header += 12
		}
	} else if compression != 0 {
		return false
	}
	required := header + 4*colors + uint64(((w*bits+31)/32)*4*h)
	if bits != 32 {
		required += uint64(((w + 31) / 32) * 4 * h)
	}
	return required <= uint64(len(body))
}

// The Go WebP decoder handles still images. For animated WebP, validate the
// canvas and decode each ANMF image as a standalone frame within one budget.
func validWebP(data []byte) bool {
	le := binary.LittleEndian
	if len(data) < 12 || uint64(le.Uint32(data[4:8]))+8 != uint64(len(data)) {
		return false
	}
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Height <= 0 || c.Width <= 0 || c.Width > maxIconPixels/c.Height {
		return false
	}
	if len(data) < 30 || string(data[12:16]) != "VP8X" || data[20]&2 == 0 {
		return validRaster(data, maxIconPixels)
	}
	budget, animation, frames := maxIconPixels, false, 0
	for chunks := data[12:]; len(chunks) > 0; {
		if len(chunks) < 8 {
			return false
		}
		size := uint64(le.Uint32(chunks[4:8]))
		next := 8 + size + (size & 1)
		if next > uint64(len(chunks)) {
			return false
		}
		body := chunks[8 : 8+size]
		switch string(chunks[:4]) {
		case "ANIM":
			if animation || len(body) != 6 {
				return false
			}
			animation = true
		case "ANMF":
			if !animation || len(body) < 24 {
				return false
			}
			w, h := 1+uint24(body[6:]), 1+uint24(body[9:])
			if w > budget/h || 2*uint24(body)+w > c.Width || 2*uint24(body[3:])+h > c.Height {
				return false
			}
			// Preserve the frame dimensions for ALPH followed by VP8.
			frame := append([]byte(nil), data[:30]...)
			frame[20] = 0
			if string(body[16:20]) == "ALPH" {
				frame[20] = 16
			}
			copy(frame[24:30], body[6:12])
			frame = append(frame, body[16:]...)
			le.PutUint32(frame[4:], uint32(len(frame)-8))
			if !validRaster(frame, w*h) {
				return false
			}
			budget -= w * h
			frames++
		}
		chunks = chunks[next:]
	}
	return frames > 0
}

func uint24(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }
