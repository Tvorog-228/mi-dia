# mi-dia: diseño (paso 1)

App de terminal minimalista para Omarchy que organiza el día a día.
Principio: **todo son archivos de texto plano** en una carpeta (`~/main`).
La app solo es una forma cómoda de verlos y editarlos con atajos tipo vim.
Si un día la app no existe, los datos siguen siendo legibles con nvim.

## 1. Tecnología

- **Go + Bubble Tea + Lip Gloss** (interfaz de terminal), un solo binario `dia`.
- Colores ANSI del terminal, así la app sigue automáticamente el tema de Omarchy.
- Las notas y proyectos se abren en `$EDITOR` (nvim).
- Gráficas de estadísticas en texto (barras/sparklines) dentro de la terminal.
- Alternativa si se prefiere: Rust + Ratatui (mismo diseño).

## 2. Estructura de datos (`~/main`)

```
~/main/
├── todo.md               # tareas sueltas
├── rutinas.md            # tareas repetitivas
├── calendario.md         # eventos con fecha y hora
├── diario/
│   └── 2026/2026-12-13.md   # nota del día (se crea sola)
├── projects/
│   └── proyecto1/
│       ├── README.md     # descripción, estado, próximos pasos
│       └── docs/         # documentos relacionados (md, pdf, imágenes…)
├── stats/
│   ├── salud.csv         # del reloj vía iPhone (pasos, sueño…)
│   ├── manual.csv        # lo que apuntas a mano (estudio, deporte…)
│   └── pantalla.csv      # tiempo de móvil por app
└── sync/
    └── entrada/          # aquí llegan los archivos del iPhone
```

### Formatos

`todo.md` (markdown estándar, con fecha y proyecto opcionales):
```
- [ ] Llamar al banco @2026-12-15
- [ ] Escribir capítulo 2 #tfg
- [x] Comprar café
```

`rutinas.md` (una rutina por línea, con su frecuencia):
```
- Leer 30 min | diario
- Gimnasio | lun mie vie
- Revisar finanzas | dia 1
```

`calendario.md`:
```
2026-12-15 10:00 Dentista
2026-12-20       Cumpleaños de Ana
```

`diario/AAAA/AAAA-MM-DD.md`: al abrir la app cada día se genera con las
rutinas que tocan hoy, las tareas con fecha de hoy y los eventos del día.
Al final tiene una sección libre de notas.

`stats/*.csv` (una fila por dato, fácil de leer y de graficar):
```
fecha,clave,valor
2026-12-13,pasos,8421
2026-12-13,sueno_h,7.2
2026-12-13,estudio_h,2.5
2026-12-13,youtube_min,45
```

## 3. Vistas

| Tecla | Vista | Qué muestra |
|---|---|---|
| `1` / `h` | Hoy | rutinas de hoy, tareas de hoy, eventos, resumen de stats |
| `2` / `t` | Tareas | todo.md completo, filtrable por proyecto |
| `3` / `p` | Proyectos | árbol de `projects/`, vista previa del README |
| `4` / `c` | Calendario | mes actual, eventos del día seleccionado |
| `5` / `s` | Estadísticas | gráficas de 7 y 30 días por métrica |

## 4. Atajos (tipo vim)

- `j`/`k` mover, `g`/`G` inicio/fin, `/` buscar
- `x` o `espacio` marcar tarea hecha
- `a` añadir, `dd` borrar, `e` abrir en nvim
- `:` línea de comandos, por ejemplo:
  - `:log estudio 2.5` → apunta 2.5 h de estudio hoy
  - `:log deporte 1`
  - `:new proyecto nombre` → crea `projects/nombre/README.md`
- `q` salir

## 5. Sincronización con el iPhone (pasos 3 y 4, resumen)

- Reloj Xiaomi → app Mi Fitness/Zepp Life → **Salud de Apple**.
- Un **Atajo de iOS** automático cada noche lee pasos y sueño de Salud y
  envía un JSON al PC. Dos opciones, a decidir en el paso 3:
  - `dia serve` (pequeño servidor en el PC) + Tailscale, el Atajo hace un POST.
  - Syncthing (PC) + app de sincronización en iOS, el Atajo guarda el archivo en `sync/entrada/`.
- `dia` importa lo que hay en `sync/entrada/` y lo pasa a `stats/salud.csv`.
- Tiempo de pantalla: Apple no permite exportarlo automáticamente.
  Opciones: automatizaciones de Atajos al abrir/cerrar cada app, o `:log youtube 45` a mano.

## 6. Versión básica (paso 2)

Incluye: vistas Hoy, Tareas, Proyectos y Calendario, rutinas diarias,
y `:log` manual con una vista de estadísticas sencilla.
Queda fuera: la sincronización con el iPhone (pasos 3 y 4).

## Preguntas abiertas

1. ¿Go o Rust?
2. ¿Carpeta de datos `~/main` o prefieres otra?
3. ¿Nombre `dia` para el comando?
