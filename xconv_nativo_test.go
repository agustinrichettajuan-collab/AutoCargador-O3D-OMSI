package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const xPrueba = `xof 0303txt 0032
template Header { <3D82AB43-62DA-11CF-AB39-0020AF71E433> WORD major; }
Material Mat1 {
 1.0;0.5;0.25;1.0;;
 8.0;
 0.9;0.9;0.9;;
 0.0;0.0;0.0;;
 TextureFilename { "C:\\x\\texture\\Ottaviano\\Pintura.bmp"; }
}
Frame Root {
 FrameTransformMatrix { 1,0,0,0, 0,1,0,0, 0,0,1,0, 0,0,0,1;; }
 Mesh Cubo {
  4;
  0.0;0.0;0.0;,
  1.0;0.0;0.0;,
  1.0;1.0;0.0;,
  0.0;1.0;0.0;;
  2;
  3;0,1,2;,
  3;0,2,3;;
  MeshNormals {
   1;
   0.0;0.0;-1.0;;
   2;
   3;0,0,0;,
   3;0,0,0;;
  }
  MeshTextureCoords {
   4;
   0.0;1.0;,
   1.0;1.0;,
   1.0;0.0;,
   0.0;0.0;;
  }
  MeshMaterialList {
   1;
   2;
   0,0;;
   {Mat1}
  }
 }
}
`

func TestConvertirNativo(t *testing.T) {
	d := t.TempDir()
	x := filepath.Join(d, "t.x")
	os.WriteFile(x, []byte(xPrueba), 0644)
	o3d, _, err := convertirNativo(x, filepath.Join(d, "t.o3d"), opcionesNativo{Op: [8]bool{4: true, 6: true}})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(o3d)
	if b[0] != 0x84 || b[1] != 0x19 || b[2] != 7 || b[3] != 0 {
		t.Fatalf("cabecera %v", b[:4])
	}
	if binary.LittleEndian.Uint32(b[4:8]) != 0xFFFFFFFF || b[8] != 0x17 {
		t.Fatal("clave/vertices")
	}
	nv := binary.LittleEndian.Uint32(b[9:13])
	if nv != 4 {
		t.Fatalf("vertices %d", nv)
	}
	p := 13 + int(nv)*32
	if b[p] != 0x49 {
		t.Fatal("falta 0x49")
	}
	nt := binary.LittleEndian.Uint32(b[p+1:])
	if nt != 2 {
		t.Fatalf("tri %d", nt)
	}
	p += 5 + int(nt)*8
	if b[p] != 0x26 || binary.LittleEndian.Uint16(b[p+1:]) != 1 {
		t.Fatal("materiales")
	}
	p += 3 + 44
	l := int(b[p])
	if string(b[p+1:p+1+l]) != "Ottaviano\\Pintura.bmp" {
		t.Fatalf("textura %q", b[p+1:p+1+l])
	}
	if p+1+l != len(b) {
		t.Fatal("bytes sobrantes")
	}
	// tercer vértice: pos (1,1,0), uv (1,0)
	v := 13 + 2*32
	if math.Float32frombits(binary.LittleEndian.Uint32(b[v+4:])) != 1 {
		t.Fatal("pos y")
	}
	// Z arriba: se intercambian y/z e invierte el sentido
	o2, _, err := convertirNativo(x, filepath.Join(d, "z.o3d"), opcionesNativo{Op: [8]bool{3: true, 4: true, 6: true}})
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(o2)
	if math.Float32frombits(binary.LittleEndian.Uint32(b2[v+8:])) != 1 {
		t.Fatal("zUp: z no recibió y")
	}
	q := 13 + 4*32 + 5
	if binary.LittleEndian.Uint16(b2[q+2:]) != 2 || binary.LittleEndian.Uint16(b2[q+4:]) != 1 {
		t.Fatal("zUp: no invirtió caras")
	}
}

func TestXBinarioRechazado(t *testing.T) {
	_, err := leerX([]byte("xof 0303bin 0032 abc"))
	if err == nil {
		t.Fatal("debía fallar")
	}
}

func TestSeparadosConEne(t *testing.T) {
	d := t.TempDir()
	x := filepath.Join(d, "Ottaviano.x")
	datos := []byte(strings.Replace(xPrueba, "Frame Root", "Frame Ca\xf1os", 1)) // ñ en cp1252
	os.WriteFile(x, datos, 0644)
	o3d, _, err := convertirNativo(x, filepath.Join(d, "Ottaviano.o3d"), opcionesNativo{Op: [8]bool{1: true, 4: true, 6: true}})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(o3d) != "Ottaviano_Caños.o3d" {
		t.Fatalf("nombre %q", filepath.Base(o3d))
	}
	if _, err := os.Stat(o3d); err != nil {
		t.Fatal(err)
	}
}
