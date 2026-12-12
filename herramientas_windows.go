package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"
)

var (
	sonidoActivo bool
	pMessageBeep = user32.NewProc("MessageBeep")
)

const (
	idHeSonido  = 407
	idHeCerrar  = 408
	idHePerf    = 401
	idHeHist    = 402
	idHeRen     = 403
	idHeResp    = 404
	idHeRestau  = 405
	idHePlant   = 406
	idPfLista   = 410
	idPfNombre  = 411
	idPfGuardar = 412
	idPfCargar  = 413
	idPfElim    = 414
	idPfCerrar  = 415
	idHiLista   = 420
	idHiDeshace = 421
	idHiCerrar  = 422
	idRnViejo   = 430
	idRnElegir  = 431
	idRnNuevo   = 432
	idRnArchivo = 433
	idRnHacer   = 434
	idRnCerrar  = 435
)

func dirExe() string {
	exe, _ := os.Executable()
	return filepath.Dir(exe)
}

func rutaBaseExe() string {
	exe, _ := os.Executable()
	return strings.TrimSuffix(exe, filepath.Ext(exe))
}

func rutaPlantillas() string { return rutaBaseExe() + "_plantillas.txt" }
func rutaPerfiles() string   { return rutaBaseExe() + "_perfiles" }
func rutaRespaldos() string  { return filepath.Join(dirExe(), "Respaldos") }

func avisarSonido() {
	if sonidoActivo {
		pMessageBeep.Call(0x40)
	}
}

func cfgValido() (string, bool) {
	cfg := leerTexto(hCfg)
	if st, err := os.Stat(cfg); err != nil || st.IsDir() {
		mensaje("Elegí primero el archivo .cfg del bus.")
		return "", false
	}
	return cfg, true
}

func info(hwnd uintptr, titulo, texto string, icono uintptr) {
	pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16(texto))), uintptr(unsafe.Pointer(u16(titulo))), icono)
}

func preguntar(hwnd uintptr, titulo, texto string) bool {
	r, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16(texto))), uintptr(unsafe.Pointer(u16(titulo))), 0x4|0x20)
	return r == 6
}

// ---------- ventana principal de herramientas ----------
var hHeSonido uintptr

func abrirHerramientas() {
	abrirPopup("Herramientas", "Herramientas", 560, 500)
}

func heProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case wmCreate:
		crearEn(hwnd, "STATIC", "Cada herramienta abre su propia ventana. Todas usan el cfg que está elegido en la ventana principal.", 0, 12, 10, 520, 40, 0, 0)
		crearEn(hwnd, "BUTTON", "Perfiles de colectivo (guardar y cambiar de bus)...", wsTabStop, 12, 56, 520, 36, idHePerf, 0)
		crearEn(hwnd, "BUTTON", "Historial de cargas (deshacer cualquiera)...", wsTabStop, 12, 98, 520, 36, idHeHist, 0)
		crearEn(hwnd, "BUTTON", "Renombrar una malla y actualizar el cfg...", wsTabStop, 12, 140, 520, 36, idHeRen, 0)
		crearEn(hwnd, "BUTTON", "Crear respaldo de la carpeta del cfg (model)", wsTabStop, 12, 182, 520, 36, idHeResp, 0)
		crearEn(hwnd, "BUTTON", "Restaurar un respaldo...", wsTabStop, 12, 224, 520, 36, idHeRestau, 0)
		crearEn(hwnd, "BUTTON", "Plantillas propias de bloques (abre el Bloc de notas)...", wsTabStop, 12, 266, 520, 36, idHePlant, 0)
		hHeSonido = crearEn(hwnd, "BUTTON", "Avisar con un sonido cuando se carga o convierte algo (modo automático)", wsTabStop|bsAutoCheckbox, 12, 316, 520, 26, idHeSonido, 0)
		if sonidoActivo {
			pSendMessage.Call(hHeSonido, bmSetCheck, 1, 0)
		}
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 412, 414, 120, 34, idHeCerrar, 0)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idHeSonido:
			c, _, _ := pSendMessage.Call(hHeSonido, bmGetCheck, 0, 0)
			sonidoActivo = c == 1
			guardarOpciones()
		case idHePerf:
			cerrarPopup(hwnd)
			abrirPerfiles()
		case idHeHist:
			cerrarPopup(hwnd)
			abrirHistorial()
		case idHeRen:
			if _, ok := cfgValido(); ok {
				cerrarPopup(hwnd)
				abrirRenombrar()
			}
		case idHeResp:
			if cfg, ok := cfgValido(); ok {
				carpeta := filepath.Dir(cfg)
				if p, err := crearRespaldo(carpeta, rutaRespaldos()); err != nil {
					info(hwnd, "Respaldo", "No se pudo crear el respaldo: "+err.Error(), 0x30)
				} else {
					logf("Respaldo creado: %s", p)
					info(hwnd, "Respaldo", "Respaldo creado en:\n"+p, 0x40)
				}
			}
		case idHeRestau:
			if cfg, ok := cfgValido(); ok {
				z := elegirUno(hwnd, "Elegí el respaldo (.zip) a restaurar", "Respaldos (*.zip)\x00*.zip\x00Todos\x00*.*\x00")
				if z == "" {
					break
				}
				carpeta := filepath.Dir(cfg)
				if !preguntar(hwnd, "Restaurar respaldo", "Se van a pisar los archivos de:\n"+carpeta+"\n\ncon los del respaldo:\n"+z+"\n\n¿Seguro?") {
					break
				}
				if n, err := restaurarRespaldo(z, carpeta); err != nil {
					info(hwnd, "Restaurar respaldo", "No se pudo restaurar: "+err.Error(), 0x30)
				} else {
					logf("Respaldo restaurado: %d archivo(s).", n)
					info(hwnd, "Restaurar respaldo", fmt.Sprintf("Listo: se restauraron %d archivo(s).", n), 0x40)
				}
			}
		case idHePlant:
			if _, err := os.Stat(rutaPlantillas()); err != nil {
				os.WriteFile(rutaPlantillas(), []byte(strings.ReplaceAll(plantillasEjemplo, "\n", "\r\n")), 0644)
			}
			exec.Command("notepad.exe", rutaPlantillas()).Start()
			info(hwnd, "Plantillas propias", "Se abrió el archivo de plantillas en el Bloc de notas.\n\nGuardalo y después, en \"Editar reglas\", elegí la plantilla en \"Tipo de bloque\".", 0x40)
		case idHeCerrar, 2:
			cerrarPopup(hwnd)
		}
		return 0
	case 0x138, 0x135:
		pSetBkColor.Call(wParam, colorBlanco)
		return brochaBlanca
	case wmClose:
		cerrarPopup(hwnd)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

// ---------- perfiles ----------
var hPfLista, hPfNombre uintptr
var perfilesLista []string

func abrirPerfiles() { abrirPopup("Perfiles", "Perfiles de colectivo", 560, 520) }

func pfRefrescar() {
	pSendMessage.Call(hPfLista, 0x184, 0, 0)
	perfilesLista = listarPerfiles(rutaPerfiles())
	for _, p := range perfilesLista {
		pSendMessage.Call(hPfLista, lbAddString, 0, uintptr(unsafe.Pointer(u16(p))))
	}
}

func pfSeleccionado() string {
	i, _, _ := pSendMessage.Call(hPfLista, lbGetCurSel, 0, 0)
	if int(i) >= 0 && int(i) < len(perfilesLista) {
		return perfilesLista[i]
	}
	return ""
}

func pfProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case wmCreate:
		crearEn(hwnd, "STATIC", "Un perfil guarda el cfg, la carpeta, el lugar de escritura, el tipo y las opciones. Guardá uno por cada colectivo y cambiá entre ellos.", 0, 12, 10, 520, 44, 0, 0)
		hPfLista = crearEn(hwnd, "LISTBOX", "", wsTabStop|wsVScroll|lbsNotify|lbsNoIntegral, 12, 60, 520, 250, idPfLista, wsExClientEdge)
		crearEn(hwnd, "STATIC", "Nombre del perfil (por ejemplo Ottaviano):", 0, 12, 322, 400, 20, 0, 0)
		hPfNombre = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll, 12, 344, 520, 26, idPfNombre, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Guardar la configuración actual con ese nombre", wsTabStop, 12, 380, 520, 34, idPfGuardar, 0)
		crearEn(hwnd, "BUTTON", "Cargar el perfil seleccionado", wsTabStop, 12, 420, 250, 34, idPfCargar, 0)
		crearEn(hwnd, "BUTTON", "Eliminar el seleccionado", wsTabStop, 272, 420, 150, 34, idPfElim, 0)
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 432, 420, 100, 34, idPfCerrar, 0)
		pfRefrescar()
		return 0
	case wmCommand:
		id, notif := wParam&0xFFFF, wParam>>16
		switch {
		case id == idPfLista && notif == 1:
			if n := pfSeleccionado(); n != "" {
				ponerTexto(hPfNombre, n)
			}
		case id == idPfGuardar:
			n := nombrePerfilValido(leerTexto(hPfNombre))
			if n == "" {
				info(hwnd, "Perfiles", "Escribí un nombre para el perfil.", 0x30)
				break
			}
			os.MkdirAll(rutaPerfiles(), 0755)
			guardarOpciones()
			if err := os.WriteFile(filepath.Join(rutaPerfiles(), n+".txt"), []byte(textoOpciones()), 0644); err != nil {
				info(hwnd, "Perfiles", "No se pudo guardar: "+err.Error(), 0x30)
				break
			}
			logf("Perfil guardado: %s", n)
			pfRefrescar()
		case id == idPfCargar:
			n := pfSeleccionado()
			if n == "" {
				info(hwnd, "Perfiles", "Elegí un perfil de la lista.", 0x30)
				break
			}
			if activo {
				info(hwnd, "Perfiles", "Detené la vigilancia automática antes de cambiar de perfil.", 0x30)
				break
			}
			b, err := os.ReadFile(filepath.Join(rutaPerfiles(), n+".txt"))
			if err != nil {
				info(hwnd, "Perfiles", "No se pudo leer el perfil: "+err.Error(), 0x30)
				break
			}
			aplicarOpciones(parsearOpciones(string(b)))
			guardarOpciones()
			logf("Perfil cargado: %s", n)
			cerrarPopup(hwnd)
		case id == idPfElim:
			if n := pfSeleccionado(); n != "" && preguntar(hwnd, "Perfiles", "¿Eliminar el perfil \""+n+"\"?") {
				os.Remove(filepath.Join(rutaPerfiles(), n+".txt"))
				pfRefrescar()
			}
		case id == idPfCerrar || id == 2:
			cerrarPopup(hwnd)
		}
		return 0
	case 0x138, 0x135:
		pSetBkColor.Call(wParam, colorBlanco)
		return brochaBlanca
	case wmClose:
		cerrarPopup(hwnd)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

// ---------- historial ----------
var hHiLista uintptr
var historialVista []entradaHistorial

func abrirHistorial() { abrirPopup("HistorialCargas", "Historial de cargas", 640, 480) }

func hiProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case wmCreate:
		crearEn(hwnd, "STATIC", "Cargas hechas desde que abriste el programa (la más nueva arriba). Podés deshacer la que elijas y todas las que vinieron después.", 0, 12, 10, 600, 44, 0, 0)
		hHiLista = crearEn(hwnd, "LISTBOX", "", wsTabStop|wsVScroll|lbsNotify|lbsNoIntegral, 12, 60, 600, 290, idHiLista, wsExClientEdge)
		historialVista = listarHistorial()
		for _, h := range historialVista {
			pSendMessage.Call(hHiLista, lbAddString, 0, uintptr(unsafe.Pointer(u16(h.Texto))))
		}
		if len(historialVista) == 0 {
			pSendMessage.Call(hHiLista, lbAddString, 0, uintptr(unsafe.Pointer(u16("(todavía no hay cargas)"))))
		}
		crearEn(hwnd, "BUTTON", "Deshacer la seleccionada y las posteriores", wsTabStop, 12, 364, 360, 34, idHiDeshace, 0)
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 492, 364, 120, 34, idHiCerrar, 0)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idHiDeshace:
			i, _, _ := pSendMessage.Call(hHiLista, lbGetCurSel, 0, 0)
			if int(i) < 0 || int(i) >= len(historialVista) {
				info(hwnd, "Historial", "Elegí una carga de la lista.", 0x30)
				break
			}
			e := historialVista[i]
			if !preguntar(hwnd, "Historial", "Se va a deshacer:\n"+e.Texto+"\n\ny todo lo cargado después. ¿Seguro?") {
				break
			}
			a, err := deshacerHasta(e.ID, false)
			if err == errCfgCambio {
				if !preguntar(hwnd, "Historial", "El cfg se modificó después de esa carga (por ejemplo, lo editaste a mano). Si deshacés ahora, se pierden esos cambios.\n\n¿Restaurar de todas formas?") {
					break
				}
				a, err = deshacerHasta(e.ID, true)
			}
			if err != nil {
				info(hwnd, "Historial", "No se pudo deshacer: "+err.Error(), 0x30)
				break
			}
			anclaActual = a
			mostrarAncla()
			guardarOpciones()
			logf("Se deshizo: %s", e.Texto)
			cerrarPopup(hwnd)
		case idHiCerrar, 2:
			cerrarPopup(hwnd)
		}
		return 0
	case 0x138, 0x135:
		pSetBkColor.Call(wParam, colorBlanco)
		return brochaBlanca
	case wmClose:
		cerrarPopup(hwnd)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

// ---------- renombrar malla ----------
var hRnViejo, hRnNuevo, hRnArchivo uintptr

func abrirRenombrar() { abrirPopup("RenombrarMalla", "Renombrar una malla", 640, 380) }

func rnProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case wmCreate:
		crearEn(hwnd, "STATIC", "Cambia el nombre de una malla en el cfg (en todos los lugares donde aparece) y, si querés, también el archivo .o3d.", 0, 12, 10, 600, 40, 0, 0)
		crearEn(hwnd, "STATIC", "Malla actual (como está escrita en el cfg, por ejemplo Ottaviano\\Colectivo.o3d):", 0, 12, 56, 600, 20, 0, 0)
		hRnViejo = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll, 12, 78, 500, 26, idRnViejo, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Elegir .o3d...", wsTabStop, 520, 77, 92, 28, idRnElegir, 0)
		crearEn(hwnd, "STATIC", "Nombre nuevo (si no ponés carpeta, queda en la misma):", 0, 12, 120, 600, 20, 0, 0)
		hRnNuevo = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll, 12, 142, 600, 26, idRnNuevo, wsExClientEdge)
		hRnArchivo = crearEn(hwnd, "BUTTON", "Renombrar también el archivo .o3d en el disco", wsTabStop|bsAutoCheckbox, 12, 184, 600, 26, idRnArchivo, 0)
		pSendMessage.Call(hRnArchivo, bmSetCheck, 1, 0)
		crearEn(hwnd, "BUTTON", "Renombrar", wsTabStop, 12, 290, 160, 36, idRnHacer, 0)
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 492, 290, 120, 36, idRnCerrar, 0)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idRnElegir:
			cfg := leerTexto(hCfg)
			if p := elegirUno(hwnd, "Elegí el .o3d a renombrar", "Mallas (*.o3d)\x00*.o3d\x00Todos\x00*.*\x00"); p != "" {
				if rel, err := filepath.Rel(filepath.Dir(cfg), p); err == nil && !strings.HasPrefix(rel, "..") {
					ponerTexto(hRnViejo, strings.ReplaceAll(rel, "/", "\\"))
				} else {
					info(hwnd, "Renombrar", "Ese archivo está fuera de la carpeta del cfg.", 0x30)
				}
			}
		case idRnHacer:
			cfg := leerTexto(hCfg)
			viejo, nuevo := strings.TrimSpace(leerTexto(hRnViejo)), strings.TrimSpace(leerTexto(hRnNuevo))
			if viejo == "" || nuevo == "" {
				info(hwnd, "Renombrar", "Completá la malla actual y el nombre nuevo.", 0x30)
				break
			}
			if !strings.Contains(nuevo, "\\") && strings.Contains(viejo, "\\") {
				nuevo = viejo[:strings.LastIndex(viejo, "\\")+1] + nuevo
			}
			c, _, _ := pSendMessage.Call(hRnArchivo, bmGetCheck, 0, 0)
			n, err := renombrarMalla(cfg, viejo, nuevo, c == 1, anclaActual)
			if err != nil {
				info(hwnd, "Renombrar", "No se pudo renombrar: "+err.Error(), 0x30)
				break
			}
			logf("Renombrada: %s -> %s (%d lugar(es) del cfg)", viejo, nuevo, n)
			info(hwnd, "Renombrar", fmt.Sprintf("Listo: se cambió en %d lugar(es) del cfg.\nSe puede deshacer desde \"Deshacer última carga\".", n), 0x40)
			cerrarPopup(hwnd)
		case idRnCerrar, 2:
			cerrarPopup(hwnd)
		}
		return 0
	case 0x138, 0x135:
		pSetBkColor.Call(wParam, colorBlanco)
		return brochaBlanca
	case wmClose:
		cerrarPopup(hwnd)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}
