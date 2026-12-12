package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRevisarEstructura(t *testing.T) {
	d := t.TempDir()
	model := filepath.Join(d, "Vehicles", "Bus", "model")
	os.MkdirAll(filepath.Join(model, "Bus"), 0755)
	x := filepath.Join(d, "t.x")
	os.WriteFile(x, []byte(xPrueba), 0644)
	if _, _, err := convertirNativo(x, filepath.Join(model, "Bus", "A.o3d"), opcionesNativo{Op: [8]bool{4: true, 6: true}}); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(model, "Bus", "Mala.o3d"), []byte("hola mundo de prueba"), 0644)
	cfg := filepath.Join(model, "Bus.cfg")
	txt := "[mesh]\r\nBus\\A.o3d\r\n\r\n[illumination_interior]\r\n-1 -1 -1\r\n\r\n[matl]\r\nX.bmp\r\n5\r\n[matl]\r\nY.bmp\r\n\r\n[matl_change]\r\nLEL.bmp\r\n0\r\n\r\n[matl_item]\r\nLEL.bmp\r\n9\r\n[matl_nightmap]\r\nLEL.bmp\r\n\r\n---\r\n[mesh]\r\nBus\\a.o3d\r\n[illumination_interior\r\n[mesh]\r\nBus\\Mala.o3d\r\n"
	os.WriteFile(cfg, []byte(txt), 0644)
	inf, _, err := generarInforme(cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"MÁS DE UNA VEZ", "debe tener 4 números", "usa el material 5 pero el .o3d solo tiene 1", "falta el número de material", "falta el nombre de la variable", "usa el material 9", "etiqueta mal escrita", "falta [illumination_interior]", "no es un .o3d válido", "NOMBRES DE TEXTURA SOSPECHOSOS", "10) TEXTURAS"} {
		if !strings.Contains(inf, q) {
			t.Errorf("falta %q en:\n%s", q, inf)
		}
	}
}

func TestRevisionExtra(t *testing.T) {
	d := t.TempDir()
	busDir := filepath.Join(d, "Vehicles", "Bus")
	model := filepath.Join(busDir, "model")
	os.MkdirAll(filepath.Join(model, "Bus"), 0755)
	os.MkdirAll(filepath.Join(busDir, "script"), 0755)
	os.WriteFile(filepath.Join(busDir, "script", "x_varlist.txt"), []byte("2\r\nbar\r\nbaz\r\n"), 0644)
	sinTex := strings.Replace(xPrueba, `TextureFilename { "C:\\x\\texture\\Ottaviano\\Pintura.bmp"; }`, "", 1)
	x := filepath.Join(d, "t.x")
	os.WriteFile(x, []byte(sinTex), 0644)
	if _, _, err := convertirNativo(x, filepath.Join(model, "Bus", "Asiento.o3d"), opcionesNativo{Op: [8]bool{4: true, 6: true}}); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(model, "Bus.cfg")
	os.WriteFile(cfg, []byte("[mesh]\r\nBus\\Asiento.o3d\r\n\r\n[illumination_interior]\r\n-1 -1 -1 -1\r\n\r\n[matl_change]\r\nA.bmp\r\n0\r\nfoo\r\n"), 0644)
	inf, _, err := generarInforme(cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"parece de una pieza INTERIOR", "variable \"foo\"", "Total de triángulos"} {
		if !strings.Contains(inf, q) {
			t.Errorf("falta %q en:\n%s", q, inf)
		}
	}
	// con [matl_change] sobre el material 0, el material sin textura queda cubierto
	if strings.Contains(inf, "no tiene textura") {
		t.Errorf("no debía avisar de material sin textura:\n%s", inf)
	}
}
