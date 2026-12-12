# Auto-cargador de .o3d para OMSI 2

Programa de Windows (un solo `.exe`, sin instalar nada) que carga automáticamente tus mallas `.o3d` en el `model.cfg` de un colectivo de OMSI 2, convierte los `.x` de Blender a `.o3d` (conversor integrado) y revisa el cfg buscando errores.

Pensado por Riche. Programado por Claude (Anthropic).

## Descargar
Bajá el último `AutoCargador_O3D_OMSI.exe` desde la sección **Releases** de este repositorio. El programa tiene un botón **"Buscar actualizaciones"** que descarga la última versión solo.

## Qué hace
- Carga `.o3d` en el cfg sin sobreescribir ni duplicar, manteniendo el orden, en el lugar que elijas (bloques Exterior o Interior, con `---` al final).
- Reglas por palabra clave editables (por ejemplo cromado agrega `[matl]` y `[matl_envmap]`).
- Modo manual (elegís los `.o3d`) y modo automático (vigila una carpeta).
- Convierte `.x` (texto) a `.o3d` v7 con conversor propio, o usa OmsiXConv.
- Copia texturas que faltan desde otros colectivos de `Vehicles`.
- "Revisar cfg": mallas rotas o repetidas, bloques mal armados, `[matl]`/`[matl_change]`/`[matl_item]`/`[matl_nightmap]` con errores, texturas faltantes o con medidas malas, `.o3d` dañados, texturas sin usar, posibles errores de exterior/interior, materiales sin textura, variables de `[matl_change]` inexistentes y peso de las mallas. El informe se puede guardar en `.txt`.
- Deshacer última carga, historial de cargas (deshacer cualquiera) y copias de seguridad del cfg.
- Herramientas: perfiles por colectivo, renombrar mallas (cfg y archivo), respaldos en .zip, plantillas propias de bloques y aviso sonoro.
- Comparar dos `.o3d` (con un chequeo de si las caras están al revés), buscar en el cfg, ajustar texturas a potencia de 2 y convertir imágenes a BMP/PNG.
- Botones planos modernos y registro guardado en archivo.
- El conversor también convierte huesos (SkinWeights) y tiene vista previa del `.x`.

Dentro del programa, el botón **Ayuda** explica todo con más detalle.

## Compilar
```
go test .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-H windowsgui -s -w" -o AutoCargador_O3D_OMSI.exe .
```
Más notas en [LEEME.md](LEEME.md).

## Publicar una versión nueva
```
git add -A
git commit -m "Descripción del cambio"
git tag v1.0.1
git push origin main --tags
```
GitHub Actions compila el `.exe` y lo publica en Releases.

## Licencia
MIT.
