# 082 — README y guía de usuario en inglés

**Fecha:** 2026-11-29
**Rama:** docs/docs-en → develop
**Fase del roadmap:** 7 (mejoras sobre la fase cerrada)

## 1. Solicitud

El autor pidió pasar la documentación del proyecto a inglés, empezando por
los dos archivos principales: el README y la guía de usuario. El resto de los
`.md` queda para después.

## 2. Motivación

| Problema | Daño real |
|---|---|
| El repositorio es público y su portada (README) y la guía estaban solo en español | Quien no lee español no entiende qué hace draco ni cómo instalarlo |
| En el roadmap seguía abierto «solo español o español e inglés» | Sin decidirlo, cada actividad podía escribir la guía en un idioma distinto |

## 3. Diseño técnico

Decisiones del autor, elegidas entre opciones:

- **Solo inglés**, sin una copia en español (`README.es.md`). La guía se
  actualiza en el mismo commit que cada cambio visible; con dos versiones,
  una de las dos quedaría atrasada.
- **`docs/guia-usuario.md` pasa a `docs/user-guide.md`** (con `git mv`, para
  conservar la historia). Se actualizan las referencias que la nombran:
  `CLAUDE.md`, `check.sh` y la skill `cerrar-actividad` (el aviso de «guía sin
  actualizar» sigue funcionando con el nombre nuevo) y el roadmap.
- **La interfaz sigue en español**, así que la guía cita menús, pantallas y
  mensajes tal como salen, con la traducción la primera vez:
  **Configuración** (Settings), «A considerar» (things to consider). Quien lee
  la guía reconoce lo que ve en pantalla. Traducir las citas habría dejado la
  guía describiendo una interfaz que no existe.

Otras decisiones:

- Los títulos de la guía van en inglés, con el nombre de la pantalla al lado
  (`### History (Historial)`), y una tabla al comienzo del modo visual traduce
  los nombres del menú. Los enlaces internos (`#history-historial`,
  `#coming-from-gtt`) se ajustaron a los títulos nuevos.
- Las claves de la config, los comandos, los flags y las directivas de
  plantilla (`draco:tabla anchos=`, `draco:recuadro`, el tema
  `alto-contraste`, `qa_report.lider_tecnico`) no cambian: son valores que
  draco lee. La guía explica en una línea qué significan.
- Los datos de ejemplo del YAML se tradujeron (perfiles `team` y `local`,
  estados `Approved` y `Done`, checklist), porque son datos del usuario y
  no textos de draco. Se mantiene `Revisión de Tarea`, que es la convención
  por defecto de draco, con una nota.
- Las citas de la interfaz se compararon con el código (`grep` en `cmd/` e
  `internal/`): todas existen. Algunas salen en mayúsculas en pantalla
  (`RECIENTES`, `LO QUE SIGUE`), como ya las citaba la guía en español.
- El resto de `docs/` (roadmap, arquitectura, bitácora, seguridad) sigue en
  español; el README lo dice al enlazarlos. `CLAUDE.md` («Idioma») y el
  roadmap (decisiones) registran la regla. Lo que queda pendiente es el
  idioma de la interfaz.

## 4. Archivos

- `README.md` — en inglés; aviso de que la interfaz y los docs internos están en español.
- `docs/guia-usuario.md` → `docs/user-guide.md` — en inglés, con las citas de la interfaz en español y traducidas.
- `CLAUDE.md` — ruta nueva de la guía; regla de idioma de la documentación pública.
- `.claude/skills/cerrar-actividad/SKILL.md`, `check.sh` — ruta nueva de la guía.
- `docs/release.md` — la sección del README se llama «Installation».
- `docs/roadmap.md` — la decisión (tabla de decisiones), la pendiente pasa a ser solo la interfaz, ruta de la guía; `qa-listas` pasa a 083.
- `docs/bitacora/fase-7/082-docs-en.md`, índice.

## 5. Cómo verificar

```bash
grep -rn "guia-usuario" --exclude-dir=.git --exclude-dir=bitacora .   # corrido: sin resultados
make check                                                           # corrido: 0 advertencias
```

Revisar en GitHub, una vez subida la rama, que el README y la guía se ven
bien y que los enlaces del índice de la guía llevan a su sección.

## 6. Pendientes

- Los demás `.md` (roadmap, arquitectura, seguridad, `release.md`, bitácora)
  siguen en español; el autor decide si se traducen y en qué orden.
- El idioma de la interfaz (roadmap, «Decisiones pendientes»).
- Las entradas de bitácora anteriores nombran `docs/guia-usuario.md`; no se
  reescriben (regla de la bitácora).
