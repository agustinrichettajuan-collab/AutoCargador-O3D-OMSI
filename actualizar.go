package main

// Versión y búsqueda de actualizaciones en GitHub (sin dependencias de Windows).
// version y repo se completan al compilar en GitHub Actions:
//   -X main.version=v1.2.3 -X main.repo=usuario/repositorio

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Valores por defecto para compilaciones hechas a mano; GitHub Actions los pisa con -X.
var (
	version = "v1.0.3"
	repo    = "agustinrichettajuan-collab/AutoCargador-O3D-OMSI"
)

type infoRelease struct {
	Tag     string `json:"tag_name"`
	Notas   string `json:"body"`
	Activos []struct {
		Nombre string `json:"name"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

func partesVersion(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(strings.ToLower(v)), "v")
	var r []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(strings.TrimFunc(p, func(c rune) bool { return c < '0' || c > '9' }))
		if err != nil {
			n = 0
		}
		r = append(r, n)
	}
	return r
}

// true si nueva > actual
func versionMayor(nueva, actual string) bool {
	a, b := partesVersion(nueva), partesVersion(actual)
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func ultimaVersion() (*infoRelease, error) {
	if repo == "" {
		return nil, errors.New("no hay repositorio configurado")
	}
	cli := &http.Client{Timeout: 15 * time.Second}
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+repo+"/releases/latest", nil)
	req.Header.Set("User-Agent", "AutoCargador-O3D-OMSI")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar con GitHub: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, errors.New("todavía no hay ninguna versión publicada en GitHub")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub respondió %s", resp.Status)
	}
	var r infoRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (r *infoRelease) urlExe() string {
	for _, a := range r.Activos {
		if strings.HasSuffix(strings.ToLower(a.Nombre), ".exe") {
			return a.URL
		}
	}
	return ""
}

// Descarga el .exe y reemplaza el programa actual (el viejo queda como .viejo hasta el próximo inicio).
func descargarYReemplazar(url string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cli := &http.Client{Timeout: 5 * time.Minute}
	resp, err := cli.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("la descarga falló: %s", resp.Status)
	}
	nuevo := exe + ".nuevo"
	f, err := os.Create(nuevo)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, resp.Body)
	f.Close()
	if err != nil || n < 500000 {
		os.Remove(nuevo)
		if err == nil {
			err = errors.New("el archivo descargado es demasiado chico, se descarta")
		}
		return err
	}
	viejo := exe + ".viejo"
	os.Remove(viejo)
	if err := os.Rename(exe, viejo); err != nil {
		os.Remove(nuevo)
		return err
	}
	if err := os.Rename(nuevo, exe); err != nil {
		os.Rename(viejo, exe) // volver atrás
		return err
	}
	return nil
}

func limpiarViejo() {
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe + ".viejo")
	}
}
