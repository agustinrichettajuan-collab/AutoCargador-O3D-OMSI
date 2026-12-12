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
