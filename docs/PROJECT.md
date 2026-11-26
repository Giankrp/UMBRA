# PROJECT — Producto UMBRA

Fuente: especificación maestra v1.0. Todo lo aquí definido es requisito de producto, no decisión de implementación.

## Propósito y alcance

Visión del producto, objetivos, alcance y no-objetivos, usuarios, definición canónica del MVP y riesgos. No define soluciones técnicas (ver [ARCHITECTURE.md](./ARCHITECTURE.md)). Es el documento canónico del criterio de MVP y de los riesgos conocidos.

## Visión

UMBRA es una aplicación web interactiva para **generar, explorar y simular entornos industriales abandonados en 3D**, basada en:

1. **Generación procedural** — instalaciones construidas a partir de una biblioteca de piezas modulares (habitaciones, pasillos, maquinaria, tuberías) mediante reglas y una semilla.
2. **Visualización 3D** — inspección del entorno en tiempo real desde el navegador.
3. **Simulación ambiental** — el lugar evoluciona por averías, fugas, agua, humedad y fallos eléctricos.

El contrato de generación permite ajustar tipo de instalación, nº de habitaciones, edad, deterioro, humedad y semilla sin necesitar Blender: los algoritmos combinan las piezas y configuran las condiciones iniciales (contrato: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)). La barra v0 del visor expone semilla, nº de salas, deterioro y edad; los controles de tipo, humedad e inundación inicial quedan para una fase posterior de controles de usuario y, mientras tanto, están disponibles por API.

**Diferenciador:** el mundo no es una imagen estática — tiene **estructura, estado y evolución temporal**. Ejemplo: bomba sin electricidad con fuga activa → el agua se acumula, la humedad sube, se registran acontecimientos. El escenario responde a sus propias condiciones.

## Usuarios potenciales

Desarrolladores solo de videojuegos, artistas 3D, estudiantes, pequeños estudios que necesiten prototipos de escenarios. No se asume demanda comercial hasta validarla con usuarios reales.

## Objetivos

- Aplicación web funcional: visor 3D interactivo + generación de edificios pequeños + motor de simulación propio en Go.
- Separación clara lógica/representación; API HTTP como puente; reproducibilidad por semilla; pruebas automatizadas; demo publicada.
- Aprendizaje demostrable: diseño de software; Go; contratos JSON; generación procedural; modelado modular Blender; Three.js; Nuxt/TypeScript; tests; depuración distribuida; sistemas deterministas.

## No-objetivos (versión inicial)

Motor de videojuegos completo · sustituto de Blender · simulador de fluidos exacto · renderizador tipo Unreal · editor CAD/BIM · generador universal de cualquier edificio · microservicios · multijugador · producto comercial terminado. Alcance limitado a **instalaciones industriales abandonadas**.

## MVP — definición canónica (todos los puntos requeridos)

- [x] Repositorio organizado y documentado.
- [x] Servidor HTTP funcional en Go.
- [x] Interfaz web operativa en Nuxt.
- [x] Three.js renderiza un entorno tridimensional.
- [x] La escena usa modelos exportados desde Blender.
- [x] Genera varias habitaciones conectadas.
- [x] Semilla reproducible.
- [x] El usuario puede regenerar el escenario.
- [x] El mundo contiene generador, bomba y fuga.
- [x] La bomba depende del estado eléctrico.
- [x] El agua aumenta con fuga y bombeo insuficiente.
- [x] Simulación por pasos temporales controlados.
- [x] El visor refleja el estado real del backend.
- [x] Historial de acontecimientos.
- [x] Pruebas para las reglas principales.
- [x] Instrucciones de instalación y ejecución.
- [ ] Demo presentable a terceros (vídeo local listo; falta URL pública).

**Estado 2026-11-22:** MVP funcional; la demo pública es el único punto pendiente de esta lista. La Fase 6 mantiene la optimización de assets como trabajo de pulido; las averías por desgaste ya están integradas (simulación v0.3).

Ni exactitud física ni cientos de modelos para cumplirlo. Ejecución por fases: [ROADMAP.md](./ROADMAP.md).

## Riesgos y mitigaciones

| Riesgo | Mitigación |
|---|---|
| Alcance excesivo (construir un motor) | Solo instalaciones industriales; no-objetivos explícitos; lo opcional nunca retrasa el MVP ([ROADMAP.md](./ROADMAP.md)). |
| Generación válida pero repetitiva | Reglas espaciales, variedad de módulos y colocación contextual antes de añadir más piezas. |
| Assets consumen más tiempo que el software | Primitivas temporales; biblioteca modular pequeña ([3D-ASSETS.md](./3D-ASSETS.md)). |
| Simulación excesivamente compleja | Reglas simples, deterministas y observables ([SIMULATION.md](./SIMULATION.md)). |
| Lógica duplicada frontend/backend | Go como única fuente de verdad ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)). |
