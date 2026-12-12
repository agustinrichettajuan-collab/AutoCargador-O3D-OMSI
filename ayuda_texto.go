package main

import "strings"

const textoAyuda = `CÓMO FUNCIONA EL PROGRAMA

Este programa carga automáticamente tus mallas .o3d en el cfg de un colectivo de OMSI 2 (model\*.cfg), sin sobreescribir nada de lo que ya hay, y puede convertir los .x que exportás de Blender a .o3d.


PASO A PASO (lo básico)
1. Elegí el cfg del colectivo ("Elegir...") o arrastrá el archivo .cfg a la ventana.
2. Elegí la carpeta de los .o3d (normalmente la carpeta del modelo del bus, por ejemplo Vehicles\Ottaviano\model).
3. Elegí DÓNDE se escribe: "Elegir lugar..." te muestra el cfg línea por línea; marcás una línea y los .o3d nuevos se agregan debajo de ella.
4. Elegí el tipo de bloque: Exterior o Interior.
5. Cargá los .o3d: a mano (botón Manual) o dejando el programa vigilando la carpeta (botón Automático).


COLECTIVO
- Archivo cfg: el cfg del bus que se va a modificar. Antes de la primera modificación se guarda una copia de seguridad (.bak con fecha y hora al lado del cfg).
- Carpeta de .o3d: la carpeta donde están (o van a aparecer) los .o3d. Se incluyen subcarpetas.
- Lugar donde se escribe: la línea del cfg debajo de la cual se agregan los bloques nuevos. Si no elegís ninguna, se agrega al final. Si el cfg cambió, el programa busca de nuevo esa posición. Te avisa si la línea elegida cae en medio de otro bloque.


CÓMO SE ESCRIBE EN EL CFG
- Exterior: escribe  [mesh] / ruta / línea en blanco / [illumination_interior] / -1 -1 -1 -1 / línea en blanco / ---
- Interior: igual pero con  0 1 2 3  en vez de -1 -1 -1 -1.
- Reglas por palabra clave: si el nombre del .o3d contiene ciertas palabras (por ejemplo "cromado" o "cromo"), al bloque se le agregan líneas extra (por ejemplo [matl] CROMADO.bmp 0 y [matl_envmap] envmap_2.bmp 1). "Editar reglas..." te deja crear, cambiar, activar o desactivar reglas. Si destildás la opción, no se usa ninguna regla.
- Nunca se duplica: si un .o3d ya está cargado en el cfg, se omite. El orden de lo ya cargado no se toca; solo se insertan bloques nuevos.


OPCIONES
- Buscar texturas que faltan: después de cargar, el programa mira qué texturas usa cada .o3d. Si alguna no está en la carpeta texture del bus (ni en la carpeta Texture general de OMSI), la busca por nombre en los demás colectivos de Vehicles y la copia. Se puede desactivar.
- Al iniciar el modo automático, cargar también los .o3d que ya están y faltan en el cfg.
- Convertir .x a .o3d automáticamente: en modo automático, cuando aparece un .x nuevo en la carpeta vigilada se convierte a .o3d (con el nombre del .x y el del objeto de Blender) y después se carga en el cfg como cualquier otro.
- Configurar conversor...: ahí elegís el conversor (el integrado, OmsiXConv.exe u otro por línea de comandos) y las casillas de conversión. "Probar con un .x..." convierte un archivo de prueba y muestra un resumen (vértices, triángulos, materiales).


BOTONES PRINCIPALES
- Manual: cargar los .o3d que elijo: abre un selector para que marques qué .o3d querés cargar ahora. No vigila nada.
- Automático: iniciar vigilancia: cada 2 segundos mira la carpeta. Cuando aparece un .o3d nuevo (y terminó de copiarse), lo carga en el cfg. Si está activada la conversión, también convierte los .x nuevos. Se detiene con el mismo botón.
- Revisar cfg...: genera un informe con los problemas del cfg (ver más abajo).
- Deshacer última carga: devuelve el cfg a como estaba antes de la última carga. Si lo editaste a mano después, te pregunta antes de restaurar.


QUÉ REVISA "REVISAR CFG"
1) Mallas del cfg cuyo .o3d no existe.
2) .o3d de la carpeta que no están cargados en el cfg.
3) Texturas que faltan (de los .o3d y de [matl], [matl_envmap], [matl_item], [matl_change], [matl_nightmap]...). Desde el informe podés copiar las que se encuentran en otros colectivos.
4) Texturas con medidas problemáticas (no son potencia de 2, por ejemplo 1000x1000, o son demasiado grandes).
5) Mallas cargadas más de una vez.
6) Bloques mal armados: [mesh] sin ruta, sin [illumination_interior], con valores incorrectos, o etiquetas con el corchete sin cerrar.
7) [matl], [matl_envmap], [matl_item], [matl_change] con falta de textura, de número de material o de variable, o que usan un material que el .o3d no tiene.
8) .o3d dañados, cortados o vacíos.
9) Nombres de textura sospechosos (con espacios o con mayúsculas distintas a las del archivo).
10) Texturas de la carpeta texture que nada usa (solo informativo, no borra nada).
11) Posible error de exterior/interior según el nombre de la malla (por ejemplo "Asiento" cargado con -1 -1 -1 -1). Es una pista: revisalo, puede ser correcto.
12) Materiales del .o3d sin textura y sin [matl] que se la ponga.
13) Peso de las mallas: total de triángulos y las más pesadas.
Además, en el punto 7 se comprueba que la variable de [matl_change] exista en los archivos *varlist*.txt del bus.
14) Peso estimado de las texturas en memoria de video y las más pesadas.
El botón "Guardar informe (.txt)" deja el informe como archivo junto al programa.
(La revisión de materiales funciona con .o3d de OMSI 2 sin encriptar.)


CONVERSOR .x -> .o3d INTEGRADO
- Lee archivos .x en formato TEXTO (en Blender: exportar .x con "Text Mode"). Los binarios o comprimidos no se pueden leer.
- Casillas: Archivos separados (un .o3d por objeto), Quitar especular, Eje Z arriba (si el .x viene de Blender sin corregir), Optimizar materiales y vértices, Todas las normales hacia arriba, Ignorar la posición de los grupos, y Invertir caras (si el modelo se ve "al revés" en OMSI).
- Convierte también los huesos (SkinWeights) del .x. Esta parte no se pudo comparar con OmsiXConv: probala con una pieza con esqueleto antes de usarla en serio.
- "Vista previa de un .x" muestra cuántos objetos, triángulos y texturas trae, sin escribir nada.
- Si volvés a exportar y el .o3d sale idéntico, el archivo no se toca (así no se vuelve a cargar ni cambia su fecha).


HERRAMIENTAS (botón "Herramientas...")
- Perfiles de colectivo: guardás el cfg, la carpeta, el lugar de escritura, el tipo y las opciones con un nombre, y después cambiás de bus con un clic (con la vigilancia detenida).
- Historial de cargas: lista de las cargas hechas desde que abriste el programa. Podés deshacer la que elijas y todas las posteriores.
- Renombrar una malla: cambia el nombre en el cfg (en todos los lugares donde está) y, si querés, también el archivo .o3d. Se puede deshacer.
- Respaldo: crea un .zip de la carpeta del cfg (model) en la carpeta "Respaldos" junto al programa, y permite restaurarlo. Ojo: no incluye las texturas.
- Plantillas propias: abre un archivo de texto donde definís tus propios tipos de bloque (por ejemplo "Vidrio") con {ruta} y {extra}. Después, en "Editar reglas", elegís la plantilla en "Tipo de bloque".
- Buscar en el cfg: lista todas las líneas que contienen un texto, con su número de línea.
- Comparar dos .o3d: muestra lado a lado vértices, triángulos, tamaño, materiales y texturas, y qué porcentaje de las caras coincide con las normales (cerca de 100 % = bien; cerca de 0 % = el modelo está al revés). Sirve para comparar el .o3d de este programa con el de OmsiXConv.
- Texturas: ajustar a potencia de 2 las de medidas malas (guarda el original como .orig; solo .bmp, .png y .jpg) y convertir una imagen a BMP o PNG.
- Sonido: un aviso cuando en modo automático se carga o convierte algo.


ACTUALIZACIONES
- "Buscar actualizaciones" (abajo a la derecha) consulta GitHub; si hay una versión nueva la descarga y reemplaza el programa. Después cerrá y volvé a abrirlo. Solo funciona en las copias descargadas de GitHub Releases.


ASPECTO
- Los botones son planos; los principales (Automático, Manual, Usar, Guardar...) se ven en azul.
- Todo lo que aparece en el registro también se guarda en <nombre>_registro.txt junto al programa.


ARCHIVOS QUE CREA EL PROGRAMA (junto al .exe)
- <nombre>_opciones.txt: tus opciones y el lugar elegido.
- <nombre>_reglas.txt: tus reglas por palabra clave.
- <nombre>_plantillas.txt y la carpeta <nombre>_perfiles: tus plantillas y perfiles.
- Carpeta Respaldos: los .zip de respaldo.
- <cfg>.bak_fecha: copias de seguridad del cfg.


CONSEJOS
- Probá primero con una copia del bus si es la primera vez.
- Después de cargar, apretá "Revisar cfg..." para confirmar que todo quedó bien.
- Si algo sale mal, "Deshacer última carga" o la copia .bak lo arreglan.


Pensado por Riche. Programado por Claude (Anthropic).
`

func ayudaWin() string { return strings.ReplaceAll(textoAyuda, "\n", "\r\n") }
