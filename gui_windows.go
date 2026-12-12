package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pEnableWindow        = user32.NewProc("EnableWindow")
	pSetForeground       = user32.NewProc("SetForegroundWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pSendMessage         = user32.NewProc("SendMessageW")
	pSetWindowText       = user32.NewProc("SetWindowTextW")
	pGetWindowText       = user32.NewProc("GetWindowTextW")
	pGetWindowTextLen    = user32.NewProc("GetWindowTextLengthW")
	pSetTimer            = user32.NewProc("SetTimer")
	pKillTimer           = user32.NewProc("KillTimer")
	pMessageBox          = user32.NewProc("MessageBoxW")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pLoadIcon            = user32.NewProc("LoadIconW")
	pIsDialogMessage     = user32.NewProc("IsDialogMessageW")
	pGetModuleHandle     = kernel32.NewProc("GetModuleHandleW")
	pCreateFont          = gdi32.NewProc("CreateFontW")
	pGetOpenFileName     = comdlg32.NewProc("GetOpenFileNameW")
	pSHBrowseForFolder   = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromIDList = shell32.NewProc("SHGetPathFromIDListW")
	pDragAcceptFiles     = shell32.NewProc("DragAcceptFiles")
	pDragQueryFile       = shell32.NewProc("DragQueryFileW")
	pDragFinish          = shell32.NewProc("DragFinish")
	pCoInitializeEx      = ole32.NewProc("CoInitializeEx")
	pBeginPaint          = user32.NewProc("BeginPaint")
	pEndPaint            = user32.NewProc("EndPaint")
	pFillRect            = user32.NewProc("FillRect")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pAdjustWindowRectEx  = user32.NewProc("AdjustWindowRectEx")
	pInvalidateRect      = user32.NewProc("InvalidateRect")
	pSetTextColor        = gdi32.NewProc("SetTextColor")
	pSetBkMode           = gdi32.NewProc("SetBkMode")
	pSetBkColor          = gdi32.NewProc("SetBkColor")
	pTextOut             = gdi32.NewProc("TextOutW")
	pSelectObject        = gdi32.NewProc("SelectObject")
	pCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	pGetDeviceCaps       = gdi32.NewProc("GetDeviceCaps")
)

const (
	wsVisible       = 0x10000000
	wsChild         = 0x40000000
	wsTabStop       = 0x00010000
	wsGroup         = 0x00020000
	wsVScroll       = 0x00200000
	wsCaptionSys    = 0x00C80000 // WS_CAPTION | WS_SYSMENU
	wsMinimize      = 0x00020000
	wsExClientEdge  = 0x200
	esMultiline     = 0x4
	esAutoVScroll   = 0x40
	esAutoHScroll   = 0x80
	esReadOnly      = 0x800
	bsAutoCheckbox  = 0x3
	bsAutoRadio     = 0x9
	lbsNotify       = 0x1
	lbsNoIntegral   = 0x100
	wmCreate        = 0x1
	wmDestroy       = 0x2
	wmClose         = 0x10
	wmSetFont       = 0x30
	wmCommand       = 0x111
	wmTimer         = 0x113
	wmDropFiles     = 0x233
	wmGetTextLength = 0xE
	emSetSel        = 0xB1
	emReplaceSel    = 0xC2
	bmGetCheck      = 0xF0
	bmSetCheck      = 0xF1
	lbAddString     = 0x180
	lbSetCurSel     = 0x186
	lbGetCurSel     = 0x188

	idCfgBtn     = 101
	idDirBtn     = 102
	idStart      = 103
	idLugar      = 104
	idExt        = 105
	idInt        = 106
	idCheck      = 107
	idManual     = 108
	idLista      = 201
	idUsar       = 202
	idFinal      = 203
	idCancel     = 204
	idBuscar     = 205
	idBtnBus     = 206
	idAviso      = 207
	idCromo      = 109
	idConv       = 114
	idConvCfg    = 115
	idReglas     = 111
	idInforme    = 112
	idActualizar = 117
	idHerram     = 118
	idDeshacer   = 113
	idTex        = 110
)

var bloques = map[string]string{
	"exterior": "[mesh]\r\n{ruta}\r\n\r\n[illumination_interior]\r\n-1\r\n-1\r\n-1\r\n-1{extra}\r\n\r\n---",
	"interior": "[mesh]\r\n{ruta}\r\n\r\n[illumination_interior]\r\n0\r\n1\r\n2\r\n3{extra}\r\n\r\n---",
}

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msgT struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
	pad     [16]byte
}

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

// ---------- conversión .x -> .o3d ----------
type resultadoConv struct {
	x, o3d, salida string
	err            error
}

var (
	hConv                   uintptr
	convExe                 string
	convModo                = "interno" // "interno" = conversor propio, "xconv" = OmsiXConv.exe, "cli" = otro conversor
	convInvertir            bool
	convOpts                = [8]bool{false, true, true, false, true, false, true, false}
	convArgs                = "\"{x}\" \"{o3d}\""
	conocidosX, pendientesX map[string]int64
	convirtiendo            = map[string]bool{}
	canalConv               = make(chan resultadoConv, 32)
	avisadoSinConv          bool
)

// Ejecuta el conversor externo sobre un .x y comprueba que el .o3d quedó creado o actualizado
func ejecutarConversor(exe, plantilla, modo string, opts [8]bool, x string) (string, string, error) {
	base := strings.TrimSuffix(x, filepath.Ext(x))
	o3d := base + ".o3d"
	if modo == "interno" {
		return convertirNativo(x, o3d, opcionesNativo{Op: opts, Invertir: convInvertir})
	}
	if modo == "xconv" {
		inicio := time.Now()
		salida, err := convertirConOmsiXConv(exe, x, o3d, opts)
		if err != nil {
			return o3d, salida, err
		}
		if st, e := os.Stat(o3d); e != nil || st.ModTime().Before(inicio.Add(-3*time.Second)) || st.Size() == 0 {
			return o3d, salida, errors.New("OmsiXConv terminó, pero no se creó o actualizó el .o3d (mirá su registro en la salida)")
		}
		return o3d, salida, nil
	}
	r := strings.NewReplacer("{x}", x, "{o3d}", o3d, "{carpeta}", filepath.Dir(x), "{nombre}", filepath.Base(base))
	inicio := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe)
	cmd.Dir = filepath.Dir(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: "\"" + exe + "\" " + r.Replace(plantilla), CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	out, err := cmd.CombinedOutput()
	salida := strings.TrimSpace(deANSI(out))
	if len(salida) > 400 {
		salida = salida[:400] + "..."
	}
	if ctx.Err() != nil {
		return o3d, salida, errors.New("el conversor tardó más de 2 minutos y se canceló")
	}
	if err != nil {
		return o3d, salida, err
	}
	if st, e := os.Stat(o3d); e != nil || st.ModTime().Before(inicio.Add(-3*time.Second)) || st.Size() == 0 {
		return o3d, salida, errors.New("el conversor terminó sin error, pero no se creó o actualizó el .o3d esperado (revisá los argumentos)")
	}
	return o3d, salida, nil
}

func convActiva() bool {
	c, _, _ := pSendMessage.Call(hConv, bmGetCheck, 0, 0)
	return c == 1
}

// Atiende los resultados de conversiones terminadas y lanza las de los .x nuevos
func revisarConversion(dir string) {
	for hecho := false; !hecho; {
		select {
		case r := <-canalConv:
			delete(convirtiendo, r.x)
			nombre := filepath.Base(r.x)
			if r.err != nil {
				logf("ERROR al convertir %s: %v", nombre, r.err)
				if r.salida != "" {
					logf("   Salida del conversor: %s", r.salida)
				}
			} else {
				logf("Convertido: %s -> %s", nombre, filepath.Base(r.o3d))
				avisarSonido()
			}
		default:
			hecho = true
		}
	}
	if !convActiva() {
		return
	}
	if convModo != "interno" && (convExe == "" || !existe(convExe)) {
		if !avisadoSinConv {
			logf("Conversión .x activada, pero falta elegir el conversor (\"Configurar conversor...\").")
			avisadoSinConv = true
		}
		return
	}
	actuales := listarArchivos(dir, ".x")
	var listos []string
	for p, tam := range pendientesX {
		nuevo, ok := actuales[p]
		switch {
		case !ok:
			delete(pendientesX, p)
		case nuevo == tam && tam > 0:
			listos = append(listos, p)
			delete(pendientesX, p)
		default:
			pendientesX[p] = nuevo
		}
	}
	for p, tam := range actuales {
		if prev, ok := conocidosX[p]; !ok || prev != tam {
			if _, ok2 := pendientesX[p]; !ok2 && !contiene(listos, p) {
				pendientesX[p] = tam
			}
		}
	}
	conocidosX = actuales
	for _, x := range listos {
		if convirtiendo[x] {
			continue
		}
		convirtiendo[x] = true
		logf("Convirtiendo %s ...", filepath.Base(x))
		exe, args, modo, opts := convExe, convArgs, convModo, convOpts
		go func(x string) {
			o3d, salida, err := ejecutarConversor(exe, args, modo, opts, x)
			canalConv <- resultadoConv{x, o3d, salida, err}
		}(x)
	}
}

var (
	hInst, font                                           uintptr
	hMain, hCfg, hDir, hLugar, hExt, hInt, hCheck, hStart uintptr
	hPopup                                                uintptr
	reglas                                                []regla
	hSel, hLista                                          uintptr
	cbMain, cbSel                                         uintptr
	activo                                                bool
	anclaActual                                           ancla
	hCromo, hClaves, hTex                                 uintptr
	lineasSel                                             []string
	hBuscar, hAviso, fontMono                             uintptr
	conocidos, pendientes                                 map[string]int64
	fallidos                                              []string
)

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

// ---------- estilo visual ----------
var (
	dpi                                  uintptr = 96
	fontTitulo, fontSub, fontNegrita     uintptr
	brochaBlanca, brochaGris, brochaAzul uintptr
	hEstado                              uintptr
	vigilandoColor                       bool
)

const (
	colorAzul   = 0x5F3A1F // RGB(31,58,95) en formato BGR
	colorBlanco = 0xFFFFFF
	colorGris   = 0xF4F4F4
	colorVerde  = 0x327D2E
	colorTextoG = 0x707070
	altoBanner  = 70
)

func sc(v uintptr) uintptr { return v * dpi / 96 }

func crearFuente(puntos int, peso uintptr, nombre string) uintptr {
	alto := -(puntos * int(dpi) / 72)
	f, _, _ := pCreateFont.Call(uintptr(alto), 0, 0, 0, peso, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16(nombre))))
	return f
}

func iniciarEstilo() {
	dc, _, _ := pGetDC.Call(0)
	if d, _, _ := pGetDeviceCaps.Call(dc, 90); d > 0 { // LOGPIXELSY
		dpi = d
	}
	pReleaseDC.Call(0, dc)
	font = crearFuente(10, 400, "Segoe UI")
	fontNegrita = crearFuente(10, 600, "Segoe UI")
	fontTitulo = crearFuente(17, 600, "Segoe UI")
	fontSub = crearFuente(10, 400, "Segoe UI")
	fontMono = crearFuente(9, 400, "Consolas")
	brochaBlanca, _, _ = pCreateSolidBrush.Call(colorBlanco)
	brochaGris, _, _ = pCreateSolidBrush.Call(colorGris)
	brochaAzul, _, _ = pCreateSolidBrush.Call(colorAzul)
}

func pintarBanner(hwnd uintptr) {
	var ps [72]byte
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps[0])))
	r := [4]int32{0, 0, int32(sc(2000)), int32(sc(altoBanner))}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r[0])), brochaAzul)
	pSetBkMode.Call(hdc, 1)
	pSetTextColor.Call(hdc, colorBlanco)
	texto := func(f uintptr, x, y uintptr, t string) {
		pSelectObject.Call(hdc, f)
		w, _ := syscall.UTF16FromString(t)
		pTextOut.Call(hdc, sc(x), sc(y), uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)-1))
	}
	texto(fontTitulo, 20, 10, "Auto-cargador de .o3d")
	pSetTextColor.Call(hdc, 0xF0D8B8)
	texto(fontSub, 22, 42, "OMSI 2  ·  carga tus mallas en el cfg del colectivo, en orden y sin duplicar")
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps[0])))
}

// Colores de fondo de etiquetas, casillas y cuadros de solo lectura
func colorControl(msg, hdc, ctl uintptr) uintptr {
	if msg == 0x135 { // WM_CTLCOLORBTN
		return brochaBlanca
	}
	if ctl == hCfg || ctl == hDir || ctl == hLugar || ctl == hLog {
		pSetBkColor.Call(hdc, colorGris)
		return brochaGris
	}
	pSetBkColor.Call(hdc, colorBlanco)
	if ctl == hEstado {
		if vigilandoColor {
			pSetTextColor.Call(hdc, colorVerde)
		} else {
			pSetTextColor.Call(hdc, colorTextoG)
		}
	}
	return brochaBlanca
}

func ponerEstado(vigilando bool, texto string) {
	vigilandoColor = vigilando
	ponerTexto(hEstado, texto)
	pInvalidateRect.Call(hEstado, 0, 1)
}

func crearEn(padre uintptr, clase, texto string, estilo, x, y, w, h, id, ex uintptr) uintptr {
	if clase == "BUTTON" && estilo&0xF == 0 {
		estilo |= 0xB // BS_OWNERDRAW: botones planos dibujados por el programa
	}
	hw, _, _ := pCreateWindowEx.Call(ex, uintptr(unsafe.Pointer(u16(clase))), uintptr(unsafe.Pointer(u16(texto))),
		wsChild|wsVisible|estilo, sc(x), sc(y), sc(w), sc(h), padre, id, 0, 0)
	pSendMessage.Call(hw, wmSetFont, font, 1)
	return hw
}

func leerTexto(h uintptr) string {
	n, _, _ := pGetWindowTextLen.Call(h)
	buf := make([]uint16, n+1)
	pGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func ponerTexto(h uintptr, s string) { pSetWindowText.Call(h, uintptr(unsafe.Pointer(u16(s)))) }

func mensaje(texto string) {
	pMessageBox.Call(hMain, uintptr(unsafe.Pointer(u16(texto))), uintptr(unsafe.Pointer(u16("Auto-cargador .o3d"))), 0x30)
}

func logGUI(format string, a ...interface{}) {
	linea := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, a...) + "\r\n"
	if f, err := os.OpenFile(rutaBaseExe()+"_registro.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
		f.WriteString(time.Now().Format("2006-01-02 ") + linea)
		f.Close()
	}
	n, _, _ := pSendMessage.Call(hLog, wmGetTextLength, 0, 0)
	pSendMessage.Call(hLog, emSetSel, n, n)
	pSendMessage.Call(hLog, emReplaceSel, 0, uintptr(unsafe.Pointer(u16(linea))))
}

var hLog uintptr

func tipo() string {
	if c, _, _ := pSendMessage.Call(hInt, bmGetCheck, 0, 0); c == 1 {
		return "interior"
	}
	return "exterior"
}

func texturasActivas() bool {
	c, _, _ := pSendMessage.Call(hTex, bmGetCheck, 0, 0)
	return c == 1
}

func opcionesActuales() opciones {
	pl := map[string]string{}
	for k, v := range bloques {
		pl[k] = v
	}
	if b, err := os.ReadFile(rutaPlantillas()); err == nil {
		for k, v := range parsearPlantillas(deANSI(b)) {
			pl[k] = v
		}
	}
	op := opciones{Tipo: tipo(), Plantillas: pl}
	if c, _, _ := pSendMessage.Call(hCromo, bmGetCheck, 0, 0); c == 1 {
		op.Reglas = reglas
	}
	return op
}

func rutaReglas() string {
	exe, _ := os.Executable()
	return strings.TrimSuffix(exe, filepath.Ext(exe)) + "_reglas.txt"
}

func cargarReglas() {
	b, err := os.ReadFile(rutaReglas())
	if err != nil {
		reglas = reglasPorDefecto()
		return
	}
	reglas = parsearReglas(string(b))
}

func guardarReglas() {
	os.WriteFile(rutaReglas(), []byte(serializarReglas(reglas)), 0644)
}

func mostrarAncla() {
	if anclaActual.linea < 0 {
		ponerTexto(hLugar, "Al final del cfg")
		return
	}
	partes := strings.Split(anclaActual.contexto, "\n")
	ponerTexto(hLugar, fmt.Sprintf("Debajo de la línea %d:  %s", anclaActual.linea+1, strings.TrimSpace(partes[len(partes)-1])))
}

// ---------- opciones guardadas al lado del .exe ----------
func rutaOpciones() string {
	exe, _ := os.Executable()
	return strings.TrimSuffix(exe, filepath.Ext(exe)) + "_opciones.txt"
}

func cargarOpciones() {
	b, err := os.ReadFile(rutaOpciones())
	if err != nil {
		return
	}
	aplicarOpciones(parsearOpciones(string(b)))
}

// Aplica un conjunto de opciones guardadas (también se usa para cargar perfiles)
func aplicarOpciones(op map[string]string) {
	sonidoActivo = op["sonido"] == "1"
	ponerTexto(hCfg, op["cfg"])
	ponerTexto(hDir, op["carpeta"])
	if op["tipo"] == "interior" {
		pSendMessage.Call(hInt, bmSetCheck, 1, 0)
		pSendMessage.Call(hExt, bmSetCheck, 0, 0)
	} else {
		pSendMessage.Call(hInt, bmSetCheck, 0, 0)
		pSendMessage.Call(hExt, bmSetCheck, 1, 0)
	}
	if op["reglas"] == "0" || (op["reglas"] == "" && op["cromo"] == "0") {
		pSendMessage.Call(hCromo, bmSetCheck, 0, 0)
	} else {
		pSendMessage.Call(hCromo, bmSetCheck, 1, 0)
	}
	if op["texturas"] == "0" {
		pSendMessage.Call(hTex, bmSetCheck, 0, 0)
	} else {
		pSendMessage.Call(hTex, bmSetCheck, 1, 0)
	}
	anclaActual = anclaFinal
	if n, err := strconv.Atoi(op["ancla_linea"]); err == nil && n >= 0 {
		if ctx, err := strconv.Unquote(op["ancla_ctx"]); err == nil {
			anclaActual = ancla{n, ctx}
		}
	}
	if op["conv"] == "1" {
		pSendMessage.Call(hConv, bmSetCheck, 1, 0)
	}
	convExe = op["conv_exe"]
	if m := op["conv_modo"]; m == "cli" || m == "xconv" || m == "interno" {
		convModo = m
	}
	convInvertir = op["conv_inv"] == "1"
	if v := op["conv_opts"]; len(v) == len(convOpts) {
		for i := range convOpts {
			convOpts[i] = v[i] == '1'
		}
	}
	if v, ok := op["conv_args"]; ok && strings.TrimSpace(v) != "" {
		convArgs = v
	}
	mostrarAncla()
}

func optsComoTexto(o [8]bool) string {
	b := make([]byte, len(o))
	for i, v := range o {
		b[i] = '0'
		if v {
			b[i] = '1'
		}
	}
	return string(b)
}

func convFlag() int {
	if hConv != 0 && convActiva() {
		return 1
	}
	return 0
}

func guardarOpciones() {
	os.WriteFile(rutaOpciones(), []byte(textoOpciones()), 0644)
}

func textoOpciones() string {
	cromo, _, _ := pSendMessage.Call(hCromo, bmGetCheck, 0, 0)
	tex, _, _ := pSendMessage.Call(hTex, bmGetCheck, 0, 0)
	t := fmt.Sprintf("cfg=%s\ncarpeta=%s\ntipo=%s\nancla_linea=%d\nancla_ctx=%s\nreglas=%d\ntexturas=%d\nconv=%d\nconv_exe=%s\nconv_args=%s\nconv_modo=%s\nconv_inv=%d\nconv_opts=%s\nsonido=%d\n",
		leerTexto(hCfg), leerTexto(hDir), tipo(), anclaActual.linea, strconv.Quote(anclaActual.contexto), cromo, tex, convFlag(), convExe, convArgs, convModo, b2i(convInvertir), optsComoTexto(convOpts), b2i(sonidoActivo))
	return t
}

func ponerCfg(p string) {
	if p == leerTexto(hCfg) {
		return
	}
	ponerTexto(hCfg, p)
	if leerTexto(hDir) == "" {
		ponerTexto(hDir, filepath.Dir(p))
	}
	anclaActual = anclaFinal
	mostrarAncla()
	logf("Cfg elegido. Ahora elegí a partir de dónde escribir (\"Elegir lugar...\").")
	guardarOpciones()
}

// ---------- vigilancia ----------
func revisar() {
	revisarConversion(leerTexto(hDir))
	actuales := listarO3D(leerTexto(hDir))
	var listos []string
	for p, tam := range pendientes {
		nuevo, existe := actuales[p]
		switch {
		case !existe:
			delete(pendientes, p)
		case nuevo == tam && tam > 0:
			listos = append(listos, p)
			delete(pendientes, p)
		default:
			pendientes[p] = nuevo
		}
	}
	for p, tam := range actuales {
		if prev, ok := conocidos[p]; !ok || prev != tam {
			if _, ok2 := pendientes[p]; !ok2 && !contiene(listos, p) {
				pendientes[p] = tam
			}
		}
	}
	conocidos = actuales
	if len(listos) == 0 {
		return
	}
	sort.Slice(listos, func(i, j int) bool {
		a, _ := os.Stat(listos[i])
		b, _ := os.Stat(listos[j])
		if a == nil || b == nil {
			return listos[i] < listos[j]
		}
		return a.ModTime().Before(b.ModTime())
	})
	if texturasActivas() {
		revisarTexturas(leerTexto(hCfg), listos)
	}
	nueva, err := agregarA(leerTexto(hCfg), opcionesActuales(), anclaActual, listos)
	if err != nil {
		fallidos = append(fallidos, listos...)
		alternar()
		logf("No se escribió nada: %v", err)
		mensaje("No se escribió nada en el cfg: " + err.Error() +
			".\n\nElegí de nuevo el lugar con \"Elegir lugar...\" y volvé a iniciar; los .o3d pendientes se cargan al iniciar.")
		return
	}
	if nueva != anclaActual {
		anclaActual = nueva
		mostrarAncla()
		guardarOpciones()
	}
	avisarSonido()
}

func contiene(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func alternar() {
	if activo {
		activo = false
		pKillTimer.Call(hMain, 1)
		ponerTexto(hStart, "Automático: iniciar vigilancia")
		ponerEstado(false, "●  Detenido")
		logf("Vigilancia detenida.")
		return
	}
	cfg, dir := leerTexto(hCfg), leerTexto(hDir)
	if st, err := os.Stat(cfg); err != nil || st.IsDir() {
		mensaje("Elegí el archivo .cfg del bus.")
		return
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		mensaje("Elegí la carpeta a vigilar.")
		return
	}
	guardarOpciones()
	actuales := listarO3D(dir)
	if c, _, _ := pSendMessage.Call(hCheck, bmGetCheck, 0, 0); c == 1 {
		conocidos, pendientes = map[string]int64{}, actuales
	} else {
		conocidos, pendientes = actuales, map[string]int64{}
		for _, p := range fallidos {
			if tam, ok := actuales[p]; ok {
				pendientes[p] = tam
			}
		}
	}
	fallidos = nil
	conocidosX, pendientesX = listarArchivos(dir, ".x"), map[string]int64{}
	avisadoSinConv = false
	activo = true
	pSetTimer.Call(hMain, 1, 2000, 0)
	ponerTexto(hStart, "Automático: detener vigilancia")
	ponerEstado(true, "●  Vigilando "+dir+"  —  los .o3d nuevos se cargan solos")
	logf("Vigilando %s (%d .o3d ya presentes). Tipo: %s. Lugar: %s", dir, len(actuales), tipo(), leerTexto(hLugar))
}

// ---------- modo manual ----------
func cargarManual() {
	cfg := leerTexto(hCfg)
	if st, err := os.Stat(cfg); err != nil || st.IsDir() {
		mensaje("Elegí el archivo .cfg del bus.")
		return
	}
	inicial := leerTexto(hDir)
	if inicial == "" {
		inicial = filepath.Dir(cfg)
	}
	buf := make([]uint16, 65536)
	filtro := utf16.Encode([]rune("Mallas OMSI (*.o3d)\x00*.o3d\x00\x00" + "\x00"))
	ofn := openFileName{hwndOwner: hMain, lpstrFilter: &filtro[0], lpstrFile: &buf[0], nMaxFile: uint32(len(buf)),
		lpstrInitialDir: u16(inicial), lpstrTitle: u16("Elegí los .o3d a cargar (Ctrl o Shift para varios)"),
		flags: 0x80000 | 0x200 | 0x1000 | 0x800 | 0x8} // EXPLORER|ALLOWMULTISELECT|FILEMUSTEXIST|PATHMUSTEXIST|NOCHANGEDIR
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileName.Call(uintptr(unsafe.Pointer(&ofn))); r == 0 {
		return
	}
	// Formato: carpeta\0archivo1\0archivo2\0\0  (o la ruta completa si es uno solo)
	var partes []string
	ini := 0
	for i, c := range buf {
		if c == 0 {
			if i == ini {
				break
			}
			partes = append(partes, syscall.UTF16ToString(buf[ini:i]))
			ini = i + 1
		}
	}
	var rutas []string
	if len(partes) == 1 {
		rutas = partes
	} else if len(partes) > 1 {
		for _, f := range partes[1:] {
			rutas = append(rutas, filepath.Join(partes[0], f))
		}
	}
	if len(rutas) == 0 {
		return
	}
	sort.Slice(rutas, func(i, j int) bool { return strings.ToLower(rutas[i]) < strings.ToLower(rutas[j]) })
	logf("Manual: %d archivo(s) elegidos. Tipo: %s. Lugar: %s", len(rutas), tipo(), leerTexto(hLugar))
	if texturasActivas() {
		revisarTexturas(cfg, rutas)
	}
	nueva, err := agregarA(cfg, opcionesActuales(), anclaActual, rutas)
	if err != nil {
		logf("No se escribió nada: %v", err)
		mensaje("No se escribió nada en el cfg: " + err.Error() + ".\n\nElegí de nuevo el lugar con \"Elegir lugar...\".")
		return
	}
	if nueva != anclaActual {
		anclaActual = nueva
		mostrarAncla()
		guardarOpciones()
	}
}

// ---------- diálogos ----------
func elegirCfg() {
	buf := make([]uint16, 1024)
	filtro := utf16.Encode([]rune("Config OMSI (*.cfg)\x00*.cfg\x00Todos\x00*.*\x00" + "\x00"))
	ofn := openFileName{hwndOwner: hMain, lpstrFilter: &filtro[0], lpstrFile: &buf[0], nMaxFile: 1024,
		lpstrTitle: u16("Elegí el cfg del bus"), flags: 0x1000 | 0x800 | 0x8}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileName.Call(uintptr(unsafe.Pointer(&ofn))); r != 0 {
		ponerCfg(syscall.UTF16ToString(buf))
	}
}

func elegirCarpeta() {
	nombre := make([]uint16, 260)
	bi := browseInfo{hwndOwner: hMain, pszDisplayName: &nombre[0], lpszTitle: u16("Elegí la carpeta donde se generan los .o3d"),
		ulFlags: 0x1 | 0x40}
	pidl, _, _ := pSHBrowseForFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return
	}
	buf := make([]uint16, 1024)
	pSHGetPathFromIDList.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	ponerTexto(hDir, syscall.UTF16ToString(buf))
	guardarOpciones()
}

func abrirSelector() {
	l, err := leerLineas(leerTexto(hCfg))
	if err != nil {
		mensaje("Primero elegí un cfg válido.")
		return
	}
	lineasSel = l
	hSel, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(u16("SelectorLugar"))),
		uintptr(unsafe.Pointer(u16("Elegí la línea del cfg debajo de la cual se escriben los .o3d nuevos"))),
		wsCaptionSys|wsVisible, sc(60), sc(30), sc(900), sc(690), hMain, 0, hInst, 0)
	pEnableWindow.Call(hMain, 0)
	hPopup = hSel
	pSetForeground.Call(hSel)
}

func cerrarSelector() {
	pEnableWindow.Call(hMain, 1)
	pDestroyWindow.Call(hSel)
	hSel = 0
	hPopup = 0
	pSetForeground.Call(hMain)
}

func actualizarAviso() {
	i, _, _ := pSendMessage.Call(hLista, lbGetCurSel, 0, 0)
	if int32(i) < 0 {
		ponerTexto(hAviso, "")
		return
	}
	if enMedioDeBloque(lineasSel, int(i)) {
		ponerTexto(hAviso, fmt.Sprintf("Ojo: la línea %d está en medio del bloque de una malla. Lo ideal es elegir una línea ---", i+1))
	} else {
		ponerTexto(hAviso, fmt.Sprintf("Se va a escribir debajo de la línea %d.", i+1))
	}
}

func buscarSiguiente() {
	txt := strings.ToLower(strings.TrimSpace(leerTexto(hBuscar)))
	if txt == "" || len(lineasSel) == 0 {
		return
	}
	ini, _, _ := pSendMessage.Call(hLista, lbGetCurSel, 0, 0)
	desde := int(int32(ini)) + 1
	for k := 0; k < len(lineasSel); k++ {
		i := (desde + k) % len(lineasSel)
		if strings.Contains(strings.ToLower(lineasSel[i]), txt) {
			pSendMessage.Call(hLista, lbSetCurSel, uintptr(i), 0)
			actualizarAviso()
			return
		}
	}
	ponerTexto(hAviso, "No se encontró \""+txt+"\" en el cfg.")
}

func selProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
	case wmCreate:
		crearEn(hwnd, "STATIC", "Buscar:", 0, 12, 14, 60, 20, 0, 0)
		hBuscar = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll, 72, 11, 380, 24, idBuscar, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Buscar siguiente", wsTabStop|0x1, 462, 10, 140, 26, idBtnBus, 0) // BS_DEFPUSHBUTTON: Enter busca
		hLista = crearEn(hwnd, "LISTBOX", "", wsTabStop|wsVScroll|0x00100000|lbsNotify|lbsNoIntegral|0x80, 12, 44, 860, 520, idLista, wsExClientEdge)
		pSendMessage.Call(hLista, wmSetFont, fontMono, 1)
		pSendMessage.Call(hLista, 0x194, 3000, 0) // LB_SETHORIZONTALEXTENT
		for i, l := range lineasSel {
			txt := fmt.Sprintf("%6d   %s", i+1, l)
			pSendMessage.Call(hLista, lbAddString, 0, uintptr(unsafe.Pointer(u16(txt))))
		}
		hAviso = crearEn(hwnd, "STATIC", "Hacé clic en una línea (o doble clic para elegirla).", 0, 12, 572, 860, 20, idAviso, 0)
		crearEn(hwnd, "BUTTON", "Escribir debajo de esta línea", wsTabStop, 12, 600, 240, 32, idUsar, 0)
		crearEn(hwnd, "BUTTON", "Al final del cfg", wsTabStop, 262, 600, 160, 32, idFinal, 0)
		crearEn(hwnd, "BUTTON", "Cancelar", wsTabStop, 752, 600, 120, 32, idCancel, 0)
		sel := len(lineasSel) - 1
		if anclaActual.linea >= 0 && anclaActual.linea < len(lineasSel) {
			sel = anclaActual.linea
		}
		if sel >= 0 {
			pSendMessage.Call(hLista, lbSetCurSel, uintptr(sel), 0)
			actualizarAviso()
		}
		return 0
	case wmCommand:
		id, notif := wParam&0xFFFF, (wParam>>16)&0xFFFF
		switch {
		case id == idLista && notif == 1: // cambió la selección
			actualizarAviso()
			return 0
		case id == idBtnBus || id == 1: // botón o Enter
			buscarSiguiente()
			return 0
		case id == idUsar || (id == idLista && notif == 2): // botón o doble clic
			i, _, _ := pSendMessage.Call(hLista, lbGetCurSel, 0, 0)
			if int32(i) < 0 {
				pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(u16("Seleccioná una línea."))), uintptr(unsafe.Pointer(u16("Elegir lugar"))), 0x30)
				return 0
			}
			raw, err := os.ReadFile(leerTexto(hCfg))
			if err != nil {
				return 0
			}
			lineas := partirLineas(raw)
			if int(i) >= len(lineas) {
				return 0
			}
			anclaActual = ancla{int(i), contextoDe(lineas, int(i))}
		case id == idFinal:
			anclaActual = anclaFinal
		case id == idCancel || id == 2:
			cerrarSelector()
			return 0
		default:
			return 0
		}
		mostrarAncla()
		guardarOpciones()
		logf("Lugar elegido: %s", leerTexto(hLugar))
		cerrarSelector()
		return 0
	case 0x138, 0x135:
		pSetBkColor.Call(wParam, colorBlanco)
		return brochaBlanca
	case wmClose:
		cerrarSelector()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func wndProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
	case wmCreate:
		hMain = hwnd
		grupo := func(t string, x, y, w, h uintptr) { crearEn(hwnd, "BUTTON", t, 0x7, x, y, w, h, 0, 0) } // BS_GROUPBOX
		etiqueta := func(t string, x, y, w uintptr) { crearEn(hwnd, "STATIC", t, 0, x, y, w, 22, 0, 0) }

		grupo("  Colectivo  ", 12, 80, 696, 100)
		etiqueta("Cfg del bus", 28, 109, 130)
		hCfg = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll|esReadOnly, 160, 106, 420, 26, 0, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Elegir...", wsTabStop, 590, 105, 104, 28, idCfgBtn, 0)
		etiqueta("Carpeta a vigilar", 28, 145, 130)
		hDir = crearEn(hwnd, "EDIT", "", wsTabStop|esAutoHScroll|esReadOnly, 160, 142, 420, 26, 0, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Elegir...", wsTabStop, 590, 141, 104, 28, idDirBtn, 0)

		grupo("  Cómo se escribe en el cfg  ", 12, 190, 696, 138)
		etiqueta("Tipo de bloque", 28, 219, 130)
		hExt = crearEn(hwnd, "BUTTON", "Exterior   ( -1  -1  -1  -1 )", wsTabStop|wsGroup|bsAutoRadio, 160, 216, 230, 26, idExt, 0)
		hInt = crearEn(hwnd, "BUTTON", "Interior   ( 0  1  2  3 )", bsAutoRadio, 400, 216, 230, 26, idInt, 0)
		pSendMessage.Call(hExt, bmSetCheck, 1, 0)
		etiqueta("Escribir debajo de", 28, 255, 130)
		hLugar = crearEn(hwnd, "EDIT", "Al final del cfg", esAutoHScroll|esReadOnly, 160, 252, 420, 26, 0, wsExClientEdge)
		crearEn(hwnd, "BUTTON", "Elegir lugar...", wsTabStop, 590, 251, 104, 28, idLugar, 0)
		hCromo = crearEn(hwnd, "BUTTON", "Usar reglas por palabra clave (cromado, vidrio, etc.)", wsTabStop|bsAutoCheckbox, 28, 289, 540, 26, idCromo, 0)
		pSendMessage.Call(hCromo, bmSetCheck, 1, 0)
		crearEn(hwnd, "BUTTON", "Editar reglas...", wsTabStop, 590, 288, 104, 28, idReglas, 0)

		grupo("  Opciones  ", 12, 338, 696, 112)
		hTex = crearEn(hwnd, "BUTTON", "Si falta una textura en texture, buscarla en los demás colectivos de Vehicles y copiarla", wsTabStop|bsAutoCheckbox, 28, 362, 668, 24, idTex, 0)
		pSendMessage.Call(hTex, bmSetCheck, 1, 0)
		hCheck = crearEn(hwnd, "BUTTON", "En automático, al iniciar cargar también los .o3d que ya están y faltan en el cfg", wsTabStop|bsAutoCheckbox, 28, 390, 668, 24, idCheck, 0)
		hConv = crearEn(hwnd, "BUTTON", "Convertir .x a .o3d automáticamente (exportás de Blender a .x)", wsTabStop|bsAutoCheckbox, 28, 418, 520, 24, idConv, 0)
		crearEn(hwnd, "BUTTON", "Configurar conversor...", wsTabStop, 560, 416, 134, 28, idConvCfg, 0)

		crearEn(hwnd, "BUTTON", "Manual: cargar los .o3d que elijo...", wsTabStop, 12, 462, 342, 44, idManual, 0)
		hStart = crearEn(hwnd, "BUTTON", "Automático: iniciar vigilancia", wsTabStop, 366, 462, 342, 44, idStart, 0)
		crearEn(hwnd, "BUTTON", "Revisar cfg...", wsTabStop, 12, 514, 226, 32, idInforme, 0)
		crearEn(hwnd, "BUTTON", "Deshacer última carga", wsTabStop, 250, 514, 226, 32, idDeshacer, 0)
		crearEn(hwnd, "BUTTON", "Ayuda: cómo funciona", wsTabStop, 488, 514, 220, 32, idAyudaBtn, 0)
		crearEn(hwnd, "BUTTON", "Herramientas: perfiles, historial, respaldos, renombrar, plantillas...", wsTabStop, 12, 552, 696, 32, idHerram, 0)
		hEstado = crearEn(hwnd, "STATIC", "●  Detenido", 0, 14, 590, 694, 22, 0, 0)
		pSendMessage.Call(hEstado, wmSetFont, fontNegrita, 1)

		grupo("  Registro  ", 12, 614, 696, 114)
		hLog = crearEn(hwnd, "EDIT", "", wsVScroll|esMultiline|esAutoVScroll|esReadOnly, 24, 636, 672, 82, 0, wsExClientEdge)
		pSendMessage.Call(hLog, wmSetFont, fontMono, 1)
		creditos := crearEn(hwnd, "STATIC", "Pensado por Riche  ·  Programado por Claude (Anthropic)  ·  "+versionMostrar(), 0x1, 12, 736, 520, 22, 0, 0)
		pSendMessage.Call(creditos, wmSetFont, font, 1)
		crearEn(hwnd, "BUTTON", "Buscar actualizaciones", wsTabStop, 548, 732, 160, 28, idActualizar, 0)
		limpiarViejo()
		cargarReglas()
		cargarOpciones()
		pDragAcceptFiles.Call(hwnd, 1)
		logf("Elegí el cfg con el botón o arrastrá el .cfg (o la carpeta) a esta ventana.")
		return 0
	case 0xF: // WM_PAINT
		pintarBanner(hwnd)
		return 0
	case 0x138, 0x135: // WM_CTLCOLORSTATIC, WM_CTLCOLORBTN
		return colorControl(msg, wParam, lParam)
	case wmDropFiles:
		n, _, _ := pDragQueryFile.Call(wParam, 0xFFFFFFFF, 0, 0)
		for i := uintptr(0); i < n; i++ {
			buf := make([]uint16, 1024)
			pDragQueryFile.Call(wParam, i, uintptr(unsafe.Pointer(&buf[0])), 1024)
			p := syscall.UTF16ToString(buf)
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				ponerTexto(hDir, p)
				guardarOpciones()
			} else if strings.HasSuffix(strings.ToLower(p), ".cfg") {
				ponerCfg(p)
			}
		}
		pDragFinish.Call(wParam)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idCfgBtn:
			elegirCfg()
		case idDirBtn:
			elegirCarpeta()
		case idLugar:
			abrirSelector()
		case idReglas:
			abrirEditorReglas()
		case idConvCfg:
			abrirConfigConversor()
		case idConv:
			guardarOpciones()
		case idHerram:
			abrirHerramientas()
		case idActualizar:
			buscarActualizacion()
		case idAyudaBtn:
			abrirAyuda()
		case idInforme:
			abrirInforme()
		case idDeshacer:
			deshacerGUI()
		case idStart:
			alternar()
		case idManual:
			cargarManual()
		case idExt, idInt, idCromo, idTex:
			guardarOpciones()
			if activo {
				logf("Tipo cambiado a: %s", tipo())
			}
		}
		return 0
	case wmTimer:
		if activo {
			revisar()
		}
		return 0
	case wmDestroy:
		guardarOpciones()
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func registrar(nombre string, proc uintptr, cursor, icono uintptr) {
	wc := wndClassEx{lpfnWndProc: proc, hInstance: hInst, hCursor: cursor, hIcon: icono,
		hbrBackground: brochaBlanca, lpszClassName: u16(nombre)}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
}

func init() { runtime.LockOSThread() }

func main() {
	logf = logGUI
	pCoInitializeEx.Call(0, 0x2)
	hInst, _, _ = pGetModuleHandle.Call(0)
	iniciarEstilo()
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	icono, _, _ := pLoadIcon.Call(hInst, 1)
	if icono == 0 {
		icono, _, _ = pLoadIcon.Call(0, 32512)
	}
	cbMain = syscall.NewCallback(wndProc)
	cbSel = syscall.NewCallback(selProc)
	cbInf := syscall.NewCallback(infProc)
	cbEd := syscall.NewCallback(edProc)
	cbCv := syscall.NewCallback(cvProc)
	cbAy := syscall.NewCallback(ayProc)
	cbHe := syscall.NewCallback(heProc)
	cbPf := syscall.NewCallback(pfProc)
	cbHi := syscall.NewCallback(hiProc)
	cbRn := syscall.NewCallback(rnProc)
	cbBs := syscall.NewCallback(bsProc)
	registrar("AutoO3DVentana", cbMain, cursor, icono)
	registrar("SelectorLugar", cbSel, cursor, icono)
	registrar("InformeCfg", cbInf, cursor, icono)
	registrar("AyudaPrograma", cbAy, cursor, icono)
	registrar("Herramientas", cbHe, cursor, icono)
	registrar("Perfiles", cbPf, cursor, icono)
	registrar("HistorialCargas", cbHi, cursor, icono)
	registrar("RenombrarMalla", cbRn, cursor, icono)
	registrar("BuscarCfg", cbBs, cursor, icono)
	registrar("EditorReglas", cbEd, cursor, icono)
	registrar("ConfigConversor", cbCv, cursor, icono)
	registrar("ConfigConversor", cbCv, cursor, icono)
	estilo := uintptr(wsCaptionSys | wsMinimize | wsVisible)
	r := [4]int32{0, 0, int32(sc(720)), int32(sc(768))}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r[0])), estilo, 0, 0)
	hw, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(u16("AutoO3DVentana"))), uintptr(unsafe.Pointer(u16("OMSI 2 - Auto-cargador de .o3d"))),
		estilo, sc(80), sc(20), uintptr(r[2]-r[0]), uintptr(r[3]-r[1]), 0, 0, hInst, 0)
	_ = hw
	var m msgT
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			break
		}
		if hPopup != 0 {
			if d, _, _ := pIsDialogMessage.Call(hPopup, uintptr(unsafe.Pointer(&m))); d != 0 {
				continue
			}
		} else if d, _, _ := pIsDialogMessage.Call(hMain, uintptr(unsafe.Pointer(&m))); d != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func versionMostrar() string {
	if strings.HasPrefix(version, "dev") {
		return "versión de desarrollo"
	}
	return version
}
