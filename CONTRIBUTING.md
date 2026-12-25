# Contribuir a NexoTerm

## Dónde está cada cosa

| Paquete | Contenido |
| --- | --- |
| `main.go` | Opciones de la línea de comandos y arranque |
| `internal/app` | Ventana, dibujo, teclado, ratón y menús |
| `internal/session` | Terminales, SSH, SFTP, túneles, RDP y serial |
| `internal/config` | Perfiles, macros, ajustes y su guardado |
| `internal/golden` | Comparación de imágenes para las pruebas |
| `ui` | Componentes reutilizables; no conocen NexoTerm |

`config` no importa ningún otro paquete del proyecto, `session` solo importa
`config`, y ninguno de los dos dibuja nada. La maqueta original está en
`docs/maqueta.html`.

En `internal/app`, el estado de la ventana está repartido en partes en
`state.go`. Los atajos se definen una sola vez, en `shortcuts.go`; el teclado,
los menús y la ayuda los leen de ahí. Las posiciones se calculan desde
`headerBottom` y `toolbarRow`.

## Antes de enviar un cambio

```sh
gofmt -l .
go vet ./...
NEXOTERM_TEST_SFTP=1 go test ./...
```

Si cambias algo visible, ejecuta `go test ./... -update` y revisa las imágenes
modificadas: forman parte del cambio. GitHub repite estas pruebas y abre la
aplicación real en cada pull request.
