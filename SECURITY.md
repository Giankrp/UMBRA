# Política de seguridad

## Reportar una vulnerabilidad

**No abras un issue público para vulnerabilidades.** Usa la pestaña **Security → Report a vulnerability** del repositorio (GitHub Security Advisories) o contacta con los mantenedores por GitHub para acordar un canal privado.

Incluye, si puedes:

- commit o versión afectada;
- componente (`engine`, `web`, assets, dependencias);
- pasos para reproducir;
- impacto esperado;
- prueba de concepto o logs;
- cualquier mitigación que hayas probado.

## Alcance

- API HTTP del motor Go y reglas de simulación.
- Visor Nuxt/Three.js y pipeline de assets.
- Dependencias y configuración de desarrollo.

El motor escucha en `127.0.0.1` por defecto y el MVP no tiene autenticación, persistencia ni aislamiento multiusuario: **no lo expongas a Internet** sin revisar antes el modelo de amenazas. No envíes secretos, credenciales ni datos personales en un reporte.

## Versiones

El proyecto sigue la rama `main`; todavía no hay releases estables. Indica el commit exacto si es posible.

## Divulgación

Pedimos divulgación coordinada: danos un margen razonable para corregir el problema antes de publicarlo. Acreditaremos el reporte si la persona lo desea.
