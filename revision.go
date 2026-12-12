package main

// Revisión de la estructura del cfg: errores de carga, bloques incompletos, índices de [matl], etc.

import (
	"encoding/binary"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type resumenO3D struct {
	Vertices   int
	Triangulos int
	Materiales []string // textura de cada material (puede ser "")
	Mats       []matO3D
	Min, Max   [3]float32
	CarasOK    float64 // fracción de triángulos cuyo sentido coincide con las normales de los vértices
	TrisPorMat []int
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
	le := binary.LittleEndian
	f32 := func(o int) float32 { return math.Float32frombits(le.Uint32(b[o:])) }
	p := 8
	corto := func() error { return fmt.Errorf("el .o3d está cortado o dañado") }
	if b[p] != 0x17 || p+5 > len(b) {
		return r, false, corto()
	}
	nv := int(le.Uint32(b[p+1:]))
	p += 5
	if nv < 0 || p+nv*32 > len(b) {
		return r, false, corto()
	}
	vini := p
	r.Vertices = nv
	for i := 0; i < nv; i++ {
		for k := 0; k < 3; k++ {
			v := f32(vini + i*32 + 4*k)
			if i == 0 || v < r.Min[k] {
				r.Min[k] = v
			}
			if i == 0 || v > r.Max[k] {
				r.Max[k] = v
			}
		}
	}
	p += nv * 32
	if p+5 > len(b) || b[p] != 0x49 {
		return r, false, corto()
	}
	nt := int(le.Uint32(b[p+1:]))
	tam := 8
	if largo {
		tam = 14
	}
	p += 5
	if nt < 0 || p+nt*tam > len(b) {
		return r, false, corto()
	}
	tini := p
	r.Triangulos = nt
	p += nt * tam
	if p+3 > len(b) || b[p] != 0x26 {
		return r, false, corto()
	}
	nm := int(le.Uint16(b[p+1:]))
	p += 3
	for i := 0; i < nm; i++ {
		if p+45 > len(b) {
			return r, false, corto()
		}
		var m matO3D
		for k := 0; k < 4; k++ {
			m.Dif[k] = f32(p + 4*k)
		}
		for k := 0; k < 3; k++ {
			m.Esp[k] = f32(p + 16 + 4*k)
			m.Emi[k] = f32(p + 28 + 4*k)
		}
		m.Pot = f32(p + 40)
		p += 44
		l := int(b[p])
		if p+1+l > len(b) {
			return r, false, corto()
		}
		m.Tex = deANSI(b[p+1 : p+1+l])
		r.Mats = append(r.Mats, m)
		r.Materiales = append(r.Materiales, m.Tex)
		p += 1 + l
	}
	// coherencia entre el sentido de las caras y las normales
	r.TrisPorMat = make([]int, nm)
	ok2, total := 0, 0
	idx := func(o int) int {
		if largo {
			return int(le.Uint32(b[o:]))
		}
		return int(le.Uint16(b[o:]))
	}
	paso := 1
	if nt > 200000 {
		paso = nt / 200000
	}
	for i := 0; i < nt; i++ {
		o := tini + i*tam
		var mat int
		if largo {
			mat = int(le.Uint16(b[o+12:]))
		} else {
			mat = int(le.Uint16(b[o+6:]))
		}
		if mat >= 0 && mat < nm {
			r.TrisPorMat[mat]++
		}
		if i%paso != 0 {
			continue
		}
		var ia, ib, ic int
		if largo {
			ia, ib, ic = idx(o), idx(o+4), idx(o+8)
		} else {
			ia, ib, ic = idx(o), idx(o+2), idx(o+4)
		}
		if ia >= nv || ib >= nv || ic >= nv {
			continue
		}
		pos := func(i int) [3]float64 {
			q := vini + i*32
			return [3]float64{float64(f32(q)), float64(f32(q + 4)), float64(f32(q + 8))}
		}
		A, B, C := pos(ia), pos(ib), pos(ic)
		u := [3]float64{B[0] - A[0], B[1] - A[1], B[2] - A[2]}
		v := [3]float64{C[0] - A[0], C[1] - A[1], C[2] - A[2]}
		cx := [3]float64{u[1]*v[2] - u[2]*v[1], u[2]*v[0] - u[0]*v[2], u[0]*v[1] - u[1]*v[0]}
		q := vini + ia*32 + 12
		na := [3]float64{float64(f32(q)), float64(f32(q + 4)), float64(f32(q + 8))}
		d := -(cx[0]*na[0] + cx[1]*na[1] + cx[2]*na[2]) // DirectX: sentido horario hacia afuera
		if d == 0 {
			continue
		}
		total++
		if d > 0 {
			ok2++
		}
	}
	if total > 0 {
		r.CarasOK = float64(ok2) / float64(total)
	}
	r.Triangulos = nt
	return r, true, nil
}

var tagsConIndice = map[string]bool{"[matl]": true, "[matl_envmap]": true, "[matl_item]": true, "[matl_change]": true}

// solo llevan nombre de textura (sin número)
var tagsSoloTextura = map[string]bool{"[matl_nightmap]": true, "[matl_bumpmap]": true, "[matl_lightmap]": true}

// Devuelve secciones de texto listas para el informe.
type pesada struct {
	Rel string
	Tri int
}

type hallazgos struct {
	Repetidas, Bloques, Matls, Archivos, Ilum, SinTex []string
	Pesadas                                           []pesada
	TotalTri                                          int
}

// variables: nombres (en minúsculas) de los varlist del bus; nil = no se comprueba
func revisarEstructura(lineas [][]byte, aRuta func(string) string, variables map[string]bool) (h hallazgos) {
	repetidas, bloques, matls, archivos := &h.Repetidas, &h.Bloques, &h.Matls, &h.Archivos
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
	contados := map[string]bool{}
	for k, ini := range inicios {
		fin := n
		if k+1 < len(inicios) {
			fin = inicios[k+1]
		}
		etiqueta := tagDe(lineas[ini])
		rel := txt(ini + 1)
		if rel == "" || strings.HasPrefix(rel, "[") {
			*bloques = append(*bloques, fmt.Sprintf("línea %d: %s sin ruta de archivo", ini+1, etiqueta))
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
						*archivos = append(*archivos, fmt.Sprintf("%s: %v", rel, err))
						malos[low] = true
					}
				case ok:
					res = &rr
					if rr.Triangulos == 0 && !malos[low] {
						*archivos = append(*archivos, fmt.Sprintf("%s: no tiene triángulos (malla vacía)", rel))
						malos[low] = true
					}
				}
				cacheO3D[low] = res
			}
		}

		if res != nil && !contados[low] {
			contados[low] = true
			h.TotalTri += res.Triangulos
			h.Pesadas = append(h.Pesadas, pesada{rel, res.Triangulos})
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
						*bloques = append(*bloques, fmt.Sprintf("línea %d (%s): [illumination_interior] debe tener 4 números y tiene \"%s\"", j+2, rel, txt(j+1)))
					} else if aviso := avisoIluminacion(rel, c); aviso != "" {
						h.Ilum = append(h.Ilum, fmt.Sprintf("línea %d (%s): %s", j+2, rel, aviso))
					}
					break
				}
			}
			if !hay {
				*bloques = append(*bloques, fmt.Sprintf("línea %d (%s): falta [illumination_interior]", ini+1, rel))
			}
		}

		// [matl...] dentro del bloque
		usados := map[string]int{}
		cubiertos := map[int]bool{}
		for j := ini + 1; j < fin; j++ {
			t := tagDe(lineas[j])
			if tagsSoloTextura[t] {
				if tx := txt(j + 1); tx == "" || strings.HasPrefix(tx, "[") {
					*matls = append(*matls, fmt.Sprintf("línea %d (%s): %s sin nombre de textura", j+1, rel, t))
				}
				continue
			}
			if !tagsConIndice[t] {
				continue
			}
			tex, idxTxt := txt(j+1), txt(j+2)
			if tex == "" || strings.HasPrefix(tex, "[") {
				*matls = append(*matls, fmt.Sprintf("línea %d (%s): %s sin nombre de textura", j+1, rel, t))
				continue
			}
			idx, err := strconv.Atoi(idxTxt)
			if err != nil {
				*matls = append(*matls, fmt.Sprintf("línea %d (%s): %s %s -> falta el número de material (leí \"%s\")", j+1, rel, t, tex, idxTxt))
				continue
			}
			if res != nil && (idx < 0 || idx >= len(res.Materiales)) {
				*matls = append(*matls, fmt.Sprintf("línea %d (%s): %s usa el material %d pero el .o3d solo tiene %d (0 a %d)", j+1, rel, t, idx, len(res.Materiales), len(res.Materiales)-1))
			}
			if t != "[matl_envmap]" {
				cubiertos[idx] = true
			}
			if t == "[matl_change]" {
				if v := txt(j + 3); v == "" || strings.HasPrefix(v, "[") {
					*matls = append(*matls, fmt.Sprintf("línea %d (%s): [matl_change] %s -> falta el nombre de la variable en la 4ª línea", j+1, rel, tex))
				} else if len(variables) > 0 && !variables[strings.ToLower(strings.Fields(v)[0])] {
					*matls = append(*matls, fmt.Sprintf("línea %d (%s): [matl_change] usa la variable \"%s\" que no está en ningún *varlist.txt del bus", j+4, rel, v))
				}
			}
			clave := fmt.Sprintf("%s#%d", t, idx)
			if prev, ok := usados[clave]; ok && (t == "[matl]" || t == "[matl_envmap]") {
				*matls = append(*matls, fmt.Sprintf("línea %d (%s): %s repetido para el material %d (ya estaba en la línea %d)", j+1, rel, t, idx, prev))
			} else {
				usados[clave] = j + 1
			}
		}
		if res != nil {
			for i, tx := range res.Materiales {
				if strings.TrimSpace(tx) == "" && !cubiertos[i] {
					h.SinTex = append(h.SinTex, fmt.Sprintf("línea %d (%s): el material %d no tiene textura (se verá liso; ¿es intencional?)", ini+1, rel, i))
				}
			}
		}
	}
	for low, ls := range vistas {
		if len(ls) > 1 {
			var s []string
			for _, l := range ls {
				s = append(s, strconv.Itoa(l))
			}
			*repetidas = append(*repetidas, fmt.Sprintf("%s   (líneas %s)", low, strings.Join(s, ", ")))
		}
	}
	// corchetes mal cerrados
	for i, l := range lineas {
		t := strings.TrimSpace(textoLinea(l))
		if strings.HasPrefix(t, "[") && !strings.HasSuffix(t, "]") {
			*bloques = append(*bloques, fmt.Sprintf("línea %d: etiqueta mal escrita \"%s\"", i+1, t))
		}
	}
	sort.Slice(h.Pesadas, func(i, j int) bool { return h.Pesadas[i].Tri > h.Pesadas[j].Tri })
	return
}

var palabrasInterior = []string{"interior", "asiento", "butaca", "tablero", "cockpit", "pasamano", "volante", "cabina"}
var palabrasExterior = []string{"exterior", "carroceria", "carrocería", "rueda", "paragolpe", "parachoque", "espejo", "faro", "parrilla"}

func contieneAlguna(nombre string, ps []string) bool {
	for _, p := range ps {
		if strings.Contains(nombre, p) {
			return true
		}
	}
	return false
}

// Heurística por nombre: -1 -1 -1 -1 = exterior, 0 1 2 3 = interior
func avisoIluminacion(rel string, v []string) string {
	nombre := strings.ToLower(filepath.Base(strings.ReplaceAll(rel, "\\", "/")))
	int_, ext := contieneAlguna(nombre, palabrasInterior), contieneAlguna(nombre, palabrasExterior)
	if int_ == ext {
		return ""
	}
	esExt := v[0] == "-1" && v[1] == "-1" && v[2] == "-1" && v[3] == "-1"
	esInt := v[0] == "0" && v[1] == "1" && v[2] == "2" && v[3] == "3"
	if int_ && esExt {
		return "el nombre parece de una pieza INTERIOR pero está cargada como exterior (-1 -1 -1 -1). ¿Es correcto?"
	}
	if ext && esInt {
		return "el nombre parece de una pieza EXTERIOR pero está cargada como interior (0 1 2 3). ¿Es correcto?"
	}
	return ""
}

// Nombres de variables de los *varlist*.txt del bus (minúsculas). Vacío si no hay archivos.
func cargarVariables(busDir string) map[string]bool {
	res := map[string]bool{}
	filepath.WalkDir(busDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if rel, e := filepath.Rel(busDir, p); e == nil && strings.Count(rel, string(os.PathSeparator)) > 3 {
				return filepath.SkipDir
			}
			return nil
		}
		n := strings.ToLower(d.Name())
		if !strings.HasSuffix(n, ".txt") || !strings.Contains(n, "varlist") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		for _, l := range strings.Split(strings.ReplaceAll(deANSI(b), "\r", ""), "\n") {
			l = strings.ToLower(strings.TrimSpace(l))
			if l == "" {
				continue
			}
			if _, e := strconv.Atoi(l); e == nil {
				continue
			}
			res[l] = true
		}
		return nil
	})
	return res
}
