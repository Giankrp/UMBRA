# PROJECT — Producto UMBRA

Fuente: especificación maestra v1.0. Todo lo aquí definido es requisito de producto, no decisión de implementación.

## Propósito y alcance

Visión del producto, objetivos, alcance y no-objetivos, usuarios, definición canónica del MVP y riesgos. No define soluciones técnicas (ver [ARCHITECTURE.md](./ARCHITECTURE.md)). Es el documento canónico del criterio de MVP y de los riesgos conocidos.

## Visión

UMBRA es una aplicación web interactiva para **generar, explorar y simular entornos industriales abandonados en 3D**, basada en:

1. **Generación procedural** — instalaciones construidas a partir de una biblioteca de piezas modulares (habitaciones, pasillos, maquinaria, tuberías) mediante reglas y una semilla.
2. **Visualización 3D** — inspección del entorno en tiempo real desde el navegador.
3. **Simulación ambiental** — el lugar evoluciona por averías, fugas, agua, humedad y fallos eléctricos.

El usuario ajusta parámetros (tipo de instalación, nº de habitaciones, edad, deterioro, humedad, semilla) sin necesitar Blender: los algoritmos combinan las piezas y configuran las condiciones iniciales (contrato de configuración: [PROCEDURAL-GENERATION.md](./PROCEDURAL-GENERATION.md)).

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

- [ ] Repositorio organizado y documentado.
- [ ] Servidor HTTP funcional en Go.
- [ ] Interfaz web operativa en Nuxt.
- [ ] Three.js renderiza un entorno tridimensional.
- [ ] La escena usa modelos exportados desde Blender.
- [ ] Genera varias habitaciones conectadas.
- [ ] Semilla reproducible.
- [ ] El usuario puede regenerar el escenario.
- [ ] El mundo contiene generador, bomba y fuga.
- [ ] La bomba depende del estado eléctrico.
- [ ] El agua aumenta con fuga y bombeo insuficiente.
- [ ] Simulación por pasos temporales controlados.
- [ ] El visor refleja el estado real del backend.
- [ ] Historial de acontecimientos.
- [ ] Pruebas para las reglas principales.
- [ ] Instrucciones de instalación y ejecución.
- [ ] Demo presentable a terceros.

Ni exactitud física ni cientos de modelos para cumplirlo. Ejecución por fases: [ROADMAP.md](./ROADMAP.md).

## Riesgos y mitigaciones

| Riesgo | Mitigación |
|---|---|
| Alcance excesivo (construir un motor) | Solo instalaciones industriales; no-objetivos explícitos; lo opcional nunca retrasa el MVP ([ROADMAP.md](./ROADMAP.md)). |
| Generación válida pero repetitiva | Reglas espaciales, variedad de módulos y colocación contextual antes de añadir más piezas. |
| Assets consumen más tiempo que el software | Primitivas temporales; biblioteca modular pequeña ([3D-ASSETS.md](./3D-ASSETS.md)). |
| Simulación excesivamente compleja | Reglas simples, deterministas y observables ([SIMULATION.md](./SIMULATION.md)). |
| Lógica duplicada frontend/backend | Go como única fuente de verdad ([ADR-0001](./decisions/0001-go-authoritative-simulation.md)). |
