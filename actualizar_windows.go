package main

import "unsafe"

func buscarActualizacion() {
	logf("Buscando actualizaciones...")
	r, err := ultimaVersion()
	if err != nil {
		mensaje("No se pudo buscar actualizaciones: " + err.Error())
		return
	}
	if !versionMayor(r.Tag, version) {
		pMessageBox.Call(hMain, uintptr(unsafe.Pointer(u16("Ya tenés la última versión ("+version+")."))), uintptr(unsafe.Pointer(u16("Actualizaciones"))), 0x40)
		return
	}
	url := r.urlExe()
	if url == "" {
		mensaje("Hay una versión nueva (" + r.Tag + ") pero no trae el .exe para descargar.")
		return
	}
	txt := "Hay una versión nueva: " + r.Tag + "\n(tenés " + version + ")\n\n"
	if r.Notas != "" {
		n := r.Notas
		if len(n) > 600 {
			n = n[:600] + "..."
		}
		txt += n + "\n\n"
	}
	txt += "¿Descargarla y reemplazar el programa ahora?"
	if ok, _, _ := pMessageBox.Call(hMain, uintptr(unsafe.Pointer(u16(txt))), uintptr(unsafe.Pointer(u16("Actualizaciones"))), 0x4|0x20); ok != 6 {
		return
	}
	logf("Descargando %s ...", r.Tag)
	if err := descargarYReemplazar(url); err != nil {
		mensaje("No se pudo actualizar: " + err.Error())
		return
	}
	logf("Actualizado a %s. Cerrá el programa y volvé a abrirlo.", r.Tag)
	pMessageBox.Call(hMain, uintptr(unsafe.Pointer(u16("Listo: se actualizó a "+r.Tag+".\n\nCerrá el programa y volvé a abrirlo para usar la versión nueva."))), uintptr(unsafe.Pointer(u16("Actualizaciones"))), 0x40)
}
