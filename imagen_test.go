package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestImagenes(t *testing.T) {
	d := t.TempDir()
	img := image.NewNRGBA(image.Rect(0, 0, 300, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 300; x++ {
			img.SetNRGBA(x, y, color.NRGBA{uint8(x), uint8(y), 7, 255})
		}
	}
	p := filepath.Join(d, "a.png")
	f, _ := os.Create(p)
	png.Encode(f, img)
	f.Close()
	if potencia2Cercana(300) != 256 || potencia2Cercana(200) != 256 || potencia2Cercana(1000) != 1024 {
		t.Fatal("potencia2Cercana")
	}
	b, err := convertirImagen(p, ".bmp")
	if err != nil {
		t.Fatal(err)
	}
	w, h, err := medidasImagen(b)
	if err != nil || w != 300 || h != 200 {
		t.Fatal(w, h, err)
	}
	im2, _, err := leerImagen(b)
	if err != nil {
		t.Fatal(err)
	}
	c := color.NRGBAModel.Convert(im2.At(10, 20)).(color.NRGBA)
	if c.R != 10 || c.G != 20 || c.B != 7 {
		t.Fatalf("BMP ida y vuelta: %v", c)
	}
	res := ajustarTexturasMalas(d)
	if len(res) != 2 {
		t.Fatalf("%v", res)
	}
	w, h, _ = medidasImagen(b)
	if w != 256 || h != 256 || !existe(b+".orig") {
		t.Fatal(w, h)
	}
	if len(ajustarTexturasMalas(d)) != 0 {
		t.Fatal("no debía quedar nada por ajustar")
	}
}
