package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

var logf = func(format string, a ...interface{}) { fmt.Printf(format+"\n", a...) }

var backupHecho bool

var errAnclaNoEncontrada = errors.New("el cfg cambió y no se encontró la línea elegida como lugar")

var tagsMalla = map[string]bool{"[mesh]": true, "[collision_mesh]": true, "[shadow_mesh]": true}
var prefijosComentario = []string{"'", "//", "--", "==", "#", "**"}

// Ancla: después de qué línea del cfg se escribe. linea = -1 significa al final del cfg.
// contexto = texto de esa línea y las anteriores, para comprobar que el cfg no cambió.
type ancla struct {
	linea    int
	contexto string
}

var anclaFinal = ancla{-1, ""}

// OMSI usa ANSI (cp1252)
func aANSI(s string) []byte {
	var b []byte
	for _, r := range s {
		if r < 256 {
			b = append(b, byte(r))
		} else {
			b = append(b, '?')
		}
	}
	return b
}

func deANSI(b []byte) string {
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

func normBytes(b []byte) string {
	b = bytes.TrimSpace(bytes.ReplaceAll(b, []byte("/"), []byte("\\")))
	return string(bytes.ToLower(b))
}

func tagDe(l []byte) string { return strings.ToLower(string(bytes.TrimSpace(l))) }

func partirLineas(raw []byte) [][]byte {
	l := bytes.SplitAfter(raw, []byte("\n"))
	if len(l) > 0 && len(l[len(l)-1]) == 0 {
		l = l[:len(l)-1]
	}
	return l
}

func textoLinea(l []byte) string { return deANSI(bytes.TrimRight(l, "\r\n")) }

func contextoDe(lineas [][]byte, i int) string {
	var partes []string
	for k := i - 9; k <= i; k++ {
		if k >= 0 {
			partes = append(partes, textoLinea(lineas[k]))
		}
	}
	return strings.Join(partes, "\n")
}

func leerLineas(cfg string) ([]string, error) {
	raw, err := os.ReadFile(cfg)
	if err != nil {
		return nil, err
	}
	var res []string
	for _, l := range partirLineas(raw) {
		res = append(res, textoLinea(l))
	}
	return res, nil
}

func existentes(lineas [][]byte) map[string]bool {
	res := map[string]bool{}
	for i, l := range lineas {
		if tagsMalla[tagDe(l)] && i+1 < len(lineas) {
			res[normBytes(lineas[i+1])] = true
		}
	}
	return res
}

// Devuelve el índice de línea antes del cual se inserta
func puntoInsercion(lineas [][]byte, a ancla) (int, error) {
	if a.linea < 0 {
		return len(lineas), nil
	}
	if a.linea < len(lineas) && contextoDe(lineas, a.linea) == a.contexto {
		return a.linea + 1, nil
	}
	// El cfg cambió: busca la misma línea con el mismo contexto
	enc := -1
	for i := range lineas {
		if contextoDe(lineas, i) == a.contexto {
			if enc >= 0 {
				return 0, errAnclaNoEncontrada
			}
			enc = i
		}
	}
	if enc < 0 {
		return 0, errAnclaNoEncontrada
	}
	return enc + 1, nil
}

// Agrega los .o3d al cfg en el punto de inserción. Devuelve la nueva ancla
// (la última malla agregada, así los siguientes van debajo y se mantiene el orden).
// ---------- reglas por palabra clave ----------
type regla struct {
	Nombre string
	Activa bool
	Claves string // separadas por coma
	Tipo   string // "" = el elegido en pantalla, "exterior" o "interior"
	Donde  string // "lugar" = debajo del lugar elegido, "final" = al final del cfg
	Extra  string // texto que se agrega dentro del bloque, después de [illumination_interior]
}

func reglasPorDefecto() []regla {
	return []regla{{
		Nombre: "Cromado", Activa: true, Claves: "cromado, cromo", Donde: "lugar",
		Extra: "[matl]\r\nCROMADO.bmp\r\n0\r\n\r\n[matl_envmap]\r\nenvmap_2.bmp\r\n1",
	}}
}

func (r regla) coincide(rel string) bool {
	nombre := strings.ToLower(filepath.Base(strings.ReplaceAll(rel, "\\", "/")))
	for _, c := range strings.Split(r.Claves, ",") {
		c = strings.ToLower(strings.TrimSpace(c))
		if c != "" && strings.Contains(nombre, c) {
			return true
		}
	}
	return false
}

// La primera regla activa que coincide con el nombre del archivo
func reglaPara(rel string, rs []regla) *regla {
	for i := range rs {
		if rs[i].Activa && rs[i].coincide(rel) {
			return &rs[i]
		}
	}
	return nil
}

func serializarReglas(rs []regla) string {
	var b strings.Builder
	for _, r := range rs {
		act := "0"
		if r.Activa {
			act = "1"
		}
		fmt.Fprintf(&b, "[regla]\nnombre=%s\nactiva=%s\nclaves=%s\ntipo=%s\ndonde=%s\nextra=%s\n\n",
			r.Nombre, act, r.Claves, r.Tipo, r.Donde, strconv.Quote(r.Extra))
	}
	return b.String()
}

func parsearReglas(txt string) []regla {
	var res []regla
	var cur *regla
	for _, l := range strings.Split(strings.ReplaceAll(txt, "\r", ""), "\n") {
		if strings.TrimSpace(l) == "[regla]" {
			res = append(res, regla{Donde: "lugar"})
			cur = &res[len(res)-1]
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok || cur == nil {
			continue
		}
		switch k {
		case "nombre":
			cur.Nombre = v
		case "activa":
			cur.Activa = v == "1"
		case "claves":
			cur.Claves = v
		case "tipo":
			cur.Tipo = v
		case "donde":
			cur.Donde = v
		case "extra":
			if u, err := strconv.Unquote(v); err == nil {
				cur.Extra = u
			}
		}
	}
	return res
}

// ---------- historial para deshacer ----------
var errCfgCambio = errors.New("el cfg cambió después de la última carga")

type instantanea struct {
	id             int
	cfg            string
	antes, despues []byte
	ancla          ancla
	hora           time.Time
	detalle        string
}

var historial []instantanea
var ultimoID int

func hayParaDeshacer() bool { return len(historial) > 0 }

// Deshace la última carga completa (todas las escrituras con el mismo id)
func deshacer(forzar bool) (ancla, error) {
	if len(historial) == 0 {
		return anclaFinal, errors.New("no hay ninguna carga para deshacer")
	}
	return deshacerHasta(historial[len(historial)-1].id, forzar)
}

// Deshace la carga con ese id y también todas las posteriores.
func deshacerHasta(id int, forzar bool) (ancla, error) {
	ini := -1
	for i, h := range historial {
		if h.id == id {
			ini = i
			break
		}
	}
	if ini < 0 {
		return anclaFinal, errors.New("esa carga ya no está en el historial")
	}
	ult := historial[len(historial)-1]
	primera := historial[ini]
	if primera.cfg != ult.cfg {
		return anclaFinal, errors.New("las cargas posteriores son de otro cfg; deshacé primero las más nuevas")
	}
	actual, err := os.ReadFile(ult.cfg)
	if err != nil {
		return anclaFinal, err
	}
	if !forzar && !bytes.Equal(actual, ult.despues) {
		return anclaFinal, errCfgCambio
	}
	if err := os.WriteFile(ult.cfg, primera.antes, 0644); err != nil {
		return anclaFinal, err
	}
	historial = historial[:ini]
	return primera.ancla, nil
}

// ---------- escritura en el cfg ----------
type opciones struct {
	Tipo       string            // "exterior" o "interior"
	Plantillas map[string]string // tipo -> plantilla con {ruta} y {extra}
	Reglas     []regla           // vacío = sin reglas por palabra clave
}

func detectarEOL(raw []byte) string {
	if len(raw) > 0 && !bytes.Contains(raw, []byte("\r\n")) {
		return "\n"
	}
	return "\r\n"
}

func aEOL(t, eol string) string {
	return strings.ReplaceAll(strings.ReplaceAll(t, "\r\n", "\n"), "\n", eol)
}

// Inserta los bloques debajo de la ancla (o al final) y guarda el estado para deshacer
func escribirBloques(cfg string, bloques []string, a ancla, id int) (ancla, error) {
	raw, err := os.ReadFile(cfg)
	if err != nil {
		return a, err
	}
	eol := detectarEOL(raw)
	lineas := partirLineas(raw)
	pos, err := puntoInsercion(lineas, a)
	if err != nil {
		return a, err
	}
	bloque := aANSI(strings.Join(bloques, eol+eol) + eol)
	var out bytes.Buffer
	for _, l := range lineas[:pos] {
		out.Write(l)
	}
	if out.Len() > 0 && !bytes.HasSuffix(out.Bytes(), []byte("\n")) {
		out.WriteString(eol)
	}
	if pos > 0 && len(bytes.TrimSpace(lineas[pos-1])) > 0 {
		out.WriteString(eol)
	}
	out.Write(bloque)
	finBloque := out.Len()
	if pos < len(lineas) && len(bytes.TrimSpace(lineas[pos])) > 0 {
		out.WriteString(eol)
	}
	for _, l := range lineas[pos:] {
		out.Write(l)
	}
	if !backupHecho {
		bak := cfg + ".bak_" + time.Now().Format("20060102_150405")
		if err := os.WriteFile(bak, raw, 0644); err != nil {
			return a, fmt.Errorf("no se pudo crear la copia de seguridad: %v", err)
		}
		backupHecho = true
		logf("Copia de seguridad: %s", filepath.Base(bak))
	}
	if err := os.WriteFile(cfg, out.Bytes(), 0644); err != nil {
		return a, fmt.Errorf("no se pudo escribir el cfg (¿está abierto en otro programa?): %v", err)
	}
	historial = append(historial, instantanea{id, cfg, raw, append([]byte(nil), out.Bytes()...), a, time.Now(), fmt.Sprintf("%d bloque(s) en %s", len(bloques), filepath.Base(cfg))})
	if len(historial) > 60 {
		historial = historial[len(historial)-60:]
	}
	// La nueva ancla es la última línea escrita ("---"), así lo siguiente va debajo
	idx := bytes.Count(out.Bytes()[:finBloque], []byte("\n")) - 1
	return ancla{idx, contextoDe(partirLineas(out.Bytes()), idx)}, nil
}

// Agrega los .o3d al cfg. Devuelve la nueva ancla (la última malla agregada debajo del lugar elegido).
func agregarA(cfg string, op opciones, a ancla, rutas []string) (ancla, error) {
	raw, err := os.ReadFile(cfg)
	if err != nil {
		return a, err
	}
	eol := detectarEOL(raw)
	ya := existentes(partirLineas(raw))
	base := filepath.Dir(cfg)
	var gLugar, gFinal, nomLugar, nomFinal []string
	for _, p := range rutas {
		rel, err := filepath.Rel(base, p)
		if err != nil || strings.HasPrefix(rel, "..") {
			logf("Omitido (fuera de la carpeta del cfg): %s", p)
			continue
		}
		rel = strings.ReplaceAll(rel, "/", "\\")
		k := normBytes(aANSI(rel))
		if ya[k] {
			logf("Ya estaba en el cfg: %s", rel)
			continue
		}
		ya[k] = true
		tipo, extra, final := op.Tipo, "", false
		if r := reglaPara(rel, op.Reglas); r != nil {
			if _, ok := op.Plantillas[r.Tipo]; ok && r.Tipo != "" {
				tipo = r.Tipo // exterior, interior o una plantilla propia
			}
			if strings.TrimSpace(r.Extra) != "" {
				extra = "\r\n\r\n" + strings.Trim(r.Extra, "\r\n")
			}
			final = r.Donde == "final"
			logf("Regla \"%s\" aplicada a %s", r.Nombre, rel)
		}
		b := strings.ReplaceAll(op.Plantillas[tipo], "{ruta}", rel)
		b = aEOL(strings.ReplaceAll(strings.TrimRight(b, "\r\n"), "{extra}", extra), eol)
		if final {
			gFinal, nomFinal = append(gFinal, b), append(nomFinal, rel)
		} else {
			gLugar, nomLugar = append(gLugar, b), append(nomLugar, rel)
		}
	}
	ultimoID++
	nueva := a
	if len(gLugar) > 0 {
		nueva, err = escribirBloques(cfg, gLugar, a, ultimoID)
		if err != nil {
			return a, err
		}
		for _, n := range nomLugar {
			logf("Agregado: %s", n)
		}
	}
	if len(gFinal) > 0 {
		if _, err = escribirBloques(cfg, gFinal, anclaFinal, ultimoID); err != nil {
			return nueva, err
		}
		for _, n := range nomFinal {
			logf("Agregado al final del cfg: %s", n)
		}
	}
	return nueva, nil
}

func listarO3D(dir string) map[string]int64 { return listarArchivos(dir, ".o3d") }

func listarArchivos(dir, ext string) map[string]int64 {
	res := map[string]int64{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(p), ext) {
			if info, e := d.Info(); e == nil {
				// "firma" del archivo: cambia si cambia el tamaño o la fecha (0 = vacío)
				if info.Size() > 0 {
					res[p] = info.ModTime().UnixNano() ^ (info.Size() << 1)
				} else {
					res[p] = 0
				}
			}
		}
		return nil
	})
	return res
}

// Indica si escribir después de la línea i quedaría en medio del bloque de una malla
func enMedioDeBloque(lineas []string, i int) bool {
	for j := i + 1; j < len(lineas); j++ {
		t := strings.TrimSpace(lineas[j])
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "[") || strings.HasPrefix(t, "---") {
			return false
		}
		for _, p := range prefijosComentario {
			if strings.HasPrefix(t, p) {
				return false
			}
		}
		return true
	}
	return false
}

// ---------- texturas ----------
var extsImg = [][]byte{[]byte(".bmp"), []byte(".dds"), []byte(".tga"), []byte(".png"), []byte(".jpg"), []byte(".jpeg")}

// Lee los nombres de textura guardados dentro del .o3d (cadena con un byte de largo adelante)
func texturasDeO3D(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// minúsculas solo ASCII, así no cambia el largo (los .o3d son binarios)
	low := make([]byte, len(b))
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		low[i] = c
	}
	vistos := map[string]bool{}
	var res []string
	for _, e := range extsImg {
		off := 0
		for {
			i := bytes.Index(low[off:], e)
			if i < 0 {
				break
			}
			fin := off + i + len(e)
			off += i + 1
			mejor := ""
			for L := len(e) + 1; L <= 255; L++ {
				ini := fin - L
				if ini < 1 {
					break
				}
				c := b[ini]
				if c < 0x20 || c == 0x7f || strings.IndexByte(":*?\"<>|", c) >= 0 {
					break
				}
				if int(b[ini-1]) == L {
					mejor = deANSI(b[ini:fin])
				}
			}
			if mejor != "" && !vistos[strings.ToLower(mejor)] {
				vistos[strings.ToLower(mejor)] = true
				res = append(res, mejor)
			}
		}
	}
	return res, nil
}

var indiceTex struct {
	raiz  string
	mapa  map[string]string
	hecho time.Time
}

func esImagen(nombre string) bool {
	n := strings.ToLower(nombre)
	for _, e := range extsImg {
		if strings.HasSuffix(n, string(e)) {
			return true
		}
	}
	return false
}

func buscarTextura(vehicles, busDir, nombre string) string {
	clave := strings.ToLower(nombre)
	if indiceTex.raiz == vehicles && indiceTex.mapa != nil {
		if p, ok := indiceTex.mapa[clave]; ok {
			return p
		}
		if time.Since(indiceTex.hecho) < time.Minute {
			return ""
		}
	}
	logf("Buscando texturas en %s ...", vehicles)
	m := map[string]string{}
	filepath.WalkDir(vehicles, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.EqualFold(p, busDir) {
				return filepath.SkipDir
			}
			return nil
		}
		if esImagen(d.Name()) {
			k := strings.ToLower(d.Name())
			if _, ok := m[k]; !ok {
				m[k] = p
			}
		}
		return nil
	})
	indiceTex.raiz, indiceTex.mapa, indiceTex.hecho = vehicles, m, time.Now()
	return m[clave]
}

func copiar(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0644)
}

func existe(p string) bool { _, err := os.Stat(p); return err == nil }

// Busca la carpeta texture del colectivo (sin importar mayúsculas)
func carpetaTexture(busDir string) string {
	if ents, err := os.ReadDir(busDir); err == nil {
		for _, e := range ents {
			if e.IsDir() && strings.EqualFold(e.Name(), "texture") {
				return filepath.Join(busDir, e.Name())
			}
		}
	}
	return filepath.Join(busDir, "texture")
}

// ---------- medidas de imágenes ----------
func medidasImagen(p string) (int, int, error) {
	f, err := os.Open(p)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	h := make([]byte, 32)
	n, _ := f.Read(h)
	h = h[:n]
	le32 := func(o int) int { return int(h[o]) | int(h[o+1])<<8 | int(h[o+2])<<16 | int(h[o+3])<<24 }
	switch strings.ToLower(filepath.Ext(p)) {
	case ".bmp":
		if n >= 26 && h[0] == 'B' && h[1] == 'M' {
			w, al := int(int32(le32(18))), int(int32(le32(22)))
			if al < 0 {
				al = -al
			}
			return w, al, nil
		}
	case ".dds":
		if n >= 20 && string(h[:4]) == "DDS " {
			return le32(16), le32(12), nil
		}
	case ".tga":
		if n >= 16 {
			return int(h[12]) | int(h[13])<<8, int(h[14]) | int(h[15])<<8, nil
		}
	case ".png", ".jpg", ".jpeg":
		f.Seek(0, 0)
		c, _, err := image.DecodeConfig(f)
		if err == nil {
			return c.Width, c.Height, nil
		}
	}
	return 0, 0, errors.New("formato no reconocido")
}

func esPotencia2(n int) bool { return n > 0 && n&(n-1) == 0 }

// Devuelve un aviso si la textura tiene medidas problemáticas, o "" si está bien
func avisoMedidas(p, nombre string) string {
	w, h, err := medidasImagen(p)
	if err != nil || w <= 0 || h <= 0 {
		return ""
	}
	if !esPotencia2(w) || !esPotencia2(h) {
		return fmt.Sprintf("%s mide %dx%d: no es potencia de 2 (128, 256, 512, 1024, 2048...), puede verse mal o ir lento", nombre, w, h)
	}
	if w > 4096 || h > 4096 {
		return fmt.Sprintf("%s mide %dx%d: es muy grande, puede dar tirones", nombre, w, h)
	}
	return ""
}

var avisadas = map[string]bool{}

// ---------- texturas ----------
func rutasTexturas(cfg string) (busDir, texDir, vehicles, globalTex string) {
	busDir = filepath.Dir(filepath.Dir(cfg))
	texDir = carpetaTexture(busDir)
	vehicles = filepath.Dir(busDir)
	globalTex = filepath.Join(filepath.Dir(vehicles), "Texture")
	return
}

// Busca la textura en la carpeta texture del colectivo y en la carpeta Texture general de OMSI
func texturaPresente(nombre, texDir, globalTex string) (string, bool) {
	rel := strings.ReplaceAll(nombre, "\\", string(os.PathSeparator))
	for _, d := range []string{texDir, globalTex} {
		if p := filepath.Join(d, rel); existe(p) {
			return p, true
		}
	}
	return "", false
}

func copiarConExtras(src, dst string) error {
	if err := copiar(src, dst); err != nil {
		return err
	}
	for _, ext := range []string{".cfg", ".surf"} {
		if existe(src+ext) && !existe(dst+ext) {
			if copiar(src+ext, dst+ext) == nil {
				logf("   + %s%s", filepath.Base(dst), ext)
			}
		}
	}
	return nil
}

// Revisa que las texturas de cada .o3d estén en la carpeta texture del colectivo;
// si falta alguna, la busca en los demás colectivos de Vehicles y la copia.
// También avisa si alguna tiene medidas problemáticas.
func revisarTexturas(cfg string, o3ds []string) {
	busDir, texDir, vehicles, globalTex := rutasTexturas(cfg)
	for _, o := range o3ds {
		nombres, err := texturasDeO3D(o)
		if err != nil {
			logf("No se pudo leer %s: %v", filepath.Base(o), err)
			continue
		}
		if len(nombres) == 0 {
			logf("%s: no se encontraron nombres de textura adentro (¿está encriptado?).", filepath.Base(o))
			continue
		}
		for _, n := range nombres {
			rel := strings.ReplaceAll(n, "\\", string(os.PathSeparator))
			actual, ok := texturaPresente(n, texDir, globalTex)
			if !ok {
				src := buscarTextura(vehicles, busDir, filepath.Base(rel))
				if src == "" {
					logf("FALTA textura %s (de %s) y no está en ningún colectivo de Vehicles.", n, filepath.Base(o))
					continue
				}
				dst := filepath.Join(texDir, rel)
				if err := copiarConExtras(src, dst); err != nil {
					logf("No se pudo copiar %s: %v", n, err)
					continue
				}
				desde, _ := filepath.Rel(vehicles, src)
				logf("Textura copiada: %s  (desde %s)", n, desde)
				actual = dst
			}
			if k := strings.ToLower(actual); !avisadas[k] {
				avisadas[k] = true
				if aviso := avisoMedidas(actual, n); aviso != "" {
					logf("OJO: %s", aviso)
				}
			}
		}
	}
}

// ---------- revisión completa del cfg ----------
type faltante struct{ Nombre, Src, Dst string }

type usoTex struct {
	Nombre string
	Usos   []string
}

func generarInforme(cfg, dirVigilada string) (string, []faltante, error) {
	raw, err := os.ReadFile(cfg)
	if err != nil {
		return "", nil, err
	}
	lineas := partirLineas(raw)
	modelDir := filepath.Dir(cfg)
	busDir, texDir, vehicles, globalTex := rutasTexturas(cfg)
	sep := string(os.PathSeparator)
	aRuta := func(rel string) string { return filepath.Join(modelDir, strings.ReplaceAll(rel, "\\", sep)) }

	var rotas []string
	usadas := map[string]bool{}
	var o3dsCfg []string
	for i, l := range lineas {
		if tagsMalla[tagDe(l)] && i+1 < len(lineas) {
			rel := strings.TrimSpace(textoLinea(lineas[i+1]))
			if rel == "" {
				continue
			}
			if existe(aRuta(rel)) {
				if k := strings.ToLower(rel); !usadas[k] {
					usadas[k] = true
					o3dsCfg = append(o3dsCfg, rel)
				}
			} else {
				rotas = append(rotas, fmt.Sprintf("línea %d: %s", i+2, rel))
			}
		}
	}
	// .o3d de la carpeta que no están cargados en el cfg
	ya := existentes(lineas)
	var sinCargar []string
	raiz := dirVigilada
	if raiz == "" {
		raiz = modelDir
	}
	for p := range listarO3D(raiz) {
		rel, err := filepath.Rel(modelDir, p)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		rel = strings.ReplaceAll(rel, "/", "\\")
		if !ya[normBytes(aANSI(rel))] {
			sinCargar = append(sinCargar, rel)
		}
	}
	sort.Strings(sinCargar)
	// texturas usadas: las de los [matl...] del cfg y las de adentro de cada .o3d
	tex := map[string]*usoTex{}
	var orden []string
	anotar := func(nombre, donde string) {
		k := strings.ToLower(nombre)
		u := tex[k]
		if u == nil {
			u = &usoTex{Nombre: nombre}
			tex[k] = u
			orden = append(orden, k)
		}
		if len(u.Usos) < 3 {
			u.Usos = append(u.Usos, donde)
		}
	}
	for i, l := range lineas {
		if strings.HasPrefix(tagDe(l), "[matl") && i+1 < len(lineas) {
			t := strings.TrimSpace(textoLinea(lineas[i+1]))
			if esImagen(t) {
				anotar(t, fmt.Sprintf("cfg línea %d", i+2))
			}
		}
	}
	for _, rel := range o3dsCfg {
		if nombres, err := texturasDeO3D(aRuta(rel)); err == nil {
			for _, n := range nombres {
				anotar(n, rel)
			}
		}
	}
	var faltan []faltante
	var textoFalt, medidas []string
	for _, k := range orden {
		u := tex[k]
		actual, ok := texturaPresente(u.Nombre, texDir, globalTex)
		if ok {
			if aviso := avisoMedidas(actual, u.Nombre); aviso != "" {
				medidas = append(medidas, aviso)
			}
			continue
		}
		f := faltante{Nombre: u.Nombre, Dst: filepath.Join(texDir, strings.ReplaceAll(u.Nombre, "\\", sep))}
		f.Src = buscarTextura(vehicles, busDir, filepath.Base(strings.ReplaceAll(u.Nombre, "\\", sep)))
		linea := fmt.Sprintf("%s   (usada en: %s)", u.Nombre, strings.Join(u.Usos, ", "))
		if f.Src != "" {
			d, _ := filepath.Rel(vehicles, f.Src)
			linea += "   -> se puede copiar desde " + d
		} else {
			linea += "   -> no está en ningún colectivo de Vehicles"
		}
		textoFalt = append(textoFalt, linea)
		faltan = append(faltan, f)
	}
	// nombres sospechosos y texturas sin usar
	var raros, sinUso []string
	usadasBase := map[string]bool{}
	for _, k := range orden {
		u := tex[k]
		usadasBase[strings.ToLower(filepath.Base(strings.ReplaceAll(u.Nombre, "\\", sep)))] = true
		if strings.ContainsAny(u.Nombre, " ") {
			raros = append(raros, fmt.Sprintf("%s: tiene espacios en el nombre (conviene evitarlos)", u.Nombre))
		}
		if actual, ok := texturaPresente(u.Nombre, texDir, globalTex); ok {
			real := filepath.Base(actual)
			pedido := filepath.Base(strings.ReplaceAll(u.Nombre, "\\", sep))
			if real != pedido {
				raros = append(raros, fmt.Sprintf("%s: en el disco se llama %s (mayúsculas/minúsculas distintas)", u.Nombre, real))
			}
		}
	}
	if texDir != "" {
		filepath.WalkDir(texDir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !esImagen(d.Name()) {
				return nil
			}
			if !usadasBase[strings.ToLower(d.Name())] {
				rel, _ := filepath.Rel(texDir, p)
				sinUso = append(sinUso, rel)
			}
			return nil
		})
	}
	sort.Strings(raros)
	sort.Strings(sinUso)
	// peso estimado de las texturas en memoria de video
	type pt struct {
		n string
		b int64
	}
	var pts []pt
	var totalTex int64
	for _, k := range orden {
		if actual, ok := texturaPresente(tex[k].Nombre, texDir, globalTex); ok {
			if by := bytesVideo(actual); by > 0 {
				pts = append(pts, pt{tex[k].Nombre, by})
				totalTex += by
			}
		}
	}
	sort.Slice(pts, func(i, j int) bool { return pts[i].b > pts[j].b })
	pesoTex := []string{fmt.Sprintf("Memoria de video estimada de todas las texturas usadas: %.0f MB (con mipmaps, sin comprimir; los .dds pesan menos)", float64(totalTex)/1048576)}
	for i, p := range pts {
		if i >= 8 {
			break
		}
		pesoTex = append(pesoTex, fmt.Sprintf("%s: %.1f MB", p.n, float64(p.b)/1048576))
	}
	hz := revisarEstructura(lineas, aRuta, cargarVariables(busDir))
	repetidas, bloquesMal, matlMal, archMal := hz.Repetidas, hz.Bloques, hz.Matls, hz.Archivos
	sort.Strings(repetidas)
	var pesadas []string
	for i, p := range hz.Pesadas {
		if i >= 10 || p.Tri < 15000 {
			break
		}
		pesadas = append(pesadas, fmt.Sprintf("%s: %d triángulos", p.Rel, p.Tri))
	}
	pesadas = append([]string{fmt.Sprintf("Total de triángulos de todas las mallas cargadas: %d", hz.TotalTri)}, pesadas...)
	var b strings.Builder
	sec := func(titulo string, items []string, vacio string) {
		fmt.Fprintf(&b, "%s (%d)\r\n", titulo, len(items))
		if len(items) == 0 {
			fmt.Fprintf(&b, "   %s\r\n", vacio)
		}
		for _, it := range items {
			fmt.Fprintf(&b, "   %s\r\n", it)
		}
		b.WriteString("\r\n")
	}
	fmt.Fprintf(&b, "REVISIÓN DE %s\r\nMallas válidas: %d   |   Texturas distintas usadas: %d\r\n\r\n", cfg, len(o3dsCfg), len(tex))
	sec("1) MALLAS DEL CFG CUYO .o3d NO EXISTE", rotas, "Todo bien: no hay referencias rotas.")
	sec("2) .o3d EN LA CARPETA QUE NO ESTÁN CARGADOS EN EL CFG", sinCargar, "Todo bien: están todos cargados.")
	sec("3) TEXTURAS QUE FALTAN", textoFalt, "Todo bien: no falta ninguna textura.")
	sec("4) TEXTURAS CON MEDIDAS PROBLEMÁTICAS", medidas, "Todo bien: todas son potencia de 2 y de tamaño razonable.")
	sec("5) MALLAS CARGADAS MÁS DE UNA VEZ", repetidas, "Todo bien: no hay mallas repetidas.")
	sec("6) BLOQUES MAL ARMADOS ([mesh], [illumination_interior], etiquetas)", bloquesMal, "Todo bien: todos los bloques están completos.")
	sec("7) [matl] CON PROBLEMAS (falta textura o número, material que no existe en el .o3d)", matlMal, "Todo bien: los [matl] son coherentes con los .o3d.")
	sec("8) ARCHIVOS .o3d DAÑADOS O VACÍOS", archMal, "Todo bien: los .o3d se pueden leer.")
	sec("9) NOMBRES DE TEXTURA SOSPECHOSOS", raros, "Todo bien: los nombres coinciden con los archivos.")
	sec("10) TEXTURAS EN LA CARPETA texture QUE NINGÚN .o3d NI [matl] USA (solo informativo, no se borra nada)", sinUso, "Todo bien: todas se usan.")
	sec("11) POSIBLE ERROR DE EXTERIOR / INTERIOR (según el nombre de la malla)", hz.Ilum, "Todo bien: no hay nombres que contradigan el tipo de bloque.")
	sec("12) MATERIALES SIN TEXTURA", hz.SinTex, "Todo bien: todos los materiales tienen textura o un [matl] que la pone.")
	sec("13) PESO DE LAS MALLAS (las más pesadas, desde 15.000 triángulos)", pesadas, "")
	sec("14) PESO ESTIMADO DE LAS TEXTURAS", pesoTex, "")
	return b.String(), faltan, nil
}

// Copia las texturas faltantes que se encontraron en otros colectivos
func copiarFaltantes(fs []faltante) int {
	n := 0
	for _, f := range fs {
		if f.Src == "" {
			continue
		}
		if err := copiarConExtras(f.Src, f.Dst); err != nil {
			logf("No se pudo copiar %s: %v", f.Nombre, err)
			continue
		}
		logf("Textura copiada: %s", f.Nombre)
		n++
	}
	return n
}
