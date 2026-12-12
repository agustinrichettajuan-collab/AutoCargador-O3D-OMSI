package main

// Revisión de la estructura del cfg: errores de carga, bloques incompletos, índices de [matl], etc.

import (
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type resumenO3D struct {
	Triangulos int
	Materiales []string // textura de cada material (puede ser "")
}

// Solo entiende la versión 7 (OMSI 2). ok=false si no puede leerlo.
func leerResumenO3D(path string) (r resumenO3D, ok bool, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return r, false, err
	}
	if len(b) < 13 || b[0] != 0x84 || b[1] != 0x19 {
		return r, false, fmt.Errorf("no es un .o3d válido (cabecera incorrecta)")
	}
	if b[2] != 7 {
		return r, false, nil
	}
	largo := b[3]&1 == 1
	if binary.LittleEndian.Uint32(b[4:8]) != 0xFFFFFFFF {
		return r, false, nil // encriptado
	}
	p := 8
	corto := func() error { return fmt.Errorf("el .o3d está cortado o dañado") }
	if b[p] != 0x17 || p+5 > len(b) {
		return r, false, corto()
	}
	nv := int(binary.LittleEndian.Uint32(b[p+1:]))
	p += 5 + nv*32
	if p+5 > len(b) || b[p] != 0x49 {
		return r, false, corto()
	}
	nt := int(binary.LittleEndian.Uint32(b[p+1:]))
	tam := 8
	if largo {
		tam = 14
	}
	p += 5 + nt*tam
	if p+3 > len(b) || b[p] != 0x26 {
		return r, false, corto()
	}
	nm := int(binary.LittleEndian.Uint16(b[p+1:]))
	p += 3
	r.Triangulos = nt
	for i := 0; i < nm; i++ {
		p += 44
		if p >= len(b) {
			return r, false, corto()
		}
		l := int(b[p])
		if p+1+l > len(b) {
			return r, false, corto()
		}
		r.Materiales = append(r.Materiales, deANSI(b[p+1:p+1+l]))
		p += 1 + l
	}
	return r, true, nil
}

var tagsConIndice = map[string]bool{"[matl]": true, "[matl_envmap]": true, "[matl_item]": true, "[matl_change]": true}

// solo llevan nombre de textura (sin número)
var tagsSoloTextura = map[string]bool{"[matl_nightmap]": true, "[matl_bumpmap]": true, "[matl_lightmap]": true}

// Devuelve secciones de texto listas para el informe.
func revisarEstructura(lineas [][]byte, aRuta func(string) string) (repetidas, bloques, matls, archivos []string) {
	n := len(lineas)
	txt := func(i int) string {
		if i < 0 || i >= n {
			return ""
		}
		return strings.TrimSpace(textoLinea(lineas[i]))
	}
	// posiciones de cada tag de malla
	var inicios []int
	for i, l := range lineas {
		if tagsMalla[tagDe(l)] {
			inicios = append(inicios, i)
		}
	}
	vistas := map[string][]int{}
	cacheO3D := map[string]*resumenO3D{}
	malos := map[string]bool{}
	for k, ini := range inicios {
		fin := n
		if k+1 < len(inicios) {
			fin = inicios[k+1]
		}
		etiqueta := tagDe(lineas[ini])
		rel := txt(ini + 1)
		if rel == "" || strings.HasPrefix(rel, "[") {
			bloques = append(bloques, fmt.Sprintf("línea %d: %s sin ruta de archivo", ini+1, etiqueta))
			continue
		}
		low := strings.ToLower(rel)
		vistas[low] = append(vistas[low], ini+1)

		// archivo .o3d
		var res *resumenO3D
		if existe(aRuta(rel)) {
			if r, ok := cacheO3D[low]; ok {
				res = r
			} else {
				rr, ok, err := leerResumenO3D(aRuta(rel))
				switch {
				case err != nil:
					if !malos[low] {
						archivos = append(archivos, fmt.Sprintf("%s: %v", rel, err))
						malos[low] = true
					}
				case ok:
					res = &rr
					if rr.Triangulos == 0 && !malos[low] {
						archivos = append(archivos, fmt.Sprintf("%s: no tiene triángulos (malla vacía)", rel))
						malos[low] = true
					}
				}
				cacheO3D[low] = res
			}
		}

		// [illumination_interior] solo para [mesh]
		if etiqueta == "[mesh]" {
			hay := false
			for j := ini + 1; j < fin; j++ {
				if tagDe(lineas[j]) == "[illumination_interior]" {
					hay = true
					c := strings.Fields(txt(j + 1))
					okv := len(c) == 4
					for _, v := range c {
						if _, e := strconv.Atoi(v); e != nil {
							okv = false
						}
					}
					if !okv {
						bloques = append(bloques, fmt.Sprintf("línea %d (%s): [illumination_interior] debe tener 4 números y tiene \"%s\"", j+2, rel, txt(j+1)))
					}
					break
				}
			}
			if !hay {
				bloques = append(bloques, fmt.Sprintf("línea %d (%s): falta [illumination_interior]", ini+1, rel))
			}
		}

		// [matl...] dentro del bloque
		usados := map[string]int{}
		for j := ini + 1; j < fin; j++ {
			t := tagDe(lineas[j])
			if tagsSoloTextura[t] {
				if tx := txt(j + 1); tx == "" || strings.HasPrefix(tx, "[") {
					matls = append(matls, fmt.Sprintf("línea %d (%s): %s sin nombre de textura", j+1, rel, t))
				}
				continue
			}
			if !tagsConIndice[t] {
				continue
			}
			tex, idxTxt := txt(j+1), txt(j+2)
			if tex == "" || strings.HasPrefix(tex, "[") {
				matls = append(matls, fmt.Sprintf("línea %d (%s): %s sin nombre de textura", j+1, rel, t))
				continue
			}
			idx, err := strconv.Atoi(idxTxt)
			if err != nil {
				matls = append(matls, fmt.Sprintf("línea %d (%s): %s %s -> falta el número de material (leí \"%s\")", j+1, rel, t, tex, idxTxt))
				continue
			}
			if res != nil && (idx < 0 || idx >= len(res.Materiales)) {
				matls = append(matls, fmt.Sprintf("línea %d (%s): %s usa el material %d pero el .o3d solo tiene %d (0 a %d)", j+1, rel, t, idx, len(res.Materiales), len(res.Materiales)-1))
			}
			if t == "[matl_change]" {
				if v := txt(j + 3); v == "" || strings.HasPrefix(v, "[") {
					matls = append(matls, fmt.Sprintf("línea %d (%s): [matl_change] %s -> falta el nombre de la variable en la 4ª línea", j+1, rel, tex))
				}
			}
			clave := fmt.Sprintf("%s#%d", t, idx)
			if prev, ok := usados[clave]; ok && (t == "[matl]" || t == "[matl_envmap]") {
				matls = append(matls, fmt.Sprintf("línea %d (%s): %s repetido para el material %d (ya estaba en la línea %d)", j+1, rel, t, idx, prev))
			} else {
				usados[clave] = j + 1
			}
		}
	}
	for low, ls := range vistas {
		if len(ls) > 1 {
			var s []string
			for _, l := range ls {
				s = append(s, strconv.Itoa(l))
			}
			repetidas = append(repetidas, fmt.Sprintf("%s   (líneas %s)", low, strings.Join(s, ", ")))
		}
	}
	// corchetes mal cerrados
	for i, l := range lineas {
		t := strings.TrimSpace(textoLinea(l))
		if strings.HasPrefix(t, "[") && !strings.HasSuffix(t, "]") {
			bloques = append(bloques, fmt.Sprintf("línea %d: etiqueta mal escrita \"%s\"", i+1, t))
		}
	}
	return
}
