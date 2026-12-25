# NexoTerm

Terminal gráfico para Linux escrito en Go. GoGPU y gg dibujan la interfaz;
Charm VT interpreta la salida del pseudoterminal. El código propio tiene
[licencia MIT](LICENSE).

- **Terminal local:** ejecuta el shell de la cuenta en una pestaña independiente.
- **SSH y SFTP:** ejecuta OpenSSH; usa la configuración, el agente, las llaves
  y la validación de host de OpenSSH. No almacena contraseñas.
- **Perfiles:** guarda host, usuario y puerto en
  `~/.config/nexoterm/sessions.json` (o bajo `XDG_CONFIG_HOME`). Un perfil
  guarda también el modo elegido y se puede buscar o editar desde la barra lateral.
  Si un archivo de configuración no se puede leer, NexoTerm avisa al iniciar y
  lo conserva con el sufijo `.ilegible-FECHA` antes de guardar otro.
- **Archivos remotos:** explora carpetas, sube y descarga archivos desde la
  vista SFTP. Desde una pestaña SSH, «Abrir archivos» crea otra conexión al
  mismo destino. Las transferencias gráficas no sobrescriben archivos.
- **SFTP consola:** usa comandos como `ls`, `put archivo` o `get archivo`
  para opciones adicionales, como transferencias recursivas.

Interfaz nativa inspirada en los componentes de [shadcn/ui](https://ui.shadcn.com/docs/components):
menús desplegables, menús contextuales, diálogos, iconos y tema claro/oscuro.
Haz clic derecho sobre una pestaña, un perfil, la terminal o una fila del
explorador para ver sus acciones. En X11, el menú contextual es una ventana
emergente que puede rebasar los bordes de NexoTerm. Usa las flechas e Intro
para elegir una acción, o pulsa Esc o haz clic fuera para cerrar el menú.

Atajos: Ctrl+Mayús+T (local), Ctrl+Mayús+N (SSH), Ctrl+Mayús+W (cerrar),
Ctrl+Tab (cambiar pestaña), Ctrl+Mayús+F (buscar perfiles),
Ctrl+Mayús+P (paleta), Ctrl+Mayús+C (copiar selección) y Ctrl+Mayús+V (pegar).
Usa la rueda o Mayús+RePág/AvPág para el historial.

Programas como `htop` o `vim` reciben el ratón si lo piden. Mantén pulsada
Mayús para seleccionar texto o abrir el menú contextual mientras tanto.

La interfaz usa Geist y la terminal usa Geist Mono. Las fuentes se incluyen
en el binario bajo la [licencia OFL 1.1](ui/fonts/OFL-Geist.txt).

## Espacio de trabajo

- **Inicio rápido:** escribe un destino SSH como `usuario@host:puerto`
  o abre un perfil guardado desde las tarjetas de Inicio.
- **Paneles:** elige una vista simple, dos columnas, dos filas o una cuadrícula.
  Haz clic en un panel para darle el teclado. Solo recibe texto el panel activo.
- **Barra lateral:** alterna entre perfiles y sesiones SFTP. El botón de panel
  de la barra superior muestra u oculta la barra lateral.

El diseño sigue la maqueta HTML v2: barra de título, menú de aplicación,
búsqueda centrada, barra de acciones separada y panel de sesiones. No importa
los datos simulados de la maqueta. En X11 la barra personalizada permite
arrastrar, redimensionar, minimizar, maximizar/restaurar y cerrar la ventana.
En Wayland se conservan las decoraciones del compositor y los menús internos.
Más atajos: Ctrl+Mayús+B (barra lateral) y Ctrl+, (ajustes). Fuera de una
terminal también funcionan Ctrl+K (paleta), Ctrl+N (nueva sesión) y Ctrl+B
(barra lateral); en una terminal activa, esas teclas llegan al programa.

## Herramientas del espacio de trabajo

- **Túneles SSH:** desde el gestor puedes iniciar reenvío local, remoto o SOCKS5
  con OpenSSH. La pestaña del túnel recibe las solicitudes de autenticación y
  muestra errores; se puede cerrar desde el gestor. Se solicita escucha en
  loopback. El servidor SSH debe permitir el reenvío solicitado.
- **Macros y MultiExec:** guarda comandos de una línea y ábrelos en el cuadro
  de confirmación antes de enviarlos. MultiExec usa solo terminales locales y
  SSH visibles: no replica pulsaciones ni envía a pestañas ocultas, a SFTP o
  a consolas seriales.
- **Ajustes:** modifica el tamaño de Geist Mono, alterna el tema y activa el
  reenvío X11 de OpenSSH para nuevas sesiones. NexoTerm no inicia un servidor
  X11 propio.
- **Protocolos opcionales:** RDP emplea FreeRDP y abre una ventana separada.
  Serial usa Picocom y un dispositivo de Linux, como `/dev/ttyUSB0`.
  WSL no está disponible en esta compilación para Linux.
- **Perfiles y archivos:** agrupa perfiles en carpetas plegables, guarda y abre
  un perfil desde el mismo diálogo, y navega a rutas SFTP desde la tabla.
  La vista amplia muestra los permisos de los archivos remotos.

## Ejecutar o instalar

En Linux AMD64 con un escritorio X11 o Wayland, OpenSSH y un controlador
Vulkan, ejecuta `./dist/nexoterm`. En Debian, Ubuntu o Linux Mint puedes
instalar el paquete desde el directorio del proyecto:

```sh
sudo apt install ./dist/nexoterm_0.1.0_amd64.deb
```

## Verificar la distribución

Compara por un canal confiable la huella de la clave del firmante antes de
confiar en ella. La clave de NexoTerm es una clave local de distribución,
no una firma de Debian ni una certificación externa. El DEB lleva una
firma OpenPGP separada, no una firma integrada que APT verifique al instalar.

```sh
cd dist
gpg --show-keys --with-fingerprint nexoterm-signing-key.gpg
gpgv --keyring "$PWD/nexoterm-signing-key.gpg" SHA256SUMS.asc SHA256SUMS
sha256sum -c SHA256SUMS
gpgv --keyring "$PWD/nexoterm-signing-key.gpg" nexoterm.asc nexoterm
gpgv --keyring "$PWD/nexoterm-signing-key.gpg" nexoterm_0.1.0_amd64.deb.asc nexoterm_0.1.0_amd64.deb
```

## Compilar

Go 1.27 o posterior. No requiere CGO. En Debian o Ubuntu necesitas además
`dpkg-deb`, `gpg` y `gpgv` para empaquetar:

```sh
CGO_ENABLED=0 go build -buildvcs=false .
SIGNER=HUELLA GPG_HOME=/ruta/a/llavero ./packaging/release.sh
```

## Probar

```sh
go test ./...
NEXOTERM_TEST_SFTP=1 go test ./...   # incluye SSH y SFTP; requiere OpenSSH
```

Las pruebas visuales comparan cada pantalla con las imágenes de
`internal/app/testdata/golden`, y los componentes con las de `ui/testdata/golden`.
Si una cambia, las imágenes esperada, obtenida y diferencia quedan en la carpeta
`testdata/diferencias` correspondiente. Para aceptar un cambio intencionado, ejecuta
`go test ./... -update` y revisa las imágenes antes de guardarlas.
`scripts/smoke.sh` abre la aplicación real en una pantalla virtual.

## Biblioteca de interfaz

Los componentes nativos se pueden reutilizar sin la terminal. Consulta la
[API y el catálogo de Nexo UI](ui/README.md).
