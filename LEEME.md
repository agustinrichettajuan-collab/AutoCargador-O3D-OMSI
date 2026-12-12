# Auto-cargador de .o3d para OMSI 2 — código fuente

Programa en **Go** (sin librerías externas, solo la biblioteca estándar y la API de Windows).
Carga mallas `.o3d` en el `model.cfg` de un colectivo de OMSI 2.

## Archivos
- `logica.go`          Lógica pura (se puede probar en Linux/Mac): leer/escribir el cfg, reglas por palabra clave,
                       deshacer, texturas, medidas de imágenes, informe del cfg.
- `gui_windows.go`     Ventana principal (Win32 puro): controles, vigilancia de carpeta, opciones guardadas.
- `ventanas_windows.go` Ventanas secundarias: informe del cfg, editor de reglas, deshacer, configuración del conversor.
- `xconv_windows.go`   Manejo automático de OmsiXConv.exe (abre su ventana, tilda casillas, aprieta Convert..., completa los diálogos).
- `ayuda_texto.go` y `ayuda_windows.go` Texto y ventana del botón "Ayuda: cómo funciona".
- `revision.go`, `herramientas.go`, `actualizar.go`  Revisión del cfg, herramientas (renombrar, respaldos, historial, plantillas, perfiles) y actualizaciones. Sin dependencias de Windows.
- `herramientas_windows.go`, `actualizar_windows.go`  Ventanas de esas funciones.
- `imagen.go`, `estilo_windows.go`  Herramientas de texturas y dibujo de los botones planos.
- `xconv_nativo.go`     Conversor .x -> .o3d integrado (lector de .x texto + escritor .o3d v7). Sin dependencias de Windows.
- `xconv_nativo_test.go` Prueba del conversor integrado (`go test .`).
- `app.rc`, `app.manifest`, `app.ico`, `rsrc_windows_amd64.syso`  Ícono y manifiesto (estilo moderno + DPI).
- `go.mod`

## Compilar (en Windows)
1. Instalar Go desde https://go.dev/dl/
2. En la carpeta del proyecto:
       go build -ldflags "-H windowsgui -s -w" -o AutoCargador_O3D_OMSI.exe .
   El `.syso` ya incluido aporta el ícono y el manifiesto.

## Compilar desde Linux/Mac (cruzado)
       GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-H windowsgui -s -w" -o AutoCargador_O3D_OMSI.exe .

## Regenerar el .syso (solo si cambiás el ícono o el manifiesto)
       x86_64-w64-mingw32-windres --no-use-temp-file --preprocessor=cat -i app.rc -O coff -o rsrc_windows_amd64.syso

## Notas para quien edite el código
- Formato del cfg: archivo de texto ANSI (cp1252); se conserva tal cual (bytes y saltos de línea), solo se insertan bloques.
- Cada bloque nuevo termina con una línea `---`. Plantillas en `gui_windows.go` (mapa `bloques`).
- Las reglas por palabra clave se guardan en `<exe>_reglas.txt`; las opciones en `<exe>_opciones.txt`.
- Los nombres de textura se leen buscando cadenas con extensión de imagen dentro del `.o3d` (byte de largo + texto).
- Para probar solo la lógica en cualquier sistema: `go vet .` y `go test` (los archivos `*_windows.go` se ignoran fuera de Windows).
