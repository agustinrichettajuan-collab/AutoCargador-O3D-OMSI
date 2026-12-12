package main

// Herramientas extra (sin dependencias de Windows): plantillas propias, renombrar mallas,
// respaldos, historial y perfiles.

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ---------- plantillas propias ----------
// Archivo de texto con secciones:   @Nombre   y debajo el bloque, usando {ruta} y {extra}
const plantillasEjemplo = `# Plantillas propias de bloques para el cfg.
# Cada plantilla empieza con una línea  @Nombre  y sigue hasta la próxima @.
# Usá {ruta} para la ruta del .o3d y {extra} para el texto extra de la regla.
# Después, en "Editar reglas", elegí esa plantilla en "Tipo de bloque".
# Las líneas que empiezan con # se ignoran. Borrá este ejemplo o cambialo.

@Vidrio
[mesh]
{ruta}

[illumination_interior]
-1 -1 -1 -1
{extra}

---
`

func parsearPlantillas(txt string) map[string]string {
	res := map[string]string{}
	var nombre string
	var cuerpo []string
	cerrar := func() {
		if nombre != "" {
			res[nombre] = strings.Trim(strings.Join(cuerpo, "\r\n"), "\r\n")
		}
	}
	for _, l := range strings.Split(strings.ReplaceAll(txt, "\r", ""), "\n") {
		if strings.HasPrefix(l, "@") {
			cerrar()
			nombre = strings.TrimSpace(l[1:])
			low := strings.ToLower(nombre)
			if low == "exterior" || low == "interior" {
				nombre = "" // esos nombres ya existen
			}
			cuerpo = nil
			continue
		}
		if strings.HasPrefix(l, "#") && nombre == "" {
			continue
		}
		if nombre != "" {
			cuerpo = append(cuerpo, l)
		}
	}
	cerrar()
	return res
}

func nombresPlantillas(m map[string]string) []string {
	var r []string
	for k := range m {
		r = append(r, k)
	}
	sort.Strings(r)
	return r
}

// ---------- renombrar una malla ----------
// Cambia la ruta en todas las líneas [mesh] / [collision_mesh] / [shadow_mesh] que la usan.
// Si renombrarArchivo, también renombra el .o3d en el disco.
func renombrarMalla(cfg, viejo, nuevo string, renombrarArchivo bool, lugar ancla) (int, error) {
	viejo, nuevo = strings.TrimSpace(viejo), strings.TrimSpace(nuevo)
	if viejo == "" || nuevo == "" {
		return 0, errors.New("falta el nombre viejo o el nuevo")
	}
	if !strings.HasSuffix(strings.ToLower(nuevo), ".o3d") {
		nuevo += ".o3d"
	}
	raw, err := os.ReadFile(cfg)
	if err != nil {
		return 0, err
	}
	lineas := partirLineas(raw)
	clave := strings.ToLower(strings.ReplaceAll(viejo, "/", "\\"))
	var idx []int
	for i, l := range lineas {
		if tagsMalla[tagDe(l)] && i+1 < len(lineas) {
			if strings.ToLower(strings.TrimSpace(textoLinea(lineas[i+1]))) == clave {
				idx = append(idx, i+1)
			}
		}
	}
	if len(idx) == 0 {
		return 0, errors.New("esa malla no está en el cfg")
	}
	viejo = strings.TrimSpace(textoLinea(lineas[idx[0]])) // tal como está escrita en el cfg
	base := filepath.Dir(cfg)
	sep := string(os.PathSeparator)
	if renombrarArchivo {
		a := filepath.Join(base, strings.ReplaceAll(viejo, "\\", sep))
		b := filepath.Join(base, strings.ReplaceAll(nuevo, "\\", sep))
		if !existe(a) {
			return 0, errors.New("el archivo " + viejo + " no existe en el disco")
		}
		if existe(b) && !strings.EqualFold(a, b) {
			return 0, errors.New("ya existe un archivo con el nombre nuevo")
		}
		if err := os.Rename(a, b); err != nil {
			return 0, err
		}
	}
	var out bytes.Buffer
	cambiar := map[int]bool{}
	for _, i := range idx {
		cambiar[i] = true
	}
	for i, l := range lineas {
		if !cambiar[i] {
			out.Write(l)
			continue
		}
		fin := ""
		if t := bytes.TrimRight(l, "\r\n"); len(t) < len(l) {
			fin = string(l[len(t):])
		}
		out.Write(aANSI(nuevo + fin))
	}
	bak := cfg + ".bak_" + time.Now().Format("20060102_150405")
	os.WriteFile(bak, raw, 0644)
	if err := os.WriteFile(cfg, out.Bytes(), 0644); err != nil {
		return 0, err
	}
	ultimoID++
	historial = append(historial, instantanea{ultimoID, cfg, raw, append([]byte(nil), out.Bytes()...), lugar, time.Now(), fmt.Sprintf("renombrada %s -> %s", viejo, nuevo)})
	return len(idx), nil
}

// ---------- respaldos ----------
func crearRespaldo(carpeta, destino string) (string, error) {
	if err := os.MkdirAll(destino, 0755); err != nil {
		return "", err
	}
	nombre := filepath.Base(filepath.Dir(carpeta)) + "_" + filepath.Base(carpeta) + "_" + time.Now().Format("2006-01-02_15-04-05") + ".zip"
	p := filepath.Join(destino, nombre)
	f, err := os.Create(p)
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(f)
	err = filepath.WalkDir(carpeta, func(ruta string, d os.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(carpeta, ruta)
		w, err := zw.Create(strings.ReplaceAll(rel, string(os.PathSeparator), "/"))
		if err != nil {
			return err
		}
		in, err := os.Open(ruta)
		if err != nil {
			return nil
		}
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
	if e2 := zw.Close(); err == nil {
		err = e2
	}
	if e2 := f.Close(); err == nil {
		err = e2
	}
	if err != nil {
		os.Remove(p)
		return "", err
	}
	return p, nil
}

// Extrae el zip sobre la carpeta (pisa los archivos que existan). Devuelve cuántos archivos restauró.
func restaurarRespaldo(zipPath, carpeta string) (int, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return 0, err
	}
	defer zr.Close()
	n := 0
	raiz, _ := filepath.Abs(carpeta)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		dst := filepath.Join(raiz, filepath.FromSlash(f.Name))
		if rel, err := filepath.Rel(raiz, dst); err != nil || strings.HasPrefix(rel, "..") {
			continue // ruta peligrosa
		}
		os.MkdirAll(filepath.Dir(dst), 0755)
		in, err := f.Open()
		if err != nil {
			return n, err
		}
		out, err := os.Create(dst)
		if err != nil {
			in.Close()
			return n, err
		}
		_, err = io.Copy(out, in)
		in.Close()
		out.Close()
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// ---------- historial de cargas ----------
type entradaHistorial struct {
	ID    int
	Texto string
}

func listarHistorial() []entradaHistorial {
	var r []entradaHistorial
	visto := map[int]bool{}
	for i := len(historial) - 1; i >= 0; i-- {
		h := historial[i]
		if visto[h.id] {
			continue
		}
		visto[h.id] = true
		r = append(r, entradaHistorial{h.id, h.hora.Format("15:04:05") + "  " + h.detalle})
	}
	return r
}

// ---------- perfiles ----------
func listarPerfiles(dir string) []string {
	es, _ := os.ReadDir(dir)
	var r []string
	for _, e := range es {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".txt") {
			r = append(r, strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		}
	}
	sort.Strings(r)
	return r
}

func nombrePerfilValido(n string) string {
	return strings.TrimSpace(limpiarNombre(n))
}

func parsearOpciones(txt string) map[string]string {
	op := map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(txt, "\r", ""), "\n") {
		if k, v, ok := strings.Cut(l, "="); ok {
			op[k] = v
		}
	}
	return op
}

// ---------- comparar dos .o3d ----------
func compararO3D(a, b string) (string, error) {
	ra, oka, err := leerResumenO3D(a)
	if err != nil {
		return "", fmt.Errorf("%s: %v", filepath.Base(a), err)
	}
	rb, okb, err := leerResumenO3D(b)
	if err != nil {
		return "", fmt.Errorf("%s: %v", filepath.Base(b), err)
	}
	if !oka || !okb {
		return "", errors.New("solo se pueden comparar .o3d de OMSI 2 (versión 7) sin encriptar")
	}
	var s strings.Builder
	dif := 0
	fila := func(nombre, x, y string) {
		marca := "   "
		if x != y {
			marca = " ≠ "
			dif++
		}
		fmt.Fprintf(&s, "%-34s %-26s%s%s\r\n", nombre, x, marca, y)
	}
	fmt.Fprintf(&s, "A: %s\r\nB: %s\r\n\r\n", a, b)
	fmt.Fprintf(&s, "%-34s %-26s   %s\r\n", "", "A", "B")
	fila("Vértices", fmt.Sprint(ra.Vertices), fmt.Sprint(rb.Vertices))
	fila("Triángulos", fmt.Sprint(ra.Triangulos), fmt.Sprint(rb.Triangulos))
	fila("Materiales", fmt.Sprint(len(ra.Mats)), fmt.Sprint(len(rb.Mats)))
	for k, e := range []string{"X", "Y", "Z"} {
		fila("Tamaño en "+e, fmt.Sprintf("%.3f  (%.3f a %.3f)", ra.Max[k]-ra.Min[k], ra.Min[k], ra.Max[k]), fmt.Sprintf("%.3f  (%.3f a %.3f)", rb.Max[k]-rb.Min[k], rb.Min[k], rb.Max[k]))
	}
	fila("Caras coherentes con las normales", fmt.Sprintf("%.0f %%", ra.CarasOK*100), fmt.Sprintf("%.0f %%", rb.CarasOK*100))
	n := len(ra.Mats)
	if len(rb.Mats) > n {
		n = len(rb.Mats)
	}
	for i := 0; i < n; i++ {
		desc := func(r resumenO3D) string {
			if i >= len(r.Mats) {
				return "(no existe)"
			}
			m := r.Mats[i]
			return fmt.Sprintf("%s | dif %.2f %.2f %.2f %.2f | esp %.2f %.2f %.2f | emi %.2f %.2f %.2f | pot %.1f | %d tri", m.Tex, m.Dif[0], m.Dif[1], m.Dif[2], m.Dif[3], m.Esp[0], m.Esp[1], m.Esp[2], m.Emi[0], m.Emi[1], m.Emi[2], m.Pot, r.TrisPorMat[i])
		}
		x, y := desc(ra), desc(rb)
		marca := "   "
		if x != y {
			marca = " ≠ "
			dif++
		}
		fmt.Fprintf(&s, "\r\nMaterial %d%s\r\n   A: %s\r\n   B: %s\r\n", i, marca, x, y)
	}
	if dif == 0 {
		s.WriteString("\r\nLos dos .o3d son equivalentes en todo lo que se compara.\r\n")
	} else {
		fmt.Fprintf(&s, "\r\nHay %d diferencia(s) (marcadas con ≠).\r\n", dif)
	}
	s.WriteString("\r\nNota: \"Caras coherentes\" cerca de 100 %% = el sentido de las caras coincide con las normales; cerca de 0 %% = el modelo está con las caras al revés.\r\n")
	return s.String(), nil
}

// ---------- buscar en el cfg ----------
func buscarEnCfg(cfg, texto string) ([]string, error) {
	raw, err := os.ReadFile(cfg)
	if err != nil {
		return nil, err
	}
	texto = strings.ToLower(strings.TrimSpace(texto))
	if texto == "" {
		return nil, errors.New("escribí qué buscar")
	}
	var res []string
	for i, l := range partirLineas(raw) {
		t := strings.TrimSpace(textoLinea(l))
		if strings.Contains(strings.ToLower(t), texto) {
			res = append(res, fmt.Sprintf("línea %d:  %s", i+1, t))
			if len(res) >= 1000 {
				break
			}
		}
	}
	return res, nil
}
