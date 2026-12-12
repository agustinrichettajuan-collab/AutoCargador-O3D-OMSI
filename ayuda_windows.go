package main

import "unsafe"

const (
	idAyudaBtn   = 116
	idAyudaCerra = 360
)

var textoVisor string

func abrirAyuda() { abrirTexto("Cómo funciona el programa", ayudaWin()) }

// Ventana de solo lectura con un texto largo (ayuda, comparaciones, informes)
func abrirTexto(titulo, texto string) {
	textoVisor = texto
	abrirPopup("AyudaPrograma", titulo, 900, 740)
}

func ayProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case 0x2B: // WM_DRAWITEM
		return dibujarBoton(lParam)
	case wmCreate:
		h := crearEn(hwnd, "EDIT", "", wsVScroll|esMultiline|esAutoVScroll|esReadOnly, 12, 12, 860, 620, 0, wsExClientEdge)
		pSendMessage.Call(h, wmSetFont, font, 1)
		pSendMessage.Call(h, 0xC5, 0x7FFFFFF, 0)
		ponerTexto(h, textoVisor)
		crearEn(hwnd, "BUTTON", "Cerrar", wsTabStop, 752, 644, 120, 34, idAyudaCerra, 0)
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case idAyudaCerra, 2:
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

var _ = unsafe.Pointer(nil)
