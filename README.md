# dia

App de terminal para organizar el día a día. Todo son archivos de texto plano en `~/main`.

## Instalación

```bash
mise use go
go build -o ~/.local/bin/dia ./cmd/dia/
```

## Uso

```bash
dia
```

| Tecla | Acción |
|---|---|
| `1`–`5` | Cambiar vista (Hoy / Tareas / Proyectos / Calendario / Stats) |
| `j` / `k` | Mover cursor |
| `g` / `G` | Inicio / fin |
| `x` o `espacio` | Marcar tarea hecha |
| `e` | Abrir en `$EDITOR` |
| `dd` | Borrar tarea |
| `r` | Recargar datos |
| `q` | Salir |

### Comandos

```
:add texto            nueva tarea
:log clave valor      registrar dato (ej: :log estudio 2.5)
:new proyecto nombre  crear proyecto
:sync                 importar datos de Dropbox manualmente
:q                    salir
```

## Estructura de datos (`~/main`)

```
~/main/
├── todo.md
├── rutinas.md
├── calendario.md
├── diario/YYYY/YYYY-MM-DD.md
├── projects/<nombre>/README.md
└── stats/*.csv
```

## Sincronización iPhone → PC

Los datos de salud llegan vía un Atajo de iOS que guarda un JSON en
`~/Dropbox/Apps/mi-dia/entrada/`. `dia` los importa al arrancar.

Formato del JSON:

```json
{ "fecha": "2026-12-13", "pasos": 8421, "sueno_h": 7.2 }
```

Ruta Dropbox personalizable con `$DIA_SYNC_DIR`.

## Stack

Go · [Bubble Tea](https://github.com/charmbracelet/bubbletea) · [Lip Gloss](https://github.com/charmbracelet/lipgloss)
