package main

import "unsafe"

const (
	idAyudaBtn   = 116
	idAyudaCerra = 360
)

func abrirAyuda() {
	abrirPopup("AyudaPrograma", "Cómo funciona el programa", 900, 740)
}

func ayProc(hwnd, msg, wParam, lParam uintptr) (res uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logf("Error interno: %v", r)
		}
	}()
	switch msg {
	case wmCreate:
		h := crearEn(hwnd, "EDIT", "", wsVScroll|esMultiline|esAutoVScroll|esReadOnly, 12, 12, 860, 620, 0, wsExClientEdge)
		pSendMessage.Call(h, wmSetFont, font, 1)
		pSendMessage.Call(h, 0xC5, 0x7FFFFFF, 0)
		ponerTexto(h, ayudaWin())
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
