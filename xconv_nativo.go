package main

// Conversor .x (texto) -> .o3d (versión 7, OMSI 2) integrado. Sin dependencias de Windows.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ---------- Lector de .x en texto ----------

type nodoX struct {
	Tipo   string
	Nombre string
	Ref    bool // referencia {Nombre}
	Datos  []string
	Hijos  []*nodoX
}

type tokX struct {
	s     string
	texto bool // venía entre comillas
}

func tokenizarX(b []byte) []tokX {
	var out []tokX
	n := len(b)
	i := 0
	for i < n {
		c := b[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == ';' || c == ',':
			i++
		case c == '#' || (c == '/' && i+1 < n && b[i+1] == '/'):
			for i < n && b[i] != '\n' {
				i++
			}
		case c == '{' || c == '}':
			out = append(out, tokX{s: string(c)})
			i++
		case c == '<':
			for i < n && b[i] != '>' {
				i++
			}
			i++
		case c == '"':
			j := i + 1
			for j < n && b[j] != '"' {
				j++
			}
			out = append(out, tokX{s: strings.ReplaceAll(string(b[i+1:j]), "\\\\", "\\"), texto: true})
			i = j + 1
		default:
			j := i
			for j < n {
				d := b[j]
				if d == ' ' || d == '\t' || d == '\r' || d == '\n' || d == ';' || d == ',' || d == '{' || d == '}' || d == '"' {
					break
				}
				j++
			}
			if j == i {
				j = i + 1
			}
			out = append(out, tokX{s: string(b[i:j])})
			i = j
		}
	}
	return out
}

func esNumero(t tokX) bool {
	if t.texto || t.s == "" {
		return false
	}
	c := t.s[0]
	return c == '-' || c == '+' || c == '.' || (c >= '0' && c <= '9')
}

type parserX struct {
	t []tokX
	p int
}

// bloque: el parser está parado en el primer token del tipo
func (ps *parserX) bloque() (*nodoX, error) {
	n := &nodoX{Tipo: ps.t[ps.p].s}
	ps.p++
	if ps.p < len(ps.t) && ps.t[ps.p].s != "{" {
		n.Nombre = ps.t[ps.p].s
		ps.p++
	}
	if ps.p >= len(ps.t) || ps.t[ps.p].s != "{" || ps.t[ps.p].texto {
		return nil, fmt.Errorf("se esperaba '{' en el bloque %s", n.Tipo)
	}
	ps.p++
	for ps.p < len(ps.t) {
		t := ps.t[ps.p]
		if !t.texto && t.s == "}" {
			ps.p++
			return n, nil
		}
		if !t.texto && t.s == "{" { // referencia {nombre}
			ps.p++
			r := &nodoX{Ref: true}
			if ps.p < len(ps.t) {
				r.Nombre = ps.t[ps.p].s
				ps.p++
			}
			if ps.p < len(ps.t) && ps.t[ps.p].s == "}" {
				ps.p++
			}
			n.Hijos = append(n.Hijos, r)
			continue
		}
		if t.texto || esNumero(t) {
			n.Datos = append(n.Datos, t.s)
			ps.p++
			continue
		}
		// identificador: sub-bloque
		h, err := ps.bloque()
		if err != nil {
			return nil, err
		}
		n.Hijos = append(n.Hijos, h)
	}
	return nil, fmt.Errorf("bloque %s sin cerrar", n.Tipo)
}

func leerX(datos []byte) ([]*nodoX, error) {
	if len(datos) < 16 || string(datos[:4]) != "xof " {
		return nil, errors.New("no parece un archivo .x de DirectX")
	}
	fmtX := string(datos[8:12])
	switch fmtX {
	case "txt ":
	case "bin ":
		return nil, errors.New("el .x está en formato BINARIO; exportalo desde Blender como texto (Text Mode)")
	case "tzip", "bzip":
		return nil, errors.New("el .x está comprimido; exportalo desde Blender sin comprimir (texto)")
	default:
		return nil, errors.New("formato de .x desconocido: " + fmtX)
	}
	toks := tokenizarX(datos[16:])
	ps := &parserX{t: toks}
	var raiz []*nodoX
	for ps.p < len(ps.t) {
		t := ps.t[ps.p]
		if t.texto || t.s == "{" || t.s == "}" || esNumero(t) {
			ps.p++
			continue
		}
		if t.s == "template" {
			// saltar hasta cerrar la llave
			ps.p++
			prof := 0
			for ps.p < len(ps.t) {
				s := ps.t[ps.p].s
				ps.p++
				if s == "{" {
					prof++
				} else if s == "}" {
					prof--
					if prof <= 0 {
						break
					}
				}
			}
			continue
		}
		n, err := ps.bloque()
		if err != nil {
			return nil, err
		}
		raiz = append(raiz, n)
	}
	return raiz, nil
}

// ---------- Modelo interno ----------

type matO3D struct {
	Dif [4]float32
	Esp [3]float32
	Emi [3]float32
	Pot float32
	Tex string
}

type vertO3D struct {
	P, N [3]float32
	UV   [2]float32
}

type pesoV struct {
	V uint32
	W float32
}

type hueso struct {
	Nombre string
	Pesos  []pesoV
}

type malla struct {
	Huesos []hueso
	Nombre string
	V      []vertO3D
	T      [][3]uint32
	TM     []uint16 // material de cada triángulo
	M      []matO3D
}

// Opciones: mismo orden que las 8 casillas de OmsiXConv
//
//	0 detalles, 1 archivos separados, 2 quitar especular, 3 Z arriba,
//	4 optimizar materiales, 5 normales hacia arriba, 6 optimizar vértices,
//	7 usar posición local del submesh como global
//
// invertir: invierte el sentido de las caras (extra)
type opcionesNativo struct {
	Op       [8]bool
	Invertir bool
}

type mat4 [16]float64

func ident() mat4 { return mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1} }

// r = a * b (vectores fila: primero a, luego b)
func mul(a, b mat4) mat4 {
	var r mat4
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			var s float64
			for k := 0; k < 4; k++ {
				s += a[i*4+k] * b[k*4+j]
			}
			r[i*4+j] = s
		}
	}
	return r
}

func nums(d []string) []float64 {
	r := make([]float64, 0, len(d))
	for _, s := range d {
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			f = 0
		}
		r = append(r, f)
	}
	return r
}

func hijoPorTipo(n *nodoX, tipo string) *nodoX {
	for _, h := range n.Hijos {
		if h.Tipo == tipo {
			return h
		}
	}
	return nil
}

func leerMaterial(n *nodoX) matO3D {
	d := nums(n.Datos)
	m := matO3D{Dif: [4]float32{1, 1, 1, 1}}
	if len(d) >= 4 {
		m.Dif = [4]float32{float32(d[0]), float32(d[1]), float32(d[2]), float32(d[3])}
	}
	if len(d) >= 5 {
		m.Pot = float32(d[4])
	}
	if len(d) >= 8 {
		m.Esp = [3]float32{float32(d[5]), float32(d[6]), float32(d[7])}
	}
	if len(d) >= 11 {
		m.Emi = [3]float32{float32(d[8]), float32(d[9]), float32(d[10])}
	}
	if t := hijoPorTipo(n, "TextureFilename"); t != nil && len(t.Datos) > 0 {
		m.Tex = nombreTextura(t.Datos[0])
	}
	return m
}

// la textura se guarda relativa a la carpeta "texture"
func nombreTextura(s string) string {
	s = strings.ReplaceAll(s, "/", "\\")
	bajo := strings.ToLower(s)
	if i := strings.LastIndex(bajo, "\\texture\\"); i >= 0 {
		return s[i+len("\\texture\\"):]
	}
	if strings.HasPrefix(bajo, "texture\\") {
		return s[len("texture\\"):]
	}
	if i := strings.LastIndex(s, "\\"); i >= 0 {
		return s[i+1:]
	}
	return s
}

type contexto struct {
	op       opcionesNativo
	globales map[string]matO3D
	mallas   []*malla
	log      []string
	contMesh int
	frame    string
}

func (c *contexto) logf(f string, a ...interface{}) {
	c.log = append(c.log, fmt.Sprintf(f, a...))
}

func (c *contexto) recorrer(n *nodoX, mundo mat4) {
	switch n.Tipo {
	case "Material":
		c.globales[n.Nombre] = leerMaterial(n)
	case "Frame":
		local := ident()
		if m := hijoPorTipo(n, "FrameTransformMatrix"); m != nil {
			d := nums(m.Datos)
			if len(d) >= 16 {
				copy(local[:], d[:16])
			}
		}
		w := mundo
		if !c.op.Op[7] {
			w = mul(local, mundo)
		}
		ant := c.frame
		if n.Nombre != "" {
			c.frame = n.Nombre
		}
		for _, h := range n.Hijos {
			c.recorrer(h, w)
		}
		c.frame = ant
	case "Mesh":
		if m := c.mesh(n, mundo); m != nil {
			c.mallas = append(c.mallas, m)
		}
	}
}

func (c *contexto) mesh(n *nodoX, mundo mat4) *malla {
	d := nums(n.Datos)
	if len(d) < 1 {
		return nil
	}
	nv := int(d[0])
	if nv <= 0 || len(d) < 1+nv*3+1 {
		c.logf("Mesh %q: datos incompletos, se omite", n.Nombre)
		return nil
	}
	pos := make([][3]float64, nv)
	for i := 0; i < nv; i++ {
		pos[i] = [3]float64{d[1+i*3], d[2+i*3], d[3+i*3]}
	}
	p := 1 + nv*3
	nf := int(d[p])
	p++
	caras := make([][]int, 0, nf)
	for i := 0; i < nf && p < len(d); i++ {
		k := int(d[p])
		p++
		if k < 3 || p+k > len(d) {
			p += k
			caras = append(caras, nil)
			continue
		}
		f := make([]int, k)
		for j := 0; j < k; j++ {
			f[j] = int(d[p+j])
		}
		p += k
		caras = append(caras, f)
	}

	// normales, uv, materiales
	var nor [][3]float64
	var carasN [][]int
	var uv [][2]float64
	var matIdx []int
	var mats []matO3D
	for _, h := range n.Hijos {
		switch h.Tipo {
		case "MeshNormals":
			e := nums(h.Datos)
			if len(e) < 1 {
				continue
			}
			nn := int(e[0])
			if len(e) < 1+nn*3+1 {
				continue
			}
			nor = make([][3]float64, nn)
			for i := 0; i < nn; i++ {
				nor[i] = [3]float64{e[1+i*3], e[2+i*3], e[3+i*3]}
			}
			q := 1 + nn*3
			nfn := int(e[q])
			q++
			for i := 0; i < nfn && q < len(e); i++ {
				k := int(e[q])
				q++
				if q+k > len(e) {
					break
				}
				f := make([]int, k)
				for j := 0; j < k; j++ {
					f[j] = int(e[q+j])
				}
				q += k
				carasN = append(carasN, f)
			}
		case "MeshTextureCoords":
			e := nums(h.Datos)
			if len(e) < 1 {
				continue
			}
			nu := int(e[0])
			if len(e) < 1+nu*2 {
				continue
			}
			uv = make([][2]float64, nu)
			for i := 0; i < nu; i++ {
				uv[i] = [2]float64{e[1+i*2], e[2+i*2]}
			}
		case "MeshMaterialList":
			e := nums(h.Datos)
			if len(e) < 2 {
				continue
			}
			ni := int(e[1])
			if len(e) >= 2+ni {
				matIdx = make([]int, ni)
				for i := 0; i < ni; i++ {
					matIdx[i] = int(e[2+i])
				}
			}
			for _, mh := range h.Hijos {
				if mh.Ref {
					if m, ok := c.globales[mh.Nombre]; ok {
						mats = append(mats, m)
					} else {
						c.logf("Material %q no encontrado, se usa uno por defecto", mh.Nombre)
						mats = append(mats, matO3D{Dif: [4]float32{1, 1, 1, 1}})
					}
				} else if mh.Tipo == "Material" {
					m := leerMaterial(mh)
					if mh.Nombre != "" {
						c.globales[mh.Nombre] = m
					}
					mats = append(mats, m)
				}
			}
		}
	}
	if len(mats) == 0 {
		mats = []matO3D{{Dif: [4]float32{1, 1, 1, 1}}}
	}

	// normales calculadas si faltan
	if nor == nil {
		nor = make([][3]float64, nv)
		for _, f := range caras {
			if len(f) < 3 {
				continue
			}
			a, b, cc := pos[f[0]], pos[f[1]], pos[f[2]]
			u := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
			v := [3]float64{cc[0] - a[0], cc[1] - a[1], cc[2] - a[2]}
			nrm := [3]float64{u[1]*v[2] - u[2]*v[1], u[2]*v[0] - u[0]*v[2], u[0]*v[1] - u[1]*v[0]}
			// DirectX (izquierdo, horario): la normal apunta al lado contrario
			for _, vi := range f {
				for k := 0; k < 3; k++ {
					nor[vi][k] -= nrm[k]
				}
			}
		}
		carasN = caras
	}
	if len(carasN) != len(caras) {
		carasN = caras
	}

	// transformación del frame
	zUp := c.op.Op[3]
	xf := func(v [3]float64, esNormal bool) [3]float64 {
		var w float64 = 1
		if esNormal {
			w = 0
		}
		r := [3]float64{
			v[0]*mundo[0] + v[1]*mundo[4] + v[2]*mundo[8] + w*mundo[12],
			v[0]*mundo[1] + v[1]*mundo[5] + v[2]*mundo[9] + w*mundo[13],
			v[0]*mundo[2] + v[1]*mundo[6] + v[2]*mundo[10] + w*mundo[14],
		}
		if zUp {
			r[1], r[2] = r[2], r[1]
		}
		return r
	}
	invertir := c.op.Invertir
	if zUp {
		invertir = !invertir
	}

	m := &malla{Nombre: n.Nombre}
	if c.frame != "" {
		m.Nombre = c.frame // nombre del objeto de Blender
	}
	if m.Nombre == "" {
		c.contMesh++
		m.Nombre = fmt.Sprintf("malla%d", c.contMesh)
	}
	type clave struct{ p, n int }
	indice := map[clave]uint32{}
	porFuente := map[int][]uint32{}
	agregar := func(pi, ni int) uint32 {
		k := clave{pi, ni}
		if !c.op.Op[6] {
			k = clave{pi, -1 - len(m.V)} // nunca se repite
		}
		if v, ok := indice[k]; ok {
			return v
		}
		var vt vertO3D
		pp := xf(pos[pi], false)
		vt.P = [3]float32{float32(pp[0]), float32(pp[1]), float32(pp[2])}
		var nn [3]float64
		if ni >= 0 && ni < len(nor) {
			nn = xf(nor[ni], true)
		}
		l := math.Sqrt(nn[0]*nn[0] + nn[1]*nn[1] + nn[2]*nn[2])
		if l > 0 {
			nn[0], nn[1], nn[2] = nn[0]/l, nn[1]/l, nn[2]/l
		}
		if c.op.Op[5] {
			nn = [3]float64{0, 1, 0}
		}
		vt.N = [3]float32{float32(nn[0]), float32(nn[1]), float32(nn[2])}
		if pi < len(uv) {
			vt.UV = [2]float32{float32(uv[pi][0]), float32(uv[pi][1])}
		}
		idx := uint32(len(m.V))
		m.V = append(m.V, vt)
		indice[k] = idx
		porFuente[pi] = append(porFuente[pi], idx)
		return idx
	}

	// materiales: se reutilizan los iguales si está activado "optimizar"
	mapaMat := make([]uint16, len(mats))
	for i, mt := range mats {
		if c.op.Op[2] {
			mt.Esp = [3]float32{}
		}
		hallado := -1
		if c.op.Op[4] {
			for j, e := range m.M {
				if e == mt {
					hallado = j
					break
				}
			}
		}
		if hallado < 0 {
			m.M = append(m.M, mt)
			hallado = len(m.M) - 1
		}
		mapaMat[i] = uint16(hallado)
	}

	for fi, f := range caras {
		if len(f) < 3 {
			continue
		}
		fn := carasN[fi]
		mi := 0
		if len(matIdx) == 1 {
			mi = matIdx[0]
		} else if fi < len(matIdx) {
			mi = matIdx[fi]
		}
		if mi < 0 || mi >= len(mapaMat) {
			mi = 0
		}
		ok := true
		for _, vi := range f {
			if vi < 0 || vi >= nv {
				ok = false
			}
		}
		if !ok {
			continue
		}
		ids := make([]uint32, len(f))
		for j, vi := range f {
			ni := vi
			if j < len(fn) {
				ni = fn[j]
			}
			ids[j] = agregar(vi, ni)
		}
		for j := 1; j+1 < len(ids); j++ {
			t := [3]uint32{ids[0], ids[j], ids[j+1]}
			if invertir {
				t[1], t[2] = t[2], t[1]
			}
			m.T = append(m.T, t)
			m.TM = append(m.TM, mapaMat[mi])
		}
	}
	// ordenar triángulos por material (estable)
	orden := make([]int, len(m.T))
	for i := range orden {
		orden[i] = i
	}
	sort.SliceStable(orden, func(a, b int) bool { return m.TM[orden[a]] < m.TM[orden[b]] })
	nt := make([][3]uint32, len(m.T))
	ntm := make([]uint16, len(m.T))
	for i, o := range orden {
		nt[i], ntm[i] = m.T[o], m.TM[o]
	}
	m.T, m.TM = nt, ntm
	for _, h := range n.Hijos {
		if h.Tipo != "SkinWeights" || len(h.Datos) < 2 {
			continue
		}
		e := nums(h.Datos[1:])
		if len(e) < 1 {
			continue
		}
		nw := int(e[0])
		if nw < 0 || len(e) < 1+nw*2 {
			continue
		}
		hu := hueso{Nombre: h.Datos[0]}
		for i := 0; i < nw; i++ {
			src, w := int(e[1+i]), float32(e[1+nw+i])
			for _, o := range porFuente[src] {
				hu.Pesos = append(hu.Pesos, pesoV{o, w})
			}
		}
		if len(hu.Pesos) > 0 {
			m.Huesos = append(m.Huesos, hu)
		}
	}
	if len(m.T) == 0 {
		c.logf("Mesh %q: sin caras, se omite", m.Nombre)
		return nil
	}
	c.logf("Mesh %q: %d vértices, %d triángulos, %d materiales", m.Nombre, len(m.V), len(m.T), len(m.M))
	return m
}

// une varias mallas en una sola
func unir(ms []*malla, optMat bool) *malla {
	r := &malla{Nombre: "unido"}
	for _, m := range ms {
		base := uint32(len(r.V))
		r.V = append(r.V, m.V...)
		for _, hu := range m.Huesos {
			ps := make([]pesoV, len(hu.Pesos))
			for i, p := range hu.Pesos {
				ps[i] = pesoV{p.V + base, p.W}
			}
			enc := false
			for i := range r.Huesos {
				if r.Huesos[i].Nombre == hu.Nombre {
					r.Huesos[i].Pesos = append(r.Huesos[i].Pesos, ps...)
					enc = true
					break
				}
			}
			if !enc {
				r.Huesos = append(r.Huesos, hueso{hu.Nombre, ps})
			}
		}
		mapa := make([]uint16, len(m.M))
		for i, mt := range m.M {
			pos := -1
			if optMat {
				for j, e := range r.M {
					if e == mt {
						pos = j
						break
					}
				}
			}
			if pos < 0 {
				r.M = append(r.M, mt)
				pos = len(r.M) - 1
			}
			mapa[i] = uint16(pos)
		}
		for i, t := range m.T {
			r.T = append(r.T, [3]uint32{t[0] + base, t[1] + base, t[2] + base})
			r.TM = append(r.TM, mapa[m.TM[i]])
		}
	}
	orden := make([]int, len(r.T))
	for i := range orden {
		orden[i] = i
	}
	sort.SliceStable(orden, func(a, b int) bool { return r.TM[orden[a]] < r.TM[orden[b]] })
	nt := make([][3]uint32, len(r.T))
	ntm := make([]uint16, len(r.T))
	for i, o := range orden {
		nt[i], ntm[i] = r.T[o], r.TM[o]
	}
	r.T, r.TM = nt, ntm
	return r
}

// ---------- Escritor .o3d (versión 7) ----------

func escribirO3D(m *malla) ([]byte, error) {
	if len(m.M) > 65535 {
		return nil, errors.New("demasiados materiales")
	}
	largo := len(m.V) > 65535 || len(m.T) > 65535
	var b bytes.Buffer
	w := func(v interface{}) { binary.Write(&b, binary.LittleEndian, v) }
	b.Write([]byte{0x84, 0x19, 7})
	if largo {
		b.WriteByte(1)
	} else {
		b.WriteByte(0)
	}
	w(uint32(0xFFFFFFFF))
	b.WriteByte(0x17)
	w(uint32(len(m.V)))
	for _, v := range m.V {
		w(v.P)
		w(v.N)
		w(v.UV)
	}
	b.WriteByte(0x49)
	w(uint32(len(m.T)))
	for i, t := range m.T {
		if largo {
			w(t)
		} else {
			w([3]uint16{uint16(t[0]), uint16(t[1]), uint16(t[2])})
		}
		w(m.TM[i])
	}
	b.WriteByte(0x26)
	w(uint16(len(m.M)))
	for _, mt := range m.M {
		w(mt.Dif)
		w(mt.Esp)
		w(mt.Emi)
		w(mt.Pot)
		tex := deUTF(mt.Tex)
		if len(tex) > 255 {
			tex = tex[:255]
		}
		b.WriteByte(byte(len(tex)))
		b.Write(tex)
	}
	if len(m.Huesos) > 0 {
		b.WriteByte(0x54)
		w(uint16(len(m.Huesos)))
		for _, hu := range m.Huesos {
			nom := deUTF(hu.Nombre)
			if len(nom) > 255 {
				nom = nom[:255]
			}
			b.WriteByte(byte(len(nom)))
			b.Write(nom)
			ps := hu.Pesos
			if len(ps) > 65535 {
				ps = ps[:65535]
			}
			w(uint16(len(ps)))
			for _, p := range ps {
				if largo {
					w(p.V)
				} else {
					w(uint16(p.V))
				}
				w(p.W)
			}
		}
	}
	return b.Bytes(), nil
}

// cp1252 aproximado (Latin-1 para lo que entre)
func deUTF(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if r < 256 {
			out = append(out, byte(r))
		} else {
			out = append(out, '?')
		}
	}
	return out
}

// ---------- Interfaz de alto nivel ----------

// Escribe solo si el contenido cambió (no toca la fecha del archivo si es idéntico).
func escribirSiCambio(path string, datos []byte) (bool, error) {
	if actual, err := os.ReadFile(path); err == nil && bytes.Equal(actual, datos) {
		return false, nil
	}
	return true, os.WriteFile(path, datos, 0644)
}

// Resumen de lo que saldría de convertir el .x, sin escribir nada.
func vistaPreviaX(x string, op opcionesNativo) (string, error) {
	datos, err := os.ReadFile(x)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(datos) {
		rs := make([]rune, len(datos))
		for i, c := range datos {
			rs[i] = rune(c)
		}
		datos = []byte(string(rs))
	}
	raiz, err := leerX(datos)
	if err != nil {
		return "", err
	}
	c := &contexto{op: op, globales: map[string]matO3D{}}
	for _, n := range raiz {
		c.recorrer(n, ident())
	}
	if len(c.mallas) == 0 {
		return "", errors.New("el .x no tiene ninguna malla con caras")
	}
	var b strings.Builder
	var tv, tt int
	texs := map[string]bool{}
	for _, m := range c.mallas {
		fmt.Fprintf(&b, "Objeto %-28s %7d vértices  %7d triángulos  %d material(es)", m.Nombre, len(m.V), len(m.T), len(m.M))
		if len(m.Huesos) > 0 {
			fmt.Fprintf(&b, "  %d hueso(s)", len(m.Huesos))
		}
		b.WriteString("\r\n")
		tv += len(m.V)
		tt += len(m.T)
		for _, mt := range m.M {
			if mt.Tex != "" {
				texs[mt.Tex] = true
			}
		}
	}
	fmt.Fprintf(&b, "\r\nTotal: %d objetos, %d vértices, %d triángulos.\r\nTexturas que usa:\r\n", len(c.mallas), tv, tt)
	var l []string
	for t := range texs {
		l = append(l, "   "+t)
	}
	sort.Strings(l)
	if len(l) == 0 {
		l = []string{"   (ninguna)"}
	}
	b.WriteString(strings.Join(l, "\r\n"))
	return b.String(), nil
}

func convertirNativo(x, o3d string, op opcionesNativo) (string, string, error) {
	datos, err := os.ReadFile(x)
	if err != nil {
		return o3d, "", err
	}
	if !utf8.Valid(datos) { // .x guardado en ANSI (cp1252): ñ, acentos...
		rs := make([]rune, len(datos))
		for i, c := range datos {
			rs[i] = rune(c)
		}
		datos = []byte(string(rs))
	}
	raiz, err := leerX(datos)
	if err != nil {
		return o3d, "", err
	}
	c := &contexto{op: op, globales: map[string]matO3D{}}
	for _, n := range raiz {
		c.recorrer(n, ident())
	}
	if len(c.mallas) == 0 {
		return o3d, strings.Join(c.log, "\n"), errors.New("el .x no tiene ninguna malla con caras")
	}
	var primero string
	if op.Op[1] {
		base := strings.TrimSuffix(o3d, filepath.Ext(o3d))
		usados := map[string]bool{}
		for _, m := range c.mallas {
			nom := limpiarNombre(m.Nombre)
			for usados[nom] {
				nom += "_"
			}
			usados[nom] = true
			bin, err := escribirO3D(m)
			if err != nil {
				return o3d, strings.Join(c.log, "\n"), err
			}
			dest := base + "_" + nom + ".o3d"
			cambio, err := escribirSiCambio(dest, bin)
			if err != nil {
				return o3d, strings.Join(c.log, "\n"), err
			}
			if primero == "" {
				primero = dest
			}
			if cambio {
				c.logf("Escrito %s", filepath.Base(dest))
			} else {
				c.logf("Sin cambios: %s", filepath.Base(dest))
			}
		}
		return primero, resumenLog(c.log, op.Op[0]), nil
	}
	m := unir(c.mallas, op.Op[4])
	bin, err := escribirO3D(m)
	if err != nil {
		return o3d, strings.Join(c.log, "\n"), err
	}
	if _, err := escribirSiCambio(o3d, bin); err != nil {
		return o3d, "", err
	}
	c.logf("Escrito %s: %d vértices, %d triángulos, %d materiales", filepath.Base(o3d), len(m.V), len(m.T), len(m.M))
	return o3d, resumenLog(c.log, op.Op[0]), nil
}

func limpiarNombre(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '_' || r == '-' || r == '.' || r == ' ' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "malla"
	}
	return b.String()
}

func resumenLog(l []string, detalle bool) string {
	if detalle || len(l) <= 2 {
		return strings.Join(l, "\n")
	}
	return l[len(l)-1]
}
