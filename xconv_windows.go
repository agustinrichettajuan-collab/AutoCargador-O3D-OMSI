package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Manejo automático de la ventana de OmsiXConv.exe (OMSI X to O3D Converter):
// abre el programa, deja sus casillas como se pidió, aprieta "Convert...", completa los
// diálogos de abrir el .x y guardar el .o3d, espera a que termine y lo cierra.

var (
	pEnumWindows  = user32.NewProc("EnumWindows")
	pEnumChild    = user32.NewProc("EnumChildWindows")
	pGetWTP       = user32.NewProc("GetWindowThreadProcessId")
	pGetClassName = user32.NewProc("GetClassNameW")
	pIsVisible    = user32.NewProc("IsWindowVisible")
	pPostMessage  = user32.NewProc("PostMessageW")
	pSendTimeout  = user32.NewProc("SendMessageTimeoutW")
	pGetDlgItem   = user32.NewProc("GetDlgItem")
	pSetWindowPos = user32.NewProc("SetWindowPos")
)

const (
	wmGetText = 0xD
	wmSetText = 0xC
	bmClick   = 0xF5
)

type ventana struct {
	h       uintptr
	clase   string
	visible bool
}

var (
	enumPid               uint32
	enumRes               []ventana
	cbEnumTop, cbEnumHijo uintptr
	xconvMu               sync.Mutex
)

// Casillas de OmsiXConv, en este orden (mismo orden que convOpts)
var capsXConv = []string{"show details of x", "separate files", "remove specular", "x-file: z up",
	"opt. materials", "all normals up", "opt. vertices", "use submesh local pos"}

func claseDe(h uintptr) string {
	buf := make([]uint16, 256)
	n, _, _ := pGetClassName.Call(h, uintptr(unsafe.Pointer(&buf[0])), 256)
	return syscall.UTF16ToString(buf[:n])
}

func init() {
	cbEnumTop = syscall.NewCallback(func(h, _ uintptr) uintptr {
		var pid uint32
		pGetWTP.Call(h, uintptr(unsafe.Pointer(&pid)))
		if pid == enumPid {
			v, _, _ := pIsVisible.Call(h)
			enumRes = append(enumRes, ventana{h, claseDe(h), v != 0})
		}
		return 1
	})
	cbEnumHijo = syscall.NewCallback(func(h, _ uintptr) uintptr {
		v, _, _ := pIsVisible.Call(h)
		enumRes = append(enumRes, ventana{h, claseDe(h), v != 0})
		return 1
	})
}

func ventanasTop(pid uint32) []ventana {
	enumPid, enumRes = pid, nil
	pEnumWindows.Call(cbEnumTop, 0)
	return enumRes
}

func hijosDe(h uintptr) []ventana {
	enumRes = nil
	pEnumChild.Call(h, cbEnumHijo, 0)
	return enumRes
}

func textoRemoto(h uintptr) string {
	var n uintptr
	r, _, _ := pSendTimeout.Call(h, wmGetTextLength, 0, 0, 2, 400, uintptr(unsafe.Pointer(&n)))
	if r == 0 || n == 0 || n > 60000 {
		return ""
	}
	buf := make([]uint16, n+1)
	var out uintptr
	r, _, _ = pSendTimeout.Call(h, wmGetText, n+1, uintptr(unsafe.Pointer(&buf[0])), 2, 800, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func normCap(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "&", ""))
}

func fueraDePantalla(h uintptr) {
	fuera := int32(-32000)
	x := uintptr(fuera)
	pSetWindowPos.Call(h, 0, x, x, 0, 0, 0x1|0x4|0x10) // NOSIZE | NOZORDER | NOACTIVATE
}

// Campo "Nombre de archivo" de un diálogo de abrir/guardar
func campoNombre(dlg uintptr) uintptr {
	if combo, _, _ := pGetDlgItem.Call(dlg, 0x47C); combo != 0 {
		for _, c := range hijosDe(combo) {
			if strings.EqualFold(c.clase, "Edit") {
				return c.h
			}
		}
		return combo
	}
	e, _, _ := pGetDlgItem.Call(dlg, 0x480)
	return e
}

func describirProceso(pid uint32) string {
	var b strings.Builder
	for _, w := range ventanasTop(pid) {
		fmt.Fprintf(&b, "ventana %s visible=%v título=%q; ", w.clase, w.visible, textoRemoto(w.h))
		hs := hijosDe(w.h)
		fmt.Fprintf(&b, "%d controles:", len(hs))
		for i, c := range hs {
			if i >= 14 {
				break
			}
			fmt.Fprintf(&b, " %s", c.clase)
		}
		b.WriteString(" | ")
	}
	return b.String()
}

func clickear(h uintptr) { pPostMessage.Call(h, bmClick, 0, 0) }

// Convierte un .x en .o3d manejando OmsiXConv.exe. Devuelve el texto de su registro.
func convertirConOmsiXConv(exe, x, o3d string, op [8]bool) (string, error) {
	xconvMu.Lock()
	defer xconvMu.Unlock()
	if !existe(exe) {
		return "", errors.New("no existe el conversor: " + exe)
	}
	cmd := exec.Command(exe)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		return "", err
	}
	pid := uint32(cmd.Process.Pid)
	salio := make(chan struct{})
	go func() { cmd.Wait(); close(salio) }()
	defer func() {
		select {
		case <-salio:
		default:
			cmd.Process.Kill()
			<-salio
		}
	}()
	// 1) esperar la ventana principal (la que tiene el botón "Convert...")
	var main, btn uintptr
	checks := map[int]uintptr{}
	limite := time.Now().Add(20 * time.Second)
	for main == 0 && time.Now().Before(limite) {
		for _, w := range ventanasTop(pid) {
			hs := append([]ventana(nil), hijosDe(w.h)...)
			for _, c := range hs {
				if !strings.EqualFold(c.clase, "Button") {
					continue
				}
				t := normCap(textoRemoto(c.h))
				if t == "convert..." {
					btn = c.h
				}
				for i, cp := range capsXConv {
					if strings.HasPrefix(t, cp) {
						checks[i] = c.h
					}
				}
			}
			if btn != 0 {
				main = w.h
				break
			}
		}
		if main == 0 {
			select {
			case <-salio:
				return "", errors.New("OmsiXConv se cerró apenas se abrió (¿faltan sus DLL junto al .exe?)")
			default:
			}
			time.Sleep(250 * time.Millisecond)
		}
	}
	if main == 0 {
		return describirProceso(pid), errors.New("no encontré el botón \"Convert...\" en la ventana de OmsiXConv")
	}
	time.Sleep(300 * time.Millisecond)
	fueraDePantalla(main)
	// 2) dejar las casillas como se pidió
	var out uintptr
	for i, quiere := range op {
		h := checks[i]
		if h == 0 {
			continue
		}
		var st uintptr
		pSendTimeout.Call(h, bmGetCheck, 0, 0, 2, 1000, uintptr(unsafe.Pointer(&st)))
		if (st == 1) != quiere {
			pSendTimeout.Call(h, bmClick, 0, 0, 2, 1500, uintptr(unsafe.Pointer(&out)))
		}
	}
	// 3) apretar "Convert..." y atender los diálogos
	clickear(btn)
	paso := 0
	manejadas := map[uintptr]bool{}
	var mensajes []string
	estable := 0
	fin := time.Now().Add(180 * time.Second)
	inicioDialogo := time.Now()
	for time.Now().Before(fin) {
		hayDialogo := false
		for _, d := range ventanasTop(pid) {
			if d.h == main || !d.visible || d.clase != "#32770" {
				continue
			}
			hayDialogo = true
			if manejadas[d.h] {
				continue
			}
			manejadas[d.h] = true
			fueraDePantalla(d.h)
			if campo := campoNombre(d.h); campo != 0 && paso < 2 {
				ruta := x
				if paso == 1 {
					ruta = o3d
				}
				pSendTimeout.Call(campo, wmSetText, 0, uintptr(unsafe.Pointer(u16(ruta))), 2, 2000, uintptr(unsafe.Pointer(&out)))
				ok, _, _ := pGetDlgItem.Call(d.h, 1)
				if ok != 0 {
					clickear(ok)
				} else {
					pPostMessage.Call(d.h, wmCommand, 1, 0)
				}
				paso++
				continue
			}
			// cuadro de mensaje: confirmar sobrescritura (Sí) o aceptar (OK) y anotar el texto
			var textos []string
			for _, c := range hijosDe(d.h) {
				if strings.EqualFold(c.clase, "Static") {
					if t := strings.TrimSpace(textoRemoto(c.h)); t != "" {
						textos = append(textos, t)
					}
				}
			}
			si, _, _ := pGetDlgItem.Call(d.h, 6)
			ok, _, _ := pGetDlgItem.Call(d.h, 1)
			if si != 0 {
				clickear(si)
			} else {
				if len(textos) > 0 {
					mensajes = append(mensajes, strings.Join(textos, " "))
				}
				if ok != 0 {
					clickear(ok)
				} else {
					pPostMessage.Call(d.h, wmClose, 0, 0)
				}
			}
		}
		select {
		case <-salio:
			return strings.Join(mensajes, " | "), errors.New("OmsiXConv se cerró antes de terminar")
		default:
		}
		if paso == 0 && time.Since(inicioDialogo) > 25*time.Second {
			return describirProceso(pid), errors.New("no se abrió el diálogo para elegir el .x")
		}
		if paso == 2 && !hayDialogo {
			var r uintptr
			ok, _, _ := pSendTimeout.Call(main, 0, 0, 0, 2, 800, uintptr(unsafe.Pointer(&r))) // WM_NULL: ¿responde?
			if ok != 0 {
				estable++
			} else {
				estable = 0
			}
			if estable >= 4 {
				break
			}
		} else {
			estable = 0
		}
		time.Sleep(150 * time.Millisecond)
	}
	if paso < 2 {
		return strings.Join(mensajes, " | "), errors.New("no se completaron los diálogos de OmsiXConv")
	}
	// 4) leer el registro del conversor y cerrarlo
	registro := ""
	for _, c := range hijosDe(main) {
		if strings.EqualFold(c.clase, "Edit") {
			if t := textoRemoto(c.h); len(t) > len(registro) {
				registro = t
			}
		}
	}
	registro = strings.TrimSpace(strings.ReplaceAll(registro, "\r\n", " / "))
	if len(registro) > 500 {
		registro = "..." + registro[len(registro)-500:]
	}
	if len(mensajes) > 0 {
		registro = strings.Join(mensajes, " | ") + "  " + registro
	}
	pPostMessage.Call(main, wmClose, 0, 0)
	select {
	case <-salio:
	case <-time.After(4 * time.Second):
	}
	return registro, nil
}

// Carpetas donde suele estar OmsiXConv.exe
func buscarXConv(cfg string) string {
	var bases []string
	if exe, err := os.Executable(); err == nil {
		bases = append(bases, filepath.Dir(exe))
	}
	if cfg != "" {
		bases = append(bases, filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(cfg)))))
	}
	for _, b := range bases {
		for _, sub := range []string{"", "Tools", "tools", "OmsiXConv"} {
			if p := filepath.Join(b, sub, "OmsiXConv.exe"); existe(p) {
				return p
			}
		}
		prof := len(strings.Split(b, string(os.PathSeparator)))
		hallado := ""
		filepath.WalkDir(b, func(p string, d os.DirEntry, err error) error {
			if err != nil || hallado != "" {
				return filepath.SkipDir
			}
			if d.IsDir() {
				n := strings.ToLower(d.Name())
				if n == "vehicles" || n == "sceneryobjects" || n == "texture" || len(strings.Split(p, string(os.PathSeparator)))-prof > 2 {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.EqualFold(d.Name(), "omsixconv.exe") {
				hallado = p
			}
			return nil
		})
		if hallado != "" {
			return hallado
		}
	}
	return ""
}
