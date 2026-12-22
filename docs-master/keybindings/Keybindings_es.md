_This file is auto-generated. To update, make the changes in the pkg/i18n directory and then run `go generate ./...` from the project root._

# Lazygit Atajos

## Atajos de teclado globales

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+r> `` | Cambiar a un repo reciente |  |
| `` <pgup>, K, <ctrl+u> (fn+up/shift+k) `` | Subir en la ventana principal |  |
| `` <pgdown>, J, <ctrl+d> (fn+down/shift+j) `` | Bajar en la ventana principal |  |
| `` @ `` | Ver opciones del log de comandos | Ver opciones para el log de comandos, p. ej., mostrar u ocultar el log de comandos y enfocar el log de comandos. |
| `` P `` | Push | Hacer push de la rama actual a su rama upstream. Si no hay upstream configurado, se te pedirá configurar una rama upstream. Si hay otras ramas apiladas debajo de la actual con commits para hacer push, también se te ofrecerá hacer push de ellas. |
| `` p `` | Pull | Hacer pull de los cambios del remoto para la rama actual. Si no hay upstream configurado, se te pedirá configurar una rama upstream. Si hay otras ramas apiladas debajo de la actual que cambiaron en el remoto, también se te ofrecerá actualizarlas. |
| `` ) `` | Aumentar umbral de similitud de renombrado | Aumentar el umbral de similitud para que un par de eliminación y adición se trate como un renombrado.<br><br>El valor predeterminado se puede cambiar en el archivo de configuración con la clave 'git.renameSimilarityThreshold'. |
| `` ( `` | Reducir umbral de similitud de renombrado | Reducir el umbral de similitud para que un par de eliminación y adición se trate como un renombrado.<br><br>El valor predeterminado se puede cambiar en el archivo de configuración con la clave 'git.renameSimilarityThreshold'. |
| `` } `` | Aumentar contexto del diff | Aumentar el contexto mostrado alrededor de los cambios en la vista de diff.<br><br>El valor predeterminado se cambia en la configuración con 'git.diffContextSize'. |
| `` { `` | Reducir contexto del diff | Reducir el contexto mostrado alrededor de los cambios en la vista de diff.<br><br>El valor predeterminado se cambia en la configuración con 'git.diffContextSize'. |
| `` & `` | Toggle whole-file context | Toggle whether the diff view shows the whole file around each change, instead of as many lines as the diff context size. |
| `` : `` | Ejecutar comando de shell | Abrir un cuadro donde puedes ingresar un comando de shell para ejecutar. |
| `` <ctrl+p> `` | Ver opciones de parche personalizado |  |
| `` m `` | Ver opciones de merge/rebase | Ver opciones para abortar/continuar/omitir el merge/rebase actual. |
| `` R `` | Actualizar | Actualizar el estado de git (es decir, ejecutar `git status`, `git branch`, etc. en segundo plano para actualizar los paneles). No ejecuta `git fetch`. |
| `` + `` | Siguiente modo de pantalla (normal/mitad/completa) |  |
| `` _ `` | Modo de pantalla anterior |  |
| `` \| `` | Alternar renderizadores de diff | Elegir el siguiente renderizador en la lista de renderizadores de diff configurados. |
| `` \ `` | Alternar renderizadores de diff (inverso) | Elegir el renderizador anterior en la lista de renderizadores de diff configurados. |
| `` <ctrl+g> `` | Ir al archivo en el diff | Elegir uno de los archivos del diff mostrado en la vista principal y desplazar la vista principal hasta él. El foco permanece en este panel. |
| `` <esc> `` | Cancelar |  |
| `` ? `` | Abrir menú de atajos |  |
| `` <ctrl+s> `` | Ver opciones de filtro | Ver opciones para filtrar el log de commits, de modo que solo se muestren los commits que coincidan con el filtro. |
| `` W, <ctrl+e> `` | Ver opciones de diff | Ver opciones relacionadas con comparar dos refs, p. ej., comparar con la ref seleccionada, ingresar una ref con la que comparar e invertir la dirección del diff. |
| `` q, <ctrl+c> `` | Salir |  |
| `` <ctrl+z> `` | Suspender la aplicación |  |
| `` <ctrl+w> `` | Alternar espacios en blanco | Alternar si se muestran los cambios de espacios en blanco en la vista de diff.<br><br>El valor predeterminado se cambia en la configuración con 'git.ignoreWhitespaceInDiffView'. |
| `` <alt+shift+c> `` | Editar archivo de config | Abrir archivo en el editor externo. |
| `` z `` | Deshacer | Se usará el reflog para determinar qué comando git ejecutar para deshacer el último comando git. Esto no incluye cambios en el working tree; solo se tienen en cuenta los commits. |
| `` Z `` | Rehacer | Se usará el reflog para determinar qué comando git ejecutar para rehacer el último comando git. Esto no incluye cambios en el working tree; solo se tienen en cuenta los commits. |

## Navegación del panel de listas

| Key | Action | Info |
|-----|--------|-------------|
| `` , `` | Página anterior |  |
| `` . `` | Página siguiente |  |
| `` <, <home> `` | Ir al principio |  |
| `` >, <end> `` | Ir al final |  |
| `` v `` | Alternar selección de rango |  |
| `` <shift+down> `` | Seleccionar rango abajo |  |
| `` <shift+up> `` | Seleccionar rango arriba |  |
| `` <ctrl+u> `` | Half page up |  |
| `` <ctrl+d> `` | Half page down |  |
| `` / `` | Buscar por texto en la vista actual |  |
| `` H `` | Desplazar a la izquierda |  |
| `` L `` | Desplazar a la derecha |  |
| `` ] `` | Pestaña siguiente |  |
| `` [ `` | Pestaña anterior |  |

## Archivos

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar ruta al portapapeles |  |
| `` <space> `` | Preparar | Alternar preparación del archivo seleccionado. |
| `` <ctrl+b> `` | Filtrar archivos por estado |  |
| `` y `` | Copiar al portapapeles |  |
| `` c `` | Commit | Commit de cambios preparados. |
| `` w `` | Hacer commit sin el hook pre-commit |  |
| `` A `` | Modificar último commit |  |
| `` C `` | Commit de cambios con editor de git |  |
| `` <ctrl+f> `` | Buscar commit base para fixup | Buscar el commit en el que se basan tus cambios actuales para modificarlo o hacerle un fixup. Esto te evita revisar los commits de tu rama uno por uno para ver cuál debe modificarse o recibir un fixup. Ver documentación: <https://github.com/jesseduffield/lazygit/tree/master/docs/Fixup_Commits.md> |
| `` e `` | Editar | Abrir archivo en el editor externo. |
| `` o `` | Abrir archivo | Abrir archivo en la aplicación predeterminada. |
| `` i `` | Ignorar o excluir archivo |  |
| `` r `` | Actualizar archivos |  |
| `` s `` | Stash | Hacer stash de todos los cambios. Para otras variantes, usa el atajo de ver opciones de stash. |
| `` S `` | Ver opciones de stash | Ver opciones de stash (p. ej., de todo, de los cambios preparados o sin preparar). |
| `` a `` | Preparar todos | Alternar preparación de todos los archivos del working tree. |
| `` <enter> `` | Enfocar diff del archivo / Contraer directorio | Si el elemento seleccionado es un archivo, enfoca su diff para actuar sobre bloques o líneas individuales. Si es un directorio, lo contrae o expande. |
| `` d `` | Descartar | Ver opciones para descartar cambios del archivo seleccionado. |
| `` g `` | Ver opciones de reset al upstream |  |
| `` D `` | Restablecer | Ver opciones de reset del working tree (p. ej., vaciarlo por completo). |
| `` ` `` | Alternar vista de árbol | Alternar vista de archivos entre diseño plano y de árbol. El plano muestra todas las rutas en una lista; el de árbol agrupa por directorio.<br><br>El valor predeterminado se cambia en la configuración con 'gui.showFileTree'. |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` M `` | Ver opciones de conflicto de merge | Ver opciones para resolver conflictos de merge. |
| `` f `` | Fetch | Fetch de cambios del remoto. |
| `` - `` | Contraer todo | Contraer todos los directorios en el árbol de archivos |
| `` = `` | Expandir todo | Expandir todos los directorios del árbol de archivos |
| `` <alt+left>, <alt+b> `` | Saltar atrás | Volver a donde mostraste el origen de una línea, seleccionando de nuevo su commit y su línea. |
| `` <alt+right>, <alt+f> `` | Saltar adelante | Avanzar de nuevo al origen de una línea desde la que saltaste atrás, seleccionando de nuevo su commit y su línea. |
| `` 0 `` | Enfocar vista principal |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Archivos del commit

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar ruta al portapapeles |  |
| `` y `` | Copiar al portapapeles |  |
| `` c `` | Cambiar a | Restaurar archivo. Reemplaza el archivo en tu working tree con la versión del commit seleccionado. |
| `` d `` | Descartar | Descartar los cambios de este commit en este archivo. Esto ejecuta un rebase interactivo en segundo plano, por lo que podrías tener un conflicto de merge si un commit posterior también modifica este archivo. |
| `` o `` | Abrir archivo | Abrir archivo en la aplicación predeterminada. |
| `` e `` | Editar | Abrir archivo en el editor externo. |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` <space> `` | Alternar archivo incluido en el parche | Alternar si el archivo se incluye en el parche personalizado. Consulta https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches. |
| `` a `` | Alternar todos | Agregar todos los archivos del commit al parche personalizado o quitarlos de él. Consulta https://github.com/jesseduffield/lazygit#rebase-magic-custom-patches. |
| `` <enter> `` | Enfocar diff del archivo / Alternar directorio | Si hay un archivo seleccionado, enfoca su diff para actuar sobre líneas individuales. Si es un directorio, lo contrae o expande. |
| `` u `` | Mostrar mensaje del commit | Mostrar el mensaje completo del commit en una ventana emergente sobre el diff, sin desplazar el diff ni cambiar su selección. Mientras la ventana está abierta, mueve el mouse sobre un commit en una lista de commits para mostrar su mensaje. |
| `` ` `` | Alternar vista de árbol | Alternar vista de archivos entre diseño plano y de árbol. El plano muestra todas las rutas en una lista; el de árbol agrupa por directorio.<br><br>El valor predeterminado se cambia en la configuración con 'gui.showFileTree'. |
| `` - `` | Contraer todo | Contraer todos los directorios en el árbol de archivos |
| `` = `` | Expandir todo | Expandir todos los directorios del árbol de archivos |
| `` 0 `` | Enfocar vista principal |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Commits

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar hash abreviado del commit al portapapeles |  |
| `` <ctrl+r> `` | Restablecer selección de commits copiados (cherry-pick) |  |
| `` b `` | Ver opciones de bisect |  |
| `` s `` | Squash | Hacer squash del commit seleccionado en el commit que está debajo. El mensaje del commit seleccionado se agregará al del commit inferior. |
| `` f `` | Fixup | Combinar el commit seleccionado con el commit que está debajo. Similar a squash, pero se descartará el mensaje del commit seleccionado. |
| `` c `` | Establecer mensaje de fixup | Establecer la opción de mensaje para el commit fixup. La opción -C indica que se usará el mensaje de este commit en lugar del mensaje del commit de destino. |
| `` r `` | Reformular | Reformular el mensaje del commit seleccionado. |
| `` R `` | Reformular con editor |  |
| `` d `` | Drop | Hacer drop del commit seleccionado. Esto quitará el commit de la rama mediante un rebase. Si el commit realiza cambios de los que dependen commits posteriores, puede que necesites resolver conflictos de merge. |
| `` e `` | Editar (iniciar rebase interactivo) | Editar el commit seleccionado. Úsalo para iniciar un rebase interactivo desde el commit seleccionado. Cuando ya estás en medio de un rebase, marcará el commit seleccionado para editarlo, lo que significa que al continuar el rebase se pausará en él para que puedas hacer cambios. |
| `` i `` | Iniciar rebase interactivo | Iniciar un rebase interactivo para los commits de tu rama. Esto incluirá todos los commits desde el commit HEAD hasta el primer commit de merge o de la rama principal.<br>Si prefieres iniciar un rebase interactivo desde el commit seleccionado, presiona `e`. |
| `` p `` | Elegir | Marcar el commit seleccionado para elegirlo (durante un rebase). Esto significa que el commit se conservará al continuar el rebase. |
| `` F `` | Crear commit fixup | Crear un commit 'fixup!' para el commit seleccionado. Más adelante, puedes presionar `S` en este mismo commit para aplicar todos los commits fixup superiores. |
| `` S `` | Aplicar commits fixup | Hacer squash de todos los commits 'fixup!', ya sea sobre el commit seleccionado o en toda la rama actual (autosquash). |
| `` <ctrl+j>, <alt+down> `` | Bajar commit una posición |  |
| `` <ctrl+k>, <alt+up> `` | Subir commit una posición |  |
| `` V `` | Pegar (cherry-pick) |  |
| `` B `` | Marcar como commit base para rebase | Seleccionar un commit base para el próximo rebase. Al hacer rebase sobre una rama, solo se traerán los commits por encima del commit base. Usa el comando `git rebase --onto`. |
| `` A `` | Modificar | Modificar commit con los cambios preparados. Si el commit seleccionado es el commit HEAD, ejecutará `git commit --amend`. De lo contrario, el commit se modificará mediante un rebase. |
| `` a `` | Modificar atributo del commit | Establecer/restablecer autor o establecer coautor del commit. |
| `` t `` | Revertir | Crear un commit de reversión para el commit seleccionado, que aplica sus cambios en sentido inverso. |
| `` T `` | Etiquetar commit | Crear una nueva etiqueta que apunte al commit seleccionado. Se te pedirá un nombre de etiqueta y una descripción opcional. |
| `` <ctrl+l> `` | Ver opciones del log | Ver opciones para el log de commits, p. ej., cambiar el orden, ocultar el grafo de git o mostrar el grafo de git completo. |
| `` G `` | Abrir pull request en el navegador |  |
| `` <alt+left>, <alt+b> `` | Saltar atrás | Volver a donde mostraste el origen de una línea, seleccionando de nuevo su commit y su línea. |
| `` <alt+right>, <alt+f> `` | Saltar adelante | Avanzar de nuevo al origen de una línea desde la que saltaste atrás, seleccionando de nuevo su commit y su línea. |
| `` <space> `` | Cambiar a | Cambiar al commit seleccionado como HEAD desacoplado. |
| `` y `` | Copiar atributo del commit al portapapeles | Copiar atributo del commit al portapapeles (p. ej., hash, URL, diff, mensaje, autor). |
| `` o `` | Abrir commit en el navegador |  |
| `` n `` | Crear nueva rama a partir del commit |  |
| `` N `` | Mover commits a nueva rama | Crear una nueva rama y mover a ella los commits sin push de la rama actual. Útil si querías empezar trabajo nuevo y olvidaste crear una rama nueva antes.<br><br>Ten en cuenta que esto ignora la selección: la nueva rama siempre se crea desde la rama principal o apilada sobre la rama actual (tú eliges cuál). |
| `` w `` | Nuevo worktree |  |
| `` g `` | Restablecer | Ver opciones de reset (soft/mixed/hard) sobre el elemento seleccionado. |
| `` C `` | Copiar (cherry-pick) | Marcar el commit como copiado. Luego, en la vista de commits locales, puedes presionar `V` para pegar (cherry-pick) el/los commit(s) copiado(s) en tu rama activa. En cualquier momento puedes presionar `<esc>` para cancelar la selección. |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` u `` | Mostrar mensaje del commit | Mostrar el mensaje completo del commit en una ventana emergente sobre el diff, sin desplazar el diff ni cambiar su selección. Mientras la ventana está abierta, mueve el mouse sobre un commit en una lista de commits para mostrar su mensaje. |
| `` * `` | Seleccionar commits de la rama actual |  |
| `` 0 `` | Enfocar vista principal |  |
| `` <enter> `` | Ver archivos |  |
| `` / `` | Buscar por texto en la vista actual |  |

## Cuadro de entrada

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Confirmar |  |
| `` <esc> `` | Cerrar/Cancelar |  |

## Estado

| Key | Action | Info |
|-----|--------|-------------|
| `` e `` | Editar archivo de config | Abrir archivo en el editor externo. |
| `` u `` | Buscar actualización |  |
| `` <enter> `` | Cambiar a un repo reciente |  |
| `` a, \| `` | Ver/alternar log de todas las ramas |  |
| `` A, \ `` | Ver/alternar log de todas las ramas (inverso) |  |
| `` 0 `` | Enfocar vista principal |  |

## Etiquetas

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar etiqueta al portapapeles |  |
| `` b `` | Ver opciones de bisect |  |
| `` <space> `` | Cambiar a | Cambiar a la etiqueta seleccionada como HEAD desacoplado. |
| `` n `` | Nueva etiqueta | Crear una nueva etiqueta desde el commit actual. Se te pedirá un nombre de etiqueta y una descripción opcional. |
| `` w `` | Nuevo worktree |  |
| `` d `` | Eliminar | Ver opciones de eliminación para etiqueta local/remota. |
| `` P `` | Push de etiqueta | Hacer push de la etiqueta seleccionada a un remoto. Se te pedirá que selecciones un remoto. |
| `` e `` | Show/hide in commit graph | Toggle showing the commits of the selected items in the commits panel, also while the whole git graph is off. |
| `` g `` | Restablecer | Ver opciones de reset (soft/mixed/hard) sobre el elemento seleccionado. |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` 0 `` | Enfocar vista principal |  |
| `` <enter> `` | Ver commits |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Mensaje del commit

| Key | Action | Info |
|-----|--------|-------------|
| `` <esc> `` | Cerrar |  |
| `` u `` | Cerrar |  |
| `` <up>, k `` | Desplazar arriba |  |
| `` <down>, j `` | Desplazar abajo |  |
| `` H `` | Desplazar a la izquierda |  |
| `` L `` | Desplazar a la derecha |  |

## Menú

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Ejecutar |  |
| `` <esc> `` | Cerrar/Cancelar |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Panel de confirmación

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Confirmar |  |
| `` <esc> `` | Cerrar/Cancelar |  |
| `` <ctrl+o> `` | Copiar al portapapeles |  |

## Panel principal (merge)

| Key | Action | Info |
|-----|--------|-------------|
| `` <space> `` | Elegir bloque |  |
| `` b `` | Elegir ambos bloques |  |
| `` <up>, k `` | Bloque anterior |  |
| `` <down>, j `` | Bloque siguiente |  |
| `` <left>, h `` | Conflicto anterior |  |
| `` <right>, l `` | Conflicto siguiente |  |
| `` z `` | Deshacer | Deshacer última resolución de conflictos de merge. |
| `` e `` | Editar archivo | Abrir archivo en el editor externo. |
| `` <enter> `` | Show origin of hunk | Select the commit that last changed the lines of the selected hunk, and select the lines in the diff of that commit. If different commits last changed the lines, select the one that changed them most recently. For a hunk without lines, select the commit that deleted the lines that the other side of the conflict changes. |
| `` o `` | Abrir archivo | Abrir archivo en la aplicación predeterminada. |
| `` M `` | Ver opciones de conflicto de merge | Ver opciones para resolver conflictos de merge. |
| `` <esc> `` | Volver al panel de archivos |  |
| `` <alt+left>, <alt+b> `` | Saltar atrás | Volver a donde mostraste el origen de una línea, seleccionando de nuevo su commit y su línea. |
| `` <alt+right>, <alt+f> `` | Saltar adelante | Avanzar de nuevo al origen de una línea desde la que saltaste atrás, seleccionando de nuevo su commit y su línea. |

## Panel principal (normal)

| Key | Action | Info |
|-----|--------|-------------|
| `` <mouse wheel down> (fn+up) `` | Desplazar abajo |  |
| `` <mouse wheel up> (fn+down) `` | Desplazar arriba |  |
| `` <tab> `` | Cambiar panel de diff | Cambiar al otro panel de diff enfocado. |
| `` a `` | Alternar selección de bloque | Alternar entre selección línea a línea y por bloque. |
| `` v `` | Alternar selección de rango |  |
| `` e `` | Editar archivo | Abrir archivo en el editor externo. |
| `` <space> `` | Preparar | Alternar selección preparada / sin preparar. |
| `` d `` | Descartar | Discard the selected change. If it is staged, discard it from both the index and the working tree. |
| `` E `` | Editar bloque | Editar bloque seleccionado en editor externo. |
| `` <ctrl+o> `` | Copiar líneas seleccionadas del diff al portapapeles |  |
| `` <left>, h `` | Ir al bloque anterior |  |
| `` <right>, l `` | Ir al bloque siguiente |  |
| `` N `` | Ir al archivo anterior |  |
| `` n `` | Ir al archivo siguiente |  |
| `` <ctrl+g> `` | Ir al archivo |  |
| `` G `` | Abrir pull request en la línea seleccionada | Abrir el pull request de la rama en el navegador, en la línea seleccionada, para poder comentarla allí. Solo se encuentran pull requests en GitHub. |
| `` <enter> `` | Mostrar origen de la línea | Select the commit that last changed the selected line, and select the line in the diff of that commit. This works for deleted lines and context lines, and for an added line that replaces lines: it stands for the most similar of the lines that it replaces, or for all of them if none is similar enough. If several lines are selected, it selects the commit that changed one of them most recently. |
| `` M `` | Find matching diff line | Select the line on the other side of the diff that is most similar to the selected line: for an added line, a deleted line, and for a deleted line, an added line. This finds the line that an added line replaces when the diff doesn't show the two next to each other, for example because the line was moved. Press the key again to go to the next match, and after the last one, back to the line where you started. |
| `` <esc> `` | Volver al panel lateral |  |
| `` c `` | Commit | Commit de cambios preparados. |
| `` w `` | Hacer commit sin el hook pre-commit |  |
| `` C `` | Commit de cambios con editor de git |  |
| `` <ctrl+f> `` | Buscar commit base para fixup | Buscar el commit en el que se basan tus cambios actuales para modificarlo o hacerle un fixup. Esto te evita revisar los commits de tu rama uno por uno para ver cuál debe modificarse o recibir un fixup. Ver documentación: <https://github.com/jesseduffield/lazygit/tree/master/docs/Fixup_Commits.md> |
| `` u `` | Mostrar mensaje del commit | Mostrar el mensaje completo del commit en una ventana emergente sobre el diff, sin desplazar el diff ni cambiar su selección. Mientras la ventana está abierta, mueve el mouse sobre un commit en una lista de commits para mostrar su mensaje. |
| `` <alt+left>, <alt+b> `` | Saltar atrás | Volver a donde mostraste el origen de una línea, seleccionando de nuevo su commit y su línea. |
| `` <alt+right>, <alt+f> `` | Saltar adelante | Avanzar de nuevo al origen de una línea desde la que saltaste atrás, seleccionando de nuevo su commit y su línea. |
| `` / `` | Buscar por texto en la vista actual |  |

## Ramas locales

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar nombre de la rama al portapapeles |  |
| `` b `` | Ver opciones de bisect |  |
| `` i `` | Mostrar opciones de git-flow |  |
| `` <space> `` | Cambiar a | Cambiar al elemento seleccionado. |
| `` n `` | Nueva rama |  |
| `` N `` | Mover commits a nueva rama | Crear una nueva rama y mover a ella los commits sin push de la rama actual. Útil si querías empezar trabajo nuevo y olvidaste crear una rama nueva antes.<br><br>Ten en cuenta que esto ignora la selección: la nueva rama siempre se crea desde la rama principal o apilada sobre la rama actual (tú eliges cuál). |
| `` w `` | Nuevo worktree |  |
| `` o `` | Crear pull request |  |
| `` O `` | Ver opciones para crear pull request |  |
| `` G `` | Abrir pull request en el navegador |  |
| `` <ctrl+y> `` | Copiar URL del pull request al portapapeles |  |
| `` c `` | Cambiar por nombre | Cambiar por nombre. En el cuadro de entrada puedes ingresar '-' para cambiar a la rama anterior. |
| `` - `` | Cambiar a la rama anterior |  |
| `` F `` | Forzar cambio | Forzar el cambio a la rama seleccionada. Esto descartará todos los cambios locales en tu working directory antes de cambiar a la rama seleccionada. |
| `` d `` | Eliminar | Ver opciones de eliminación para rama local/remota. |
| `` r `` | Rebase | Hacer rebase de la rama activa sobre la rama seleccionada. |
| `` M `` | Merge | Ver opciones para hacer merge del elemento seleccionado en la rama actual (merge normal, squash merge) |
| `` f `` | Fast-forward | Hacer fast-forward de la rama seleccionada desde su upstream. Si la rama ha divergido de su upstream porque la rama upstream fue reescrita y no tiene commits propios, se restablece a su upstream en su lugar. Esto requiere tener los reflogs habilitados; un repositorio bare no los conserva de forma predeterminada (core.logAllRefUpdates). |
| `` T `` | Nueva etiqueta |  |
| `` e `` | Show/hide in commit graph | Toggle showing the commits of the selected items in the commits panel, also while the whole git graph is off. |
| `` s `` | Orden |  |
| `` g `` | Restablecer |  |
| `` R `` | Renombrar rama |  |
| `` u `` | Ver opciones de upstream | Ver opciones relacionadas con el upstream de la rama, p. ej., establecer/quitar el upstream y restablecer al upstream. |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` 0 `` | Enfocar vista principal |  |
| `` <enter> `` | Ver commits |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Ramas remotas

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar nombre de la rama al portapapeles |  |
| `` <space> `` | Cambiar a | Cambiar a una nueva rama local basada en la rama remota seleccionada, o a la rama remota como HEAD desacoplado. |
| `` n `` | Nueva rama |  |
| `` w `` | Nuevo worktree |  |
| `` M `` | Merge | Ver opciones para hacer merge del elemento seleccionado en la rama actual (merge normal, squash merge) |
| `` r `` | Rebase | Hacer rebase de la rama activa sobre la rama seleccionada. |
| `` d `` | Eliminar | Eliminar la rama remota del remoto. |
| `` u `` | Establecer como upstream | Establecer la rama remota seleccionada como upstream de la rama activa. |
| `` e `` | Show/hide in commit graph | Toggle showing the commits of the selected items in the commits panel, also while the whole git graph is off. |
| `` s `` | Orden |  |
| `` g `` | Restablecer | Ver opciones de reset (soft/mixed/hard) sobre el elemento seleccionado. |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` b `` | Ver opciones de bisect |  |
| `` 0 `` | Enfocar vista principal |  |
| `` <enter> `` | Ver commits |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Reflog

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar hash abreviado del commit al portapapeles |  |
| `` b `` | Ver opciones de bisect |  |
| `` <space> `` | Cambiar a | Cambiar al commit seleccionado como HEAD desacoplado. |
| `` y `` | Copiar atributo del commit al portapapeles | Copiar atributo del commit al portapapeles (p. ej., hash, URL, diff, mensaje, autor). |
| `` o `` | Abrir commit en el navegador |  |
| `` n `` | Crear nueva rama a partir del commit |  |
| `` N `` | Mover commits a nueva rama | Crear una nueva rama y mover a ella los commits sin push de la rama actual. Útil si querías empezar trabajo nuevo y olvidaste crear una rama nueva antes.<br><br>Ten en cuenta que esto ignora la selección: la nueva rama siempre se crea desde la rama principal o apilada sobre la rama actual (tú eliges cuál). |
| `` w `` | Nuevo worktree |  |
| `` g `` | Restablecer | Ver opciones de reset (soft/mixed/hard) sobre el elemento seleccionado. |
| `` C `` | Copiar (cherry-pick) | Marcar el commit como copiado. Luego, en la vista de commits locales, puedes presionar `V` para pegar (cherry-pick) el/los commit(s) copiado(s) en tu rama activa. En cualquier momento puedes presionar `<esc>` para cancelar la selección. |
| `` <ctrl+r> `` | Restablecer selección de commits copiados (cherry-pick) |  |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` u `` | Mostrar mensaje del commit | Mostrar el mensaje completo del commit en una ventana emergente sobre el diff, sin desplazar el diff ni cambiar su selección. Mientras la ventana está abierta, mueve el mouse sobre un commit en una lista de commits para mostrar su mensaje. |
| `` * `` | Seleccionar commits de la rama actual |  |
| `` 0 `` | Enfocar vista principal |  |
| `` <enter> `` | Ver commits |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Remotos

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar nombre del remoto al portapapeles |  |
| `` <enter> `` | Ver ramas |  |
| `` n `` | Nuevo remoto |  |
| `` d `` | Quitar | Quitar el remoto seleccionado. Las ramas locales que sigan una rama remota de este remoto no se verán afectadas. |
| `` e `` | Editar | Editar el nombre o la URL del remoto seleccionado. |
| `` f `` | Fetch | Hacer fetch de las actualizaciones del repositorio remoto. Esto obtiene nuevos commits y ramas sin hacer merge en tus ramas locales. |
| `` F `` | Agregar remoto fork | Agregar rápidamente un remoto fork reemplazando al propietario en la URL de origin y, opcionalmente, cambiar a una rama del nuevo remoto. |
| `` / `` | Filtrar por texto en la vista actual |  |

## Repositories

| Key | Action | Info |
|-----|--------|-------------|
| `` <space> `` | Cambiar | Switch to the selected repository. |
| `` e `` | Editar archivo de config | Abrir archivo en el editor externo. |
| `` u `` | Buscar actualización |  |
| `` f `` | Fetch all repositories | Fetch every listed repository. Each row then shows how many commits its branch is behind (↓) and ahead of (↑) its upstream. |
| `` F `` | Pull all repositories (fast-forward only) | Pull the checked-out branch of every listed repository. Branches that diverged from their upstream are left alone and reported. Branches without an upstream are skipped. |
| `` <ctrl+b> `` | Show only repositories behind upstream | Toggle between all repositories and only those whose branch is behind its upstream. Fetch all repositories first to see new commits. |
| `` / `` | Filtrar por texto en la vista actual |  |

## Resumen del commit

| Key | Action | Info |
|-----|--------|-------------|
| `` <enter> `` | Confirmar |  |
| `` <esc> `` | Cerrar |  |

## Secundario

| Key | Action | Info |
|-----|--------|-------------|
| `` <tab> `` | Cambiar panel de diff | Cambiar al otro panel de diff enfocado. |
| `` a `` | Alternar selección de bloque | Alternar entre selección línea a línea y por bloque. |
| `` v `` | Alternar selección de rango |  |
| `` e `` | Editar archivo | Abrir archivo en el editor externo. |
| `` <space> `` | Preparar | Alternar selección preparada / sin preparar. |
| `` d `` | Descartar | Discard the selected change. If it is staged, discard it from both the index and the working tree. |
| `` E `` | Editar bloque | Editar bloque seleccionado en editor externo. |
| `` <ctrl+o> `` | Copiar líneas seleccionadas del diff al portapapeles |  |
| `` <left>, h `` | Ir al bloque anterior |  |
| `` <right>, l `` | Ir al bloque siguiente |  |
| `` N `` | Ir al archivo anterior |  |
| `` n `` | Ir al archivo siguiente |  |
| `` <ctrl+g> `` | Ir al archivo |  |
| `` G `` | Abrir pull request en la línea seleccionada | Abrir el pull request de la rama en el navegador, en la línea seleccionada, para poder comentarla allí. Solo se encuentran pull requests en GitHub. |
| `` <enter> `` | Mostrar origen de la línea | Select the commit that last changed the selected line, and select the line in the diff of that commit. This works for deleted lines and context lines, and for an added line that replaces lines: it stands for the most similar of the lines that it replaces, or for all of them if none is similar enough. If several lines are selected, it selects the commit that changed one of them most recently. |
| `` M `` | Find matching diff line | Select the line on the other side of the diff that is most similar to the selected line: for an added line, a deleted line, and for a deleted line, an added line. This finds the line that an added line replaces when the diff doesn't show the two next to each other, for example because the line was moved. Press the key again to go to the next match, and after the last one, back to the line where you started. |
| `` <esc> `` | Volver al panel lateral |  |
| `` c `` | Commit | Commit de cambios preparados. |
| `` w `` | Hacer commit sin el hook pre-commit |  |
| `` C `` | Commit de cambios con editor de git |  |
| `` <ctrl+f> `` | Buscar commit base para fixup | Buscar el commit en el que se basan tus cambios actuales para modificarlo o hacerle un fixup. Esto te evita revisar los commits de tu rama uno por uno para ver cuál debe modificarse o recibir un fixup. Ver documentación: <https://github.com/jesseduffield/lazygit/tree/master/docs/Fixup_Commits.md> |
| `` u `` | Mostrar mensaje del commit | Mostrar el mensaje completo del commit en una ventana emergente sobre el diff, sin desplazar el diff ni cambiar su selección. Mientras la ventana está abierta, mueve el mouse sobre un commit en una lista de commits para mostrar su mensaje. |
| `` <alt+left>, <alt+b> `` | Saltar atrás | Volver a donde mostraste el origen de una línea, seleccionando de nuevo su commit y su línea. |
| `` <alt+right>, <alt+f> `` | Saltar adelante | Avanzar de nuevo al origen de una línea desde la que saltaste atrás, seleccionando de nuevo su commit y su línea. |
| `` / `` | Buscar por texto en la vista actual |  |

## Stash

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar ref del stash al portapapeles |  |
| `` <space> `` | Aplicar | Aplicar la entrada del stash a tu working directory. |
| `` g `` | Pop | Aplicar la entrada del stash a tu working directory y quitar la entrada del stash. |
| `` d `` | Drop | Quitar la entrada del stash de la lista de stash. |
| `` n `` | Nueva rama | Crear una nueva rama a partir de la entrada del stash seleccionada. Esto funciona haciendo que git cambie al commit desde el que se creó la entrada del stash, cree una nueva rama desde ese commit y luego aplique la entrada del stash a la nueva rama como un commit adicional. |
| `` w `` | Nuevo worktree |  |
| `` r `` | Renombrar stash |  |
| `` 0 `` | Enfocar vista principal |  |
| `` <enter> `` | Ver archivos |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Sub-commits

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar hash abreviado del commit al portapapeles |  |
| `` b `` | Ver opciones de bisect |  |
| `` <alt+left>, <alt+b> `` | Saltar atrás | Volver a donde mostraste el origen de una línea, seleccionando de nuevo su commit y su línea. |
| `` <alt+right>, <alt+f> `` | Saltar adelante | Avanzar de nuevo al origen de una línea desde la que saltaste atrás, seleccionando de nuevo su commit y su línea. |
| `` <space> `` | Cambiar a | Cambiar al commit seleccionado como HEAD desacoplado. |
| `` y `` | Copiar atributo del commit al portapapeles | Copiar atributo del commit al portapapeles (p. ej., hash, URL, diff, mensaje, autor). |
| `` o `` | Abrir commit en el navegador |  |
| `` n `` | Crear nueva rama a partir del commit |  |
| `` N `` | Mover commits a nueva rama | Crear una nueva rama y mover a ella los commits sin push de la rama actual. Útil si querías empezar trabajo nuevo y olvidaste crear una rama nueva antes.<br><br>Ten en cuenta que esto ignora la selección: la nueva rama siempre se crea desde la rama principal o apilada sobre la rama actual (tú eliges cuál). |
| `` w `` | Nuevo worktree |  |
| `` g `` | Restablecer | Ver opciones de reset (soft/mixed/hard) sobre el elemento seleccionado. |
| `` C `` | Copiar (cherry-pick) | Marcar el commit como copiado. Luego, en la vista de commits locales, puedes presionar `V` para pegar (cherry-pick) el/los commit(s) copiado(s) en tu rama activa. En cualquier momento puedes presionar `<esc>` para cancelar la selección. |
| `` <ctrl+r> `` | Restablecer selección de commits copiados (cherry-pick) |  |
| `` <ctrl+t> `` | Abrir herramienta de diff externa (git difftool) |  |
| `` u `` | Mostrar mensaje del commit | Mostrar el mensaje completo del commit en una ventana emergente sobre el diff, sin desplazar el diff ni cambiar su selección. Mientras la ventana está abierta, mueve el mouse sobre un commit en una lista de commits para mostrar su mensaje. |
| `` * `` | Seleccionar commits de la rama actual |  |
| `` 0 `` | Enfocar vista principal |  |
| `` <enter> `` | Ver archivos |  |
| `` / `` | Buscar por texto en la vista actual |  |

## Submódulos

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar nombre del submódulo al portapapeles |  |
| `` <enter> `` | Entrar | Entrar al submódulo. Tras entrar al submódulo, puedes presionar `<esc>` para volver al repo padre. |
| `` d `` | Quitar | Quitar el submódulo seleccionado y su directorio correspondiente. |
| `` u `` | Actualizar | Actualizar submódulo seleccionado. |
| `` n `` | Nuevo submódulo |  |
| `` e `` | Actualizar URL del submódulo |  |
| `` i `` | Inicializar | Inicializar el submódulo seleccionado para prepararlo antes de hacer fetch. Probablemente quieras ejecutar luego la acción 'Actualizar' para obtener el submódulo. |
| `` b `` | Ver opciones de submódulos en lote |  |
| `` / `` | Filtrar por texto en la vista actual |  |

## Worktrees

| Key | Action | Info |
|-----|--------|-------------|
| `` <ctrl+o> `` | Copiar nombre del worktree al portapapeles |  |
| `` n `` | Nuevo worktree |  |
| `` <space> `` | Cambiar | Cambiar al worktree seleccionado. |
| `` o `` | Abrir en editor |  |
| `` d `` | Quitar | Quitar el worktree seleccionado. Esto eliminará tanto el directorio del worktree como los metadatos del worktree en el directorio .git. |
| `` / `` | Filtrar por texto en la vista actual |  |
