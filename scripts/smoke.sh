#!/bin/sh
# Abre NexoTerm en una pantalla virtual y comprueba que dibuja, que el teclado
# llega al shell y que aparece el menú contextual. Requiere Xvfb, xdotool,
# ImageMagick y un controlador Vulkan (mesa-vulkan-drivers sirve).
# Uso: xvfb-run -a -s '-screen 0 1230x830x24' scripts/smoke.sh BINARIO [CAPTURA]
set -eu

binary=$1
shot=${2:-}
work=$(mktemp -d)
export XDG_CONFIG_HOME="$work/config" SHELL=/bin/sh
unset WAYLAND_DISPLAY

"$binary" > "$work/log" 2>&1 &
app=$!

finish() {
    code=$?
    if [ -n "$shot" ]; then import -window root "$shot" || true; fi
    kill "$app" 2>/dev/null || true
    if [ "$code" -ne 0 ]; then cat "$work/log"; fi
    rm -rf "$work"
}
trap finish EXIT

# wait_for DESCRIPCIÓN ORDEN...: reintenta durante 20 segundos.
wait_for() {
    what=$1
    shift
    tries=0
    until "$@"; do
        tries=$((tries + 1))
        if [ "$tries" -ge 40 ] || ! kill -0 "$app" 2>/dev/null; then
            echo "Falló: $what" >&2
            exit 1
        fi
        sleep 0.5
    done
    echo "Correcto: $what"
}

windows() { xdotool search --onlyvisible --name '.*' 2>/dev/null | wc -l; }
window_visible() { xdotool search --onlyvisible --name '^NexoTerm$' > /dev/null 2>&1; }
drawn() { [ "$(import -window root -format '%k' info:)" -gt 50 ]; }
typed() {
    xdotool type --delay 20 "touch $work/ok"
    xdotool key Return
    sleep 0.5
    [ -e "$work/ok" ]
}
menu_open() {
    xdotool mousemove 700 400 click 3
    sleep 0.5
    [ "$(windows)" -gt "$before" ]
}

wait_for "la ventana se abre" window_visible
wait_for "la interfaz se dibuja" drawn
wait_for "el teclado llega al shell" typed
before=$(windows)
wait_for "el menú contextual se abre" menu_open
