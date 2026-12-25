# Nexo UI

Componentes nativos para GoGPU, con licencia [MIT](../LICENSE). La biblioteca está
inspirada en shadcn/ui: no ejecuta React, Tailwind ni un navegador. Su API es de
Go y no busca compatibilidad con el catálogo web de shadcn.

## Qué incluye

| Área | Componentes |
| --- | --- |
| Tema | Tokens semánticos, paletas clara y oscura, radio, tipografía configurable |
| Acciones | Botones con variantes y estados, iconos vectoriales, insignias, teclas y separadores |
| Formularios | Campo de texto con selección, teclado, portapapeles y desplazamiento; checkbox, radio y switch |
| Superficies | Tarjeta, diálogo, pestaña y progreso |
| Menús | Desplegable anclado, menú contextual, paleta filtrable y listas desplazables |
| Interacción | Orden de foco cíclico, navegación por teclado y áreas pulsables de menú |

NexoTerm usa la misma biblioteca para la barra superior, pestañas, diálogo de
conexión, búsqueda, menús y paleta de comandos. La terminal, la lista de
servidores y SFTP permanecen en la aplicación.

## Usar en otra ventana GoGPU

Crea un estilo por ventana con `ui.DefaultStyle(ui.Dark())` o configura
`ui.Style` con tus propias fuentes. Las coordenadas están en puntos lógicos.
No se necesita un servidor ni un paso de generación de CSS. El estilo usa
[Geist](https://vercel.com/font) para la interfaz y Geist Mono está disponible
para contenido monoespaciado. Los TTF originales proceden del paquete
[geist 1.10.0](https://www.npmjs.com/package/geist/v/1.10.0) y se distribuyen
con su [licencia OFL](fonts/OFL-Geist.txt).

```go
import "nexoterm.local/nexoterm/ui"

// Dentro del callback de dibujo de un ggcanvas.Canvas:
box := ui.Bounds(24, 24, 144, 34)
style.DrawButton(g, box, ui.Button{
    Text:    "Nueva sesión",
    Icon:    "plus",
    Variant: ui.Default,
    State:   ui.ControlState{Hovered: box.Contains(mouseX, mouseY)},
})
```

La aplicación conserva el estado y dirige los eventos. Para un campo enlaza
`TextInput.HandleKey` con las pulsaciones, `Insert` con el texto confirmado
y `Style.InputOffset` con el clic. Para un menú, conserva `*ui.Menu`, registra
las áreas que devuelve `Style.DrawMenu` y procésalas con `Menu.HandleKey`.
En un diálogo, `FocusOrder` mantiene Tab y Mayús+Tab dentro del grupo.
Consulta el [catálogo de ejemplo](../cmd/ui-catalog/main.go) para ver un host GoGPU
completo. Desde la raíz del proyecto:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/ui-catalog
```

## Referencias oficiales

[Temas](https://ui.shadcn.com/docs/theming),
[botones](https://ui.shadcn.com/docs/components/button),
[campos](https://ui.shadcn.com/docs/components/field),
[diálogos](https://ui.shadcn.com/docs/components/dialog),
[pestañas](https://ui.shadcn.com/docs/components/tabs),
[menús contextuales](https://ui.shadcn.com/docs/components/context-menu) y
[paleta de comandos](https://ui.shadcn.com/docs/components/command).
