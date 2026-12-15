# E2 — Requisitos y escenarios de calidad
RF-01 consultar estado sintético de trámite. RF-02 admitir postulación con documento sintético y consultar procesamiento. RF-03 reservar un cupo sin doble asignación. RF-04 conmutar trámites y salud al legado mediante configuración. RF-05 registrar evidencia de carga y fallos. Prioridad: trámites, salud y becas. Oferta, matrícula transaccional, docentes, historial y gimnasio quedan en la hoja de ruta, no implementados en la PoC.

| Escenario | Fuente, estímulo y respuesta | Umbral propuesto |
|---|---|---|
| QS01 inicio de semestre | Estudiantes consultan estado; caché reduce llamadas | p95 <800 ms, errores <1%, intentos al legado menores que baseline |
| QS02 cierre de becas | Ráfaga de postulaciones; la cola absorbe | p95 admisión <800 ms, errores <1%, aceptadas = procesadas tras drenaje; medir máximo de cola |
| QS03 degradación | Latencia 1s inyectada al legado; servicio independiente permanece sano | salud p95 <800 ms, errores <1%, menos llamadas al legado, errores de recuperación <5% en últimos 10s |
| QS04 pico de becas y citas | Contención de recursos; aislamiento y reserva única | salud p95 <800 ms, errores no controlados <1%, cero dobles reservas |

Carga inicial propuesta: 80 VU máximo, ajustable; 10s rampa inicial, 20s hasta pico, 30s sostenida, 5s descenso. Escalar a 2.000 VU solo tras comprobar capacidad del generador; no afirmar que 80 VU equivalen a 12.000 estudiantes. 409 es conflicto de cupo esperado. Los umbrales son criterios antes de medir.

Seguridad y privacidad de producción: autenticación institucional, autorización por rol y titular, TLS, auditoría, minimización, retención y borrado, control de documentos, segregación de datos sensibles. El laboratorio usa identificadores inventados, no implementa identidad real y escucha solo en loopback. No desplegar públicamente. La LOPDP, LOES y reglamento académico se revisarán antes de producción.
