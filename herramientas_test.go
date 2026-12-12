package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlantillasPropias(t *testing.T) {
	m := parsearPlantillas(plantillasEjemplo + "\n@Exterior\nx\n")
	if len(m) != 1 || !strings.Contains(m["Vidrio"], "{ruta}") || !strings.Contains(m["Vidrio"], "---") {
		t.Fatalf("%v", m)
	}
	d := t.TempDir()
	cfg := filepath.Join(d, "a.cfg")
	os.WriteFile(cfg, []byte("[x]\r\n"), 0644)
	os.WriteFile(filepath.Join(d, "Vidrio1.o3d"), []byte("x"), 0644)
	pl := map[string]string{"exterior": "[mesh]\r\n{ruta}\r\n{extra}\r\n---", "Vidrio": m["Vidrio"]}
	op := opciones{Tipo: "exterior", Plantillas: pl, Reglas: []regla{{Nombre: "v", Activa: true, Claves: "vidrio", Tipo: "Vidrio", Donde: "lugar", Extra: "[matl]\r\nV.bmp\r\n0"}}}
	if _, err := agregarA(cfg, op, anclaFinal, []string{filepath.Join(d, "Vidrio1.o3d")}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(cfg)
	if !strings.Contains(string(b), "-1 -1 -1 -1") || !strings.Contains(string(b), "V.bmp") {
		t.Fatalf("no usó la plantilla:\n%s", b)
	}
}

func TestRenombrarYHistorial(t *testing.T) {
	historial = nil
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "Bus"), 0755)
	os.WriteFile(filepath.Join(d, "Bus", "A.o3d"), []byte("x"), 0644)
	cfg := filepath.Join(d, "a.cfg")
	os.WriteFile(cfg, []byte("[mesh]\r\nBus\\A.o3d\r\n\r\n[illumination_interior]\r\n-1 -1 -1 -1\r\n"), 0644)
	n, err := renombrarMalla(cfg, "bus\\a.o3d", "Bus\\B", true, anclaFinal)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	b, _ := os.ReadFile(cfg)
	if !strings.Contains(string(b), "Bus\\B.o3d\r\n") || !existe(filepath.Join(d, "Bus", "B.o3d")) || existe(filepath.Join(d, "Bus", "A.o3d")) {
		t.Fatalf("no renombró bien:\n%s", b)
	}
	if len(listarHistorial()) != 1 {
		t.Fatal("historial")
	}
	if _, err := deshacerHasta(historial[0].id, false); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(cfg)
	if !strings.Contains(string(b), "Bus\\A.o3d") {
		t.Fatal("no deshizo")
	}
}

func TestRespaldo(t *testing.T) {
	d := t.TempDir()
	m := filepath.Join(d, "Bus", "model")
	os.MkdirAll(filepath.Join(m, "sub"), 0755)
	os.WriteFile(filepath.Join(m, "a.cfg"), []byte("uno"), 0644)
	os.WriteFile(filepath.Join(m, "sub", "x.o3d"), []byte("dos"), 0644)
	z, err := crearRespaldo(m, filepath.Join(d, "R"))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(m, "a.cfg"), []byte("CAMBIADO"), 0644)
	os.Remove(filepath.Join(m, "sub", "x.o3d"))
	n, err := restaurarRespaldo(z, m)
	b, _ := os.ReadFile(filepath.Join(m, "a.cfg"))
	if err != nil || n != 2 || string(b) != "uno" || !existe(filepath.Join(m, "sub", "x.o3d")) {
		t.Fatal(n, err, string(b))
	}
}
