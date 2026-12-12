package main

import "unsafe"

var (
	pDrawText     = user32.NewProc("DrawTextW")
	pDeleteObject = gdi32.NewProc("DeleteObject")
	pFrameRect    = user32.NewProc("FrameRect")
)

type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	_                                             uint32
	Hwnd, HDC                                     uintptr
	Rc                                            [4]int32
	ItemData                                      uintptr
}

// colores (COLORREF = 0x00BBGGRR)
const (
	cbNormal    = 0xF6F1EE // gris azulado claro
	cbHover     = 0xFAF5F0
	cbPresion   = 0xEFE3DC
	cbBorde     = 0xDED1C9
	cbTexto     = 0x37291F
	cbAcento    = 0xEB6325 // azul
	cbAcentoPre = 0xD84D1D
	cbDeshab    = 0xA0A0A0
)

// ids de los botones principales (se dibujan en azul)
func esBotonAcento(id uint32) bool {
	switch id {
	case idStart, idManual, idUsar, idRlGuarda, idCvGuarda, idPfGuardar, idRnHacer, idHiDeshace, idAyudaCerra:
		return true
	}
	return false
}

func dibujarBoton(lParam uintptr) uintptr {
	di := (*drawItem)(*(*unsafe.Pointer)(unsafe.Pointer(&lParam)))
	if di.CtlType != 4 { // ODT_BUTTON
		return 0
	}
	presionado := di.ItemState&0x1 != 0
	deshab := di.ItemState&0x4 != 0
	acento := esBotonAcento(di.CtlID) && !deshab
	fondo, borde, texto := uintptr(cbNormal), uintptr(cbBorde), uintptr(cbTexto)
	switch {
	case acento && presionado:
		fondo, borde, texto = cbAcentoPre, cbAcentoPre, colorBlanco
	case acento:
		fondo, borde, texto = cbAcento, cbAcento, colorBlanco
	case presionado:
		fondo = cbPresion
	case deshab:
		texto = cbDeshab
	}
	bb, _, _ := pCreateSolidBrush.Call(borde)
	pFillRect.Call(di.HDC, uintptr(unsafe.Pointer(&di.Rc)), bb)
	pDeleteObject.Call(bb)
	in := di.Rc
	in[0]++
	in[1]++
	in[2]--
	in[3]--
	bf, _, _ := pCreateSolidBrush.Call(fondo)
	pFillRect.Call(di.HDC, uintptr(unsafe.Pointer(&in)), bf)
	pDeleteObject.Call(bf)
	pSetBkMode.Call(di.HDC, 1) // TRANSPARENT
	pSetTextColor.Call(di.HDC, texto)
	f := font
	if acento {
		f = fontNegrita
	}
	old, _, _ := pSelectObject.Call(di.HDC, f)
	n, _, _ := pGetWindowTextLen.Call(di.Hwnd)
	buf := make([]uint16, n+1)
	pGetWindowText.Call(di.Hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	rt := in
	rt[0] += 6
	rt[2] -= 6
	pDrawText.Call(di.HDC, uintptr(unsafe.Pointer(&buf[0])), ^uintptr(0), uintptr(unsafe.Pointer(&rt)), 0x1|0x4|0x20|0x8000) // CENTER|VCENTER|SINGLELINE|END_ELLIPSIS
	pSelectObject.Call(di.HDC, old)
	return 1
}
