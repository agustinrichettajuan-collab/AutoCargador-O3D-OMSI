package main

// Herramientas de texturas: leer/escribir BMP, PNG y JPG, ajustar a potencia de 2 y convertir.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func decodificarBMP(b []byte) (image.Image, error) {
	if len(b) < 54 || b[0] != 'B' || b[1] != 'M' {
		return nil, errors.New("no es un BMP válido")
	}
	le := binary.LittleEndian
	off := int(le.Uint32(b[10:]))
	hdr := int(le.Uint32(b[14:]))
	if hdr < 40 {
		return nil, errors.New("BMP viejo no soportado")
	}
	w, h := int(int32(le.Uint32(b[18:]))), int(int32(le.Uint32(b[22:])))
	bpp := int(le.Uint16(b[28:]))
	comp := le.Uint32(b[30:])
	ncol := int(le.Uint32(b[46:]))
	if comp != 0 && !(comp == 3 && (bpp == 32 || bpp == 16)) {
		return nil, errors.New("BMP comprimido no soportado")
	}
	arriba := false
	if h < 0 {
		h, arriba = -h, true
	}
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 {
		return nil, errors.New("medidas de BMP inválidas")
	}
	if bpp != 8 && bpp != 24 && bpp != 32 {
		return nil, fmt.Errorf("BMP de %d bits no soportado (solo 8, 24 y 32)", bpp)
	}
	var pal []color.NRGBA
	if bpp == 8 {
		if ncol == 0 {
			ncol = 256
		}
		po := 14 + hdr
		for i := 0; i < ncol && po+4*i+3 < len(b); i++ {
			pal = append(pal, color.NRGBA{b[po+4*i+2], b[po+4*i+1], b[po+4*i], 255})
		}
	}
	stride := ((w*bpp + 31) / 32) * 4
	if off+stride*h > len(b) {
		return nil, errors.New("el BMP está cortado")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy := h - 1 - y
		if arriba {
			sy = y
		}
		row := b[off+sy*stride:]
		for x := 0; x < w; x++ {
			switch bpp {
			case 8:
				i := int(row[x])
				c := color.NRGBA{0, 0, 0, 255}
				if i < len(pal) {
					c = pal[i]
				}
				img.SetNRGBA(x, y, c)
			case 24:
				img.SetNRGBA(x, y, color.NRGBA{row[3*x+2], row[3*x+1], row[3*x], 255})
			case 32:
				img.SetNRGBA(x, y, color.NRGBA{row[4*x+2], row[4*x+1], row[4*x], row[4*x+3]})
			}
		}
	}
	return img, nil
}

func codificarBMP(img image.Image) []byte {
	r := img.Bounds()
	w, h := r.Dx(), r.Dy()
	opaca := true
	for y := 0; y < h && opaca; y++ {
		for x := 0; x < w; x++ {
			if _, _, _, a := img.At(r.Min.X+x, r.Min.Y+y).RGBA(); a != 0xFFFF {
				opaca = false
				break
			}
		}
	}
	bpp := 24
	if !opaca {
		bpp = 32
	}
	stride := ((w*bpp + 31) / 32) * 4
	var b bytes.Buffer
	le := binary.LittleEndian
	cab := make([]byte, 54)
	cab[0], cab[1] = 'B', 'M'
	le.PutUint32(cab[2:], uint32(54+stride*h))
	le.PutUint32(cab[10:], 54)
	le.PutUint32(cab[14:], 40)
	le.PutUint32(cab[18:], uint32(w))
	le.PutUint32(cab[22:], uint32(h))
	le.PutUint16(cab[26:], 1)
	le.PutUint16(cab[28:], uint16(bpp))
	le.PutUint32(cab[34:], uint32(stride*h))
	b.Write(cab)
	fila := make([]byte, stride)
	for y := h - 1; y >= 0; y-- {
		for i := range fila {
			fila[i] = 0
		}
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(img.At(r.Min.X+x, r.Min.Y+y)).(color.NRGBA)
			if bpp == 24 {
				fila[3*x], fila[3*x+1], fila[3*x+2] = c.B, c.G, c.R
			} else {
				fila[4*x], fila[4*x+1], fila[4*x+2], fila[4*x+3] = c.B, c.G, c.R, c.A
			}
		}
		b.Write(fila)
	}
	return b.Bytes()
}

func leerImagen(p string) (image.Image, string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, "", err
	}
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".bmp":
		img, err := decodificarBMP(b)
		return img, ext, err
	case ".png":
		img, err := png.Decode(bytes.NewReader(b))
		return img, ext, err
	case ".jpg", ".jpeg":
		img, err := jpeg.Decode(bytes.NewReader(b))
		return img, ext, err
	}
	return nil, ext, fmt.Errorf("formato %s no soportado (solo .bmp, .png, .jpg)", ext)
}

func codificarImagen(img image.Image, ext string) ([]byte, error) {
	switch ext {
	case ".bmp":
		return codificarBMP(img), nil
	case ".png":
		var b bytes.Buffer
		err := png.Encode(&b, img)
		return b.Bytes(), err
	case ".jpg", ".jpeg":
		var b bytes.Buffer
		err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95})
		return b.Bytes(), err
	}
	return nil, fmt.Errorf("formato %s no soportado", ext)
}

// potencia de 2 más cercana (en escala logarítmica)
func potencia2Cercana(n int) int {
	if n <= 1 {
		return 1
	}
	return 1 << uint(math.Round(math.Log2(float64(n))))
}

func redimensionar(src image.Image, w, h int) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(h) - 0.5
		y0 := int(math.Floor(fy))
		ty := fy - float64(y0)
		for x := 0; x < w; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(w) - 0.5
			x0 := int(math.Floor(fx))
			tx := fx - float64(x0)
			var acc [4]float64
			for dy := 0; dy <= 1; dy++ {
				for dx := 0; dx <= 1; dx++ {
					px, py := clamp(x0+dx, 0, sw-1), clamp(y0+dy, 0, sh-1)
					c := color.NRGBAModel.Convert(src.At(sb.Min.X+px, sb.Min.Y+py)).(color.NRGBA)
					wt := (1 - math.Abs(float64(dx)-tx)) * (1 - math.Abs(float64(dy)-ty))
					acc[0] += float64(c.R) * wt
					acc[1] += float64(c.G) * wt
					acc[2] += float64(c.B) * wt
					acc[3] += float64(c.A) * wt
				}
			}
			dst.SetNRGBA(x, y, color.NRGBA{uint8(acc[0] + 0.5), uint8(acc[1] + 0.5), uint8(acc[2] + 0.5), uint8(acc[3] + 0.5)})
		}
	}
	return dst
}

func clamp(v, a, b int) int {
	if v < a {
		return a
	}
	if v > b {
		return b
	}
	return v
}

// Ajusta la imagen a potencia de 2 (guardando una copia .orig la primera vez). Devuelve las medidas nuevas.
func ajustarPotencia2(p string) (int, int, error) {
	img, ext, err := leerImagen(p)
	if err != nil {
		return 0, 0, err
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	nw, nh := potencia2Cercana(w), potencia2Cercana(h)
	if nw > 4096 {
		nw = 4096
	}
	if nh > 4096 {
		nh = 4096
	}
	if nw == w && nh == h {
		return w, h, nil
	}
	datos, err := codificarImagen(redimensionar(img, nw, nh), ext)
	if err != nil {
		return 0, 0, err
	}
	if orig, err := os.ReadFile(p); err == nil && !existe(p+".orig") {
		os.WriteFile(p+".orig", orig, 0644)
	}
	if err := os.WriteFile(p, datos, 0644); err != nil {
		return 0, 0, err
	}
	return nw, nh, nil
}

// Convierte a otro formato (junto al original). Devuelve la ruta nueva.
func convertirImagen(p, extDestino string) (string, error) {
	img, _, err := leerImagen(p)
	if err != nil {
		return "", err
	}
	datos, err := codificarImagen(img, extDestino)
	if err != nil {
		return "", err
	}
	dst := strings.TrimSuffix(p, filepath.Ext(p)) + extDestino
	if strings.EqualFold(dst, p) {
		return "", errors.New("ya está en ese formato")
	}
	return dst, os.WriteFile(dst, datos, 0644)
}

// Recorre la carpeta de texturas y ajusta las de medidas malas. Devuelve líneas de informe.
func ajustarTexturasMalas(texDir string) []string {
	var res []string
	filepath.WalkDir(texDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !esImagen(d.Name()) {
			return nil
		}
		w, h, err := medidasImagen(p)
		if err != nil || (esPotencia2(w) && esPotencia2(h)) {
			return nil
		}
		rel, _ := filepath.Rel(texDir, p)
		nw, nh, err := ajustarPotencia2(p)
		if err != nil {
			res = append(res, fmt.Sprintf("%s (%dx%d): no se pudo ajustar: %v", rel, w, h, err))
		} else {
			res = append(res, fmt.Sprintf("%s: %dx%d -> %dx%d (copia del original: .orig)", rel, w, h, nw, nh))
		}
		return nil
	})
	sort.Strings(res)
	return res
}

// ---------- peso estimado en memoria de video ----------
func bytesVideo(p string) int64 {
	if strings.EqualFold(filepath.Ext(p), ".dds") {
		if st, err := os.Stat(p); err == nil {
			return st.Size()
		}
	}
	w, h, err := medidasImagen(p)
	if err != nil {
		return 0
	}
	return int64(w) * int64(h) * 4 * 4 / 3 // 32 bits + mipmaps
}
