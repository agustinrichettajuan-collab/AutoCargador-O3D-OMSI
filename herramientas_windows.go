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
	idHeComp    = 440
	idHeTexAj   = 441
	idHeTexCv   = 442
	idHeBuscar  = 443
	idBsTexto   = 444
	idBsBuscar  = 445
	idBsCerrar  = 446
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
	abrirPopup("Herramientas", "Herramientas", 570, 640)
}

func heProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
	case wmCreate:
		crearEn(hwnd, "STATIC", "Cada herramienta abre su propia ventana. Todas usan el cfg que está elegido en la ventana principal.", 0, 14, 10, 530, 36, 0, 0)
		filas := []struct {
			txt string
			id  uintptr
		}{
			{"Perfiles de colectivo: guardar y cambiar de bus", idHePerf},
			{"Historial de cargas: deshacer cualquiera", idHeHist},
			{"Renombrar una malla (cfg y archivo)", idHeRen},
			{"Buscar texto en el cfg", idHeBuscar},
			{"Comparar dos .o3d (por ejemplo el de OmsiXConv contra el mío)", idHeComp},
			{"Texturas: ajustar a potencia de 2 las de medidas malas", idHeTexAj},
			{"Texturas: convertir una imagen a BMP o PNG", idHeTexCv},
			{"Crear respaldo de la carpeta del cfg (model)", idHeResp},
			{"Restaurar un respaldo", idHeRestau},
			{"Plantillas propias de bloques (abre el Bloc de notas)", idHePlant},
		}
		for k, f := range filas {
			crearEn(hwnd, "BUTTON", f.txt, wsTabStop, 14, uintptr(52+k*42), 530, 36, f.id, 0)
		}
		hHeSonido = crearEn(hwnd, "BUTTON", "Avisar con un sonido cuando se carga o convierte algo (modo automático)", wsTabStop|bsAutoCheckbox, 14, 478, 530, 26, idHeSonido, 0)
		if sonidoActivo {
			pSendMessage.Call(hHeSonido, bmSetCheck, 1, 0)
		}
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 424, 520, 120, 36, idHeCerrar, 0)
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
		case idHeBuscar:
			if _, ok := cfgValido(); ok {
				cerrarPopup(hwnd)
				abrirBuscar()
			}
		case idHeComp:
			a := elegirUno(hwnd, "Elegí el primer .o3d (A)", "Mallas (*.o3d)\x00*.o3d\x00Todos\x00*.*\x00")
			if a == "" {
				break
			}
			b := elegirUno(hwnd, "Elegí el segundo .o3d (B)", "Mallas (*.o3d)\x00*.o3d\x00Todos\x00*.*\x00")
			if b == "" {
				break
			}
			txt, err := compararO3D(a, b)
			if err != nil {
				info(hwnd, "Comparar .o3d", "No se pudo comparar: "+err.Error(), 0x30)
				break
			}
			cerrarPopup(hwnd)
			abrirTexto("Comparación de .o3d", txt)
		case idHeTexAj:
			if cfg, ok := cfgValido(); ok {
				_, texDir, _, _ := rutasTexturas(cfg)
				if !preguntar(hwnd, "Ajustar texturas", "Se van a revisar las texturas de:\n"+texDir+"\n\ny las que no tengan medidas en potencia de 2 (256, 512, 1024...) se van a redimensionar.\nEl original se guarda como .orig.\nSolo funciona con .bmp, .png y .jpg (no .tga ni .dds).\n\n¿Seguir?") {
					break
				}
				res := ajustarTexturasMalas(texDir)
				txt := "No había texturas con medidas malas (o son .tga/.dds)."
				if len(res) > 0 {
					txt = strings.Join(res, "\r\n")
				}
				logf("Texturas ajustadas: %d", len(res))
				cerrarPopup(hwnd)
				abrirTexto("Texturas ajustadas", txt)
			}
		case idHeTexCv:
			p := elegirUno(hwnd, "Elegí la imagen a convertir", "Imágenes (*.png;*.jpg;*.jpeg;*.bmp)\x00*.png;*.jpg;*.jpeg;*.bmp\x00Todos\x00*.*\x00")
			if p == "" {
				break
			}
			r, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16("¿A qué formato la convierto?\n\nSí = BMP\nNo = PNG"))), uintptr(unsafe.Pointer(u16("Convertir imagen"))), 0x3|0x20)
			ext := ""
			switch r {
			case 6:
				ext = ".bmp"
			case 7:
				ext = ".png"
			}
			if ext == "" {
				break
			}
			if dst, err := convertirImagen(p, ext); err != nil {
				info(hwnd, "Convertir imagen", "No se pudo convertir: "+err.Error(), 0x30)
			} else {
				logf("Imagen convertida: %s", dst)
				info(hwnd, "Convertir imagen", "Se creó:\n"+dst, 0x40)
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
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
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
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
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
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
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

// ---------- buscar en el cfg ----------
var hBsTexto, hBsRes uintptr

func abrirBuscar() { abrirPopup("BuscarCfg", "Buscar en el cfg", 760, 600) }

func bsBuscar() {
	cfg := leerTexto(hCfg)
	res, err := buscarEnCfg(cfg, leerTexto(hBsTexto))
	switch {
	case err != nil:
		ponerTexto(hBsRes, err.Error())
	case len(res) == 0:
		ponerTexto(hBsRes, "No se encontró.")
	default:
		ponerTexto(hBsRes, fmt.Sprintf("%d resultado(s):\r\n\r\n%s", len(res), strings.Join(res, "\r\n")))
	}
}

func bsProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B:
		return dibujarBoton(lParam)
	case wmCreate:
		crearEn(hwnd, "STATIC", "Texto a buscar (ruta, nombre de textura, etiqueta...):", 0, 12, 10, 600, 20, 0, 0)
		hBsTexto = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll, 12, 32, 600, 26, idBsTexto, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Buscar", wsTabStop, 622, 31, 110, 28, idBsBuscar, 0)
		hBsRes = crearEn(hwnd, "EDIT", "", wsVScroll|esMultiline|esAutoVScroll|esReadOnly, 12, 72, 720, 440, 0, wsExClientEdge)
		pSendMessage.Call(hBsRes, wmSetFont, fontMono, 1)
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 612, 524, 120, 34, idBsCerrar, 0)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idBsBuscar:
			bsBuscar()
		case idBsCerrar, 2:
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
