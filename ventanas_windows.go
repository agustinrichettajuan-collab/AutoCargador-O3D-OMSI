package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	idInfCopiar  = 301
	idInfCerrar  = 302
	idInfGuardar = 303

	idRlLista  = 311
	idRlNombre = 312
	idRlActiva = 313
	idRlClaves = 314
	idRlTipo   = 315
	idRlDonde  = 316
	idRlExtra  = 317
	idRlNueva  = 318
	idRlElim   = 319
	idRlGuarda = 320
	idRlCancel = 321
)

func cerrarPopup(h uintptr) {
	pEnableWindow.Call(hMain, 1)
	pDestroyWindow.Call(h)
	hPopup = 0
	pSetForeground.Call(hMain)
}

func abrirPopup(clase, titulo string, ancho, alto uintptr) uintptr {
	h, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(u16(clase))), uintptr(unsafe.Pointer(u16(titulo))),
		wsCaptionSys|wsVisible, sc(70), sc(30), sc(ancho), sc(alto), hMain, 0, hInst, 0)
	pEnableWindow.Call(hMain, 0)
	hPopup = h
	pSetForeground.Call(h)
	return h
}

// ---------- deshacer ----------
func deshacerGUI() {
	a, err := deshacer(false)
	if err == errCfgCambio {
		r, _, _ := pMessageBox.Call(hMain, uintptr(unsafe.Pointer(u16("El cfg se modificó después de la última carga (por ejemplo, lo editaste a mano).\n\nSi deshacés ahora, se pierden esos cambios. ¿Restaurar de todas formas?"))),
			uintptr(unsafe.Pointer(u16("Deshacer última carga"))), 0x4|0x30) // MB_YESNO | MB_ICONWARNING
		if r != 6 {
			return
		}
		a, err = deshacer(true)
	}
	if err != nil {
		mensaje("No se pudo deshacer: " + err.Error())
		return
	}
	anclaActual = a
	mostrarAncla()
	guardarOpciones()
	logf("Se deshizo la última carga: el cfg volvió a como estaba antes.")
}

// ---------- informe del cfg ----------
var (
	hInf, hInfTxt, hInfCopiar uintptr
	faltantesInf              []faltante
	textoInf                  string
)

func abrirInforme() {
	cfg := leerTexto(hCfg)
	if st, err := os.Stat(cfg); err != nil || st.IsDir() {
		mensaje("Elegí el archivo .cfg del bus.")
		return
	}
	logf("Revisando el cfg...")
	txt, falt, err := generarInforme(cfg, leerTexto(hDir))
	if err != nil {
		mensaje("No se pudo revisar el cfg: " + err.Error())
		return
	}
	textoInf, faltantesInf = txt, falt
	hInf = abrirPopup("InformeCfg", "Revisión del cfg", 980, 720)
}

func disponiblesInf() int {
	n := 0
	for _, f := range faltantesInf {
		if f.Src != "" {
			n++
		}
	}
	return n
}

func actualizarBotonInf() {
	n := disponiblesInf()
	ponerTexto(hInfCopiar, fmt.Sprintf("Copiar las %d textura(s) que se encontraron en otros colectivos", n))
	en := uintptr(0)
	if n > 0 {
		en = 1
	}
	pEnableWindow.Call(hInfCopiar, en)
}

func infProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
	case wmCreate:
		hInfTxt = crearEn(hwnd, "EDIT", "", wsVScroll|esMultiline|esAutoVScroll|esReadOnly, 12, 12, 940, 600, 0, wsExClientEdge)
		pSendMessage.Call(hInfTxt, wmSetFont, fontMono, 1)
		pSendMessage.Call(hInfTxt, 0xC5, 0x7FFFFFF, 0) // EM_SETLIMITTEXT
		ponerTexto(hInfTxt, textoInf)
		hInfCopiar = crearEn(hwnd, "BUTTON", "", wsTabStop, 12, 624, 500, 34, idInfCopiar, 0)
		crearEn(hwnd, "BUTTON", "Guardar informe (.txt)", wsTabStop, 524, 624, 200, 34, idInfGuardar, 0)
		actualizarBotonInf()
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 832, 624, 120, 34, idInfCerrar, 0)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idInfCopiar:
			n := copiarFaltantes(faltantesInf)
			cfg := leerTexto(hCfg)
			if txt, falt, err := generarInforme(cfg, leerTexto(hDir)); err == nil {
				faltantesInf = falt
				ponerTexto(hInfTxt, txt)
				actualizarBotonInf()
			}
			pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16(fmt.Sprintf("Se copiaron %d textura(s) a la carpeta texture.", n)))),
				uintptr(unsafe.Pointer(u16("Revisión del cfg"))), 0x40)
		case idInfGuardar:
			guardarInforme(hwnd)
		case idInfCerrar, 2:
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

// ---------- editor de reglas ----------
var (
	hEd, hRlLista, hRlNombre, hRlActiva, hRlClaves, hRlTipo, hRlDonde, hRlExtra uintptr
	reglasEd                                                                    []regla
	selEd                                                                       = -1
	cargandoEd                                                                  bool
)

var tiposEd = []string{"", "exterior", "interior"}
var etiquetasTipoEd = []string{"El que elegí en pantalla", "Exterior ( -1 -1 -1 -1 )", "Interior ( 0 1 2 3 )"}
var dondeEd = []string{"lugar", "final"}

func indiceDe(lista []string, v string) uintptr {
	for i, x := range lista {
		if x == v {
			return uintptr(i)
		}
	}
	return 0
}

func abrirEditorReglas() {
	tiposEd = []string{"", "exterior", "interior"}
	etiquetasTipoEd = []string{"El que elegí en pantalla", "Exterior ( -1 -1 -1 -1 )", "Interior ( 0 1 2 3 )"}
	if b, err := os.ReadFile(rutaPlantillas()); err == nil {
		for _, n := range nombresPlantillas(parsearPlantillas(deANSI(b))) {
			tiposEd = append(tiposEd, n)
			etiquetasTipoEd = append(etiquetasTipoEd, "Plantilla propia: "+n)
		}
	}
	reglasEd = append([]regla(nil), reglas...)
	selEd = -1
	if len(reglasEd) > 0 {
		selEd = 0
	}
	hEd = abrirPopup("EditorReglas", "Reglas por palabra clave", 840, 640)
}

func edRefrescarLista() {
	pSendMessage.Call(hRlLista, 0x184, 0, 0) // LB_RESETCONTENT
	for _, r := range reglasEd {
		marca := "[ ]  "
		if r.Activa {
			marca = "[x]  "
		}
		pSendMessage.Call(hRlLista, lbAddString, 0, uintptr(unsafe.Pointer(u16(marca+r.Nombre))))
	}
	if selEd >= 0 {
		pSendMessage.Call(hRlLista, lbSetCurSel, uintptr(selEd), 0)
	}
}

func edCargarCampos() {
	cargandoEd = true
	defer func() { cargandoEd = false }()
	if selEd < 0 || selEd >= len(reglasEd) {
		ponerTexto(hRlNombre, "")
		ponerTexto(hRlClaves, "")
		ponerTexto(hRlExtra, "")
		pSendMessage.Call(hRlActiva, bmSetCheck, 0, 0)
		return
	}
	r := reglasEd[selEd]
	ponerTexto(hRlNombre, r.Nombre)
	ponerTexto(hRlClaves, r.Claves)
	ponerTexto(hRlExtra, strings.ReplaceAll(strings.ReplaceAll(r.Extra, "\r\n", "\n"), "\n", "\r\n"))
	c := uintptr(0)
	if r.Activa {
		c = 1
	}
	pSendMessage.Call(hRlActiva, bmSetCheck, c, 0)
	pSendMessage.Call(hRlTipo, 0x14E, indiceDe(tiposEd, r.Tipo), 0)   // CB_SETCURSEL
	pSendMessage.Call(hRlDonde, 0x14E, indiceDe(dondeEd, r.Donde), 0) // CB_SETCURSEL
}

func edGuardarCampos() {
	if selEd < 0 || selEd >= len(reglasEd) {
		return
	}
	r := &reglasEd[selEd]
	r.Nombre = strings.TrimSpace(leerTexto(hRlNombre))
	if r.Nombre == "" {
		r.Nombre = "(sin nombre)"
	}
	r.Claves = leerTexto(hRlClaves)
	r.Extra = leerTexto(hRlExtra)
	c, _, _ := pSendMessage.Call(hRlActiva, bmGetCheck, 0, 0)
	r.Activa = c == 1
	t, _, _ := pSendMessage.Call(hRlTipo, 0x147, 0, 0) // CB_GETCURSEL
	if int(t) >= 0 && int(t) < len(tiposEd) {
		r.Tipo = tiposEd[t]
	}
	d, _, _ := pSendMessage.Call(hRlDonde, 0x147, 0, 0)
	if int(d) >= 0 && int(d) < len(dondeEd) {
		r.Donde = dondeEd[d]
	}
}

func edProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
	case wmCreate:
		crearEn(hwnd, "STATIC", "Si el nombre del .o3d contiene alguna palabra clave, se le agrega el texto extra. Gana la primera regla activa que coincida.", 0, 12, 10, 810, 22, 0, 0)
		hRlLista = crearEn(hwnd, "LISTBOX", "", wsTabStop|wsVScroll|lbsNotify|lbsNoIntegral, 12, 44, 250, 490, idRlLista, wsExClientEdge)
		crearEn(hwnd, "STATIC", "Nombre de la regla", 0, 276, 44, 300, 20, 0, 0)
		hRlNombre = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll, 276, 64, 535, 26, idRlNombre, wsExClientEdge)
		hRlActiva = crearEn(hwnd, "BUTTON", "Regla activa", wsTabStop|bsAutoCheckbox, 276, 98, 300, 24, idRlActiva, 0)
		crearEn(hwnd, "STATIC", "Palabras clave (separadas por coma)", 0, 276, 130, 400, 20, 0, 0)
		hRlClaves = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll, 276, 150, 535, 26, idRlClaves, wsExClientEdge)
		crearEn(hwnd, "STATIC", "Tipo de bloque", 0, 276, 186, 250, 20, 0, 0)
		hRlTipo = crearEn(hwnd, "COMBOBOX", "", wsTabStop|wsVScroll|0x3, 276, 206, 255, 200, idRlTipo, 0) // CBS_DROPDOWNLIST
		crearEn(hwnd, "STATIC", "Dónde se escribe", 0, 556, 186, 250, 20, 0, 0)
		hRlDonde = crearEn(hwnd, "COMBOBOX", "", wsTabStop|wsVScroll|0x3, 556, 206, 255, 200, idRlDonde, 0)
		for _, t := range etiquetasTipoEd {
			pSendMessage.Call(hRlTipo, 0x143, 0, uintptr(unsafe.Pointer(u16(t)))) // CB_ADDSTRING
		}
		for _, t := range []string{"Debajo del lugar elegido", "Al final del cfg"} {
			pSendMessage.Call(hRlDonde, 0x143, 0, uintptr(unsafe.Pointer(u16(t))))
		}
		crearEn(hwnd, "STATIC", "Texto extra (se agrega después de [illumination_interior]):", 0, 276, 244, 535, 20, 0, 0)
		hRlExtra = crearEn(hwnd, "EDIT", "", wsTabStop|wsVScroll|esMultiline|esAutoVScroll|0x1000, 276, 266, 535, 268, idRlExtra, wsExClientEdge)
		pSendMessage.Call(hRlExtra, wmSetFont, fontMono, 1)
		crearEn(hwnd, "BUTTON", "Nueva regla", wsTabStop, 12, 548, 120, 34, idRlNueva, 0)
		crearEn(hwnd, "BUTTON", "Eliminar", wsTabStop, 142, 548, 120, 34, idRlElim, 0)
		crearEn(hwnd, "BUTTON", "Guardar y cerrar", wsTabStop, 531, 548, 150, 34, idRlGuarda, 0)
		crearEn(hwnd, "BUTTON", "Cancelar", wsTabStop, 691, 548, 120, 34, idRlCancel, 0)
		edRefrescarLista()
		edCargarCampos()
		return 0
	case wmCommand:
		id, notif := wParam&0xFFFF, (wParam>>16)&0xFFFF
		switch {
		case id == idRlLista && notif == 1:
			edGuardarCampos()
			i, _, _ := pSendMessage.Call(hRlLista, lbGetCurSel, 0, 0)
			selEd = int(int32(i))
			edRefrescarLista()
			edCargarCampos()
		case (id == idRlNombre && notif == 0x300) || (id == idRlActiva && notif == 0): // cambió el nombre o la casilla
			if !cargandoEd && selEd >= 0 {
				edGuardarCampos()
				edRefrescarLista()
			}
		case id == idRlNueva:
			edGuardarCampos()
			reglasEd = append(reglasEd, regla{Nombre: "Nueva regla", Activa: true, Donde: "lugar"})
			selEd = len(reglasEd) - 1
			edRefrescarLista()
			edCargarCampos()
		case id == idRlElim:
			if selEd >= 0 && selEd < len(reglasEd) {
				reglasEd = append(reglasEd[:selEd], reglasEd[selEd+1:]...)
				if selEd >= len(reglasEd) {
					selEd = len(reglasEd) - 1
				}
				edRefrescarLista()
				edCargarCampos()
			}
		case id == idRlGuarda:
			edGuardarCampos()
			reglas = append([]regla(nil), reglasEd...)
			guardarReglas()
			logf("Reglas guardadas (%d).", len(reglas))
			cerrarPopup(hwnd)
		case id == idRlCancel || id == 2:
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

// ---------- configuración del conversor .x -> .o3d ----------
const (
	idCvExeBtn = 331
	idCvProbar = 332
	idCvGuarda = 333
	idCvCancel = 334
	idCvExe    = 335
	idCvArgs   = 336
	idCvBuscar = 337
	idCvModoX  = 338
	idCvModoCl = 339
	idCvOp0    = 340 // 340..347
	idCvModoIn = 350
	idCvInv    = 351
	idCvPrev   = 352
)

var (
	hCv, hCvExe, hCvArgs, hCvModoX, hCvModoCl, hCvModoIn, hCvInv uintptr
	hCvOp                                                        [8]uintptr
)

var etiquetasXConv = []string{
	"Mostrar detalles en el registro",
	"Archivos separados (un .o3d por cada malla del .x)",
	"Quitar especular (brillo) de los materiales",
	"El .x viene con eje Z hacia arriba (Blender): corregir a Y arriba",
	"Optimizar materiales (unir los materiales iguales)",
	"Todas las normales hacia arriba",
	"Optimizar vértices (unir vértices repetidos)",
	"Ignorar la posición/rotación de los grupos (Frame) del .x",
}

func abrirConfigConversor() {
	hCv = abrirPopup("ConfigConversor", "Conversor de .x a .o3d", 800, 760)
}

func elegirUno(dueno uintptr, titulo, filtro string) string {
	buf := make([]uint16, 1024)
	f := utf16.Encode([]rune(filtro + "\x00"))
	ofn := openFileName{hwndOwner: dueno, lpstrFilter: &f[0], lpstrFile: &buf[0], nMaxFile: 1024,
		lpstrTitle: u16(titulo), flags: 0x1000 | 0x800 | 0x8}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileName.Call(uintptr(unsafe.Pointer(&ofn))); r != 0 {
		return syscall.UTF16ToString(buf)
	}
	return ""
}

func cvLeerUI() (exe, args, modo string, opts [8]bool) {
	modo = "interno"
	exe, args = strings.TrimSpace(leerTexto(hCvExe)), leerTexto(hCvArgs)
	if c, _, _ := pSendMessage.Call(hCvModoX, bmGetCheck, 0, 0); c == 1 {
		modo = "xconv"
	}
	if c, _, _ := pSendMessage.Call(hCvModoCl, bmGetCheck, 0, 0); c == 1 {
		modo = "cli"
	}
	for i := range opts {
		c, _, _ := pSendMessage.Call(hCvOp[i], bmGetCheck, 0, 0)
		opts[i] = c == 1
	}
	return
}

func cvProbar(hwnd uintptr) {
	exe, args, modo, opts := cvLeerUI()
	if modo != "interno" && !existe(exe) {
		pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16("Primero elegí el programa conversor."))), uintptr(unsafe.Pointer(u16("Probar conversor"))), 0x30)
		return
	}
	x := elegirUno(hwnd, "Elegí un .x para probar la conversión", "Archivos DirectX (*.x)\x00*.x\x00Todos\x00*.*\x00")
	if x == "" {
		return
	}
	invAnt := convInvertir
	c, _, _ := pSendMessage.Call(hCvInv, bmGetCheck, 0, 0)
	convInvertir = c == 1
	o3d, salida, err := ejecutarConversor(exe, args, modo, opts, x)
	convInvertir = invAnt
	msg := "Funcionó: se creó\n" + o3d
	icono := uintptr(0x40)
	if err != nil {
		msg = "No funcionó: " + err.Error()
		icono = 0x30
	}
	if salida != "" {
		msg += "\n\nSalida / registro del conversor:\n" + salida
	}
	pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16(msg))), uintptr(unsafe.Pointer(u16("Probar conversor"))), icono)
}

func cvProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
	case wmCreate:
		crearEn(hwnd, "STATIC", "Cuando aparezca un .x nuevo en la carpeta vigilada (modo automático), se convierte a .o3d con el mismo nombre y en la misma carpeta. Después el .o3d se carga en el cfg como siempre.", 0, 12, 12, 770, 44, 0, 0)
		hCvModoIn = crearEn(hwnd, "BUTTON", "Conversor integrado (recomendado): no necesita ningún otro programa. Lee .x en formato texto", wsTabStop|wsGroup|bsAutoRadio, 12, 62, 770, 24, idCvModoIn, 0)
		hCvModoX = crearEn(hwnd, "BUTTON", "Usar OmsiXConv.exe (el programa maneja su ventana solo)", wsTabStop|bsAutoRadio, 12, 88, 770, 24, idCvModoX, 0)
		hCvModoCl = crearEn(hwnd, "BUTTON", "Usar otro conversor de línea de comandos (argumentos abajo)", bsAutoRadio, 12, 114, 770, 24, idCvModoCl, 0)
		switch convModo {
		case "cli":
			pSendMessage.Call(hCvModoCl, bmSetCheck, 1, 0)
		case "xconv":
			pSendMessage.Call(hCvModoX, bmSetCheck, 1, 0)
		default:
			pSendMessage.Call(hCvModoIn, bmSetCheck, 1, 0)
		}
		crearEn(hwnd, "STATIC", "Programa externo (solo si no usás el integrado)", 0, 12, 148, 400, 20, 0, 0)
		exe := convExe
		if exe == "" {
			exe = buscarXConv(leerTexto(hCfg))
		}
		hCvExe = crearEn(hwnd, "EDIT", exe, wsTabStop|esAutoHScroll, 12, 170, 560, 26, idCvExe, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Elegir...", wsTabStop, 582, 169, 90, 28, idCvExeBtn, 0)
		crearEn(hwnd, "BUTTON", "Buscar solo", wsTabStop, 682, 169, 100, 28, idCvBuscar, 0)
		crearEn(hwnd, "BUTTON", "  Opciones de conversión  ", 0x7, 12, 208, 770, 252, 0, 0)
		for i := range hCvOp {
			hCvOp[i] = crearEn(hwnd, "BUTTON", etiquetasXConv[i], wsTabStop|bsAutoCheckbox, 28, uintptr(234+i*24), 740, 22, uintptr(idCvOp0+i), 0)
			if convOpts[i] {
				pSendMessage.Call(hCvOp[i], bmSetCheck, 1, 0)
			}
		}
		hCvInv = crearEn(hwnd, "BUTTON", "Invertir el sentido de las caras (usalo si el modelo se ve \"al revés\" en OMSI)", wsTabStop|bsAutoCheckbox, 28, 426, 740, 22, idCvInv, 0)
		if convInvertir {
			pSendMessage.Call(hCvInv, bmSetCheck, 1, 0)
		}
		crearEn(hwnd, "STATIC", "Argumentos (solo para otro conversor externo). Podés usar {x} {o3d} {carpeta} {nombre}; las comillas las ponés vos:", 0, 12, 470, 770, 20, 0, 0)
		hCvArgs = crearEn(hwnd, "EDIT", convArgs, wsTabStop|esAutoHScroll, 12, 492, 770, 26, idCvArgs, wsExClientEdge)
		crearEn(hwnd, "STATIC", "Usá \"Probar\" con un .x tuyo: se crea el .o3d al lado y se muestra el resumen (vértices, triángulos, materiales).", 0, 12, 528, 770, 40, 0, 0)
		crearEn(hwnd, "BUTTON", "Probar con un .x...", wsTabStop, 12, 580, 200, 34, idCvProbar, 0)
		crearEn(hwnd, "BUTTON", "Vista previa de un .x (no escribe nada)...", wsTabStop, 224, 580, 290, 34, idCvPrev, 0)
		crearEn(hwnd, "BUTTON", "Guardar y cerrar", wsTabStop, 500, 640, 150, 34, idCvGuarda, 0)
		crearEn(hwnd, "BUTTON", "Cancelar", wsTabStop, 660, 640, 122, 34, idCvCancel, 0)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idCvExeBtn:
			if p := elegirUno(hwnd, "Elegí el programa que convierte .x a .o3d", "Programas (*.exe)\x00*.exe\x00Todos\x00*.*\x00"); p != "" {
				ponerTexto(hCvExe, p)
			}
		case idCvBuscar:
			if p := buscarXConv(leerTexto(hCfg)); p != "" {
				ponerTexto(hCvExe, p)
			} else {
				pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16("No encontré OmsiXConv.exe junto al programa ni en la carpeta de OMSI. Elegilo con \"Elegir...\"."))), uintptr(unsafe.Pointer(u16("Buscar conversor"))), 0x40)
			}
		case idCvProbar:
			cvProbar(hwnd)
		case idCvPrev:
			_, _, _, opts := cvLeerUI()
			if x := elegirUno(hwnd, "Elegí un .x para ver qué trae", "Archivos DirectX (*.x)\x00*.x\x00Todos\x00*.*\x00"); x != "" {
				c, _, _ := pSendMessage.Call(hCvInv, bmGetCheck, 0, 0)
				txt, err := vistaPreviaX(x, opcionesNativo{Op: opts, Invertir: c == 1})
				if err != nil {
					txt = "No se pudo leer: " + err.Error()
				}
				if len(txt) > 3000 {
					txt = txt[:3000] + "\r\n..."
				}
				pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16(txt))), uintptr(unsafe.Pointer(u16("Vista previa del .x"))), 0x40)
			}
		case idCvGuarda:
			exe, args, modo, opts := cvLeerUI()
			convExe, convModo, convOpts = exe, modo, opts
			c, _, _ := pSendMessage.Call(hCvInv, bmGetCheck, 0, 0)
			convInvertir = c == 1
			if strings.TrimSpace(args) != "" {
				convArgs = args
			}
			guardarOpciones()
			logf("Conversor guardado: %s (modo %s)", convExe, convModo)
			cerrarPopup(hwnd)
		case idCvCancel, 2:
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

func guardarInforme(hwnd uintptr) {
	dir := "."
	if exe, err := os.Executable(); err == nil {
		dir = filepath.Dir(exe)
	}
	p := filepath.Join(dir, "Informe_cfg_"+time.Now().Format("2006-01-02_15-04-05")+".txt")
	if err := os.WriteFile(p, append([]byte{0xEF, 0xBB, 0xBF}, []byte(textoInf)...), 0644); err != nil {
		pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16("No se pudo guardar: "+err.Error()))), uintptr(unsafe.Pointer(u16("Guardar informe"))), 0x30)
		return
	}
	pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16("Informe guardado en:\n"+p))), uintptr(unsafe.Pointer(u16("Guardar informe"))), 0x40)
}
