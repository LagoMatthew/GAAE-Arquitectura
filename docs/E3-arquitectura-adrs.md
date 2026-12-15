# E3 — Arquitectura objetivo y registros de decisiones
![Diagrama aportado por el equipo](arquitectura_siga.png)

La fachada HTTP Go selecciona destinos por capacidad. SIGA+N tiene contextos de trámites, becas y salud, con separación lógica y un despliegue común de laboratorio; no se afirma que sean microservicios independientes. ACL transforma situacion del legado en status. Redis guarda datos de lectura con TTL; PostgreSQL garantiza unicidad de cita y postulación; RabbitMQ desacopla admisión y procesamiento. Prometheus y Grafana observan; Toxiproxy altera solo la conexión al legado. Ver arquitectura.mmd para el flujo implementado.

## ADR-001: Incorporar caché de lectura Redis
Estado: propuesta. Fecha: 2026-12-15. Autoría: equipo; Brittany responsable de exposición.
Contexto: QS01, lecturas repetidas y capacidad limitada del mock.
Decisión: Redis con TTL de 30s; no se cachean escrituras ni datos sensibles. Alternativas: sin caché (simple pero más llamadas), réplica de lectura (acopla al esquema), caché en proceso (no compartida).
Hipótesis: menor p95 e intentos al legado; comparar E5-cache baseline/pattern, tres repeticiones, p95 <800 ms y error <1%. Evidencia: pendiente de ejecución.
Consecuencias: posible obsolescencia temporal, componente adicional; en producción invalidación y claves por titular. Revisar si hits bajos o no reduce tráfico. Relación: fachada, complementa ADR-003.

## ADR-002: Amortiguar postulaciones con RabbitMQ
Estado: propuesta. Fecha: 2026-12-15. Jorge responsable de exposición.
Contexto: QS02, ráfagas de documentos y procesamiento limitado.
Decisión: cola durable, mensajes persistentes, publisher confirms, ocho consumidores, ACK tras INSERT, idempotencia por ID. 202 significa admisión, no aprobación. Alternativas: REST síncrono (bloquea durante trabajo), cola en memoria (pierde persistencia).
Hipótesis: p95 admisión <800 ms, errores <1% y aceptadas = procesadas tras drenaje; medir cola, tiempo y pérdida. E5-queue, 3×2. Evidencia: pendiente.
Consecuencias: consistencia eventual, operación, reentrega y retraso. Faltan reconexión automática, DLQ, límite de reintentos y estado pendiente durable de negocio. Revisar si hay pérdidas o drenaje inaceptable. Relación: ADR-004 se prueba por separado.

## ADR-003: Proteger llamadas al legado con circuit breaker y retry
Estado: propuesta. Fecha: 2026-12-15. Matthew responsable de exposición.
Contexto: QS03, dependencia lenta. Decisión: timeout 450ms; dos intentos GET como máximo con pausa 50ms; abrir después de tres fallos completos, esperar 5s y permitir una sonda.
Alternativas: timeout sin breaker (baseline), reintento ilimitado (agrava saturación). Hipótesis: reducir llamadas durante falla sin degradar salud y recuperar al retirar toxic. E5-breaker, 3×2; salud p95 <800 ms, error <1%, recuperación <5%. Evidencia: pendiente.
Consecuencias: 503 explícitos cuando no se puede consultar, recuperación no instantánea; pausa fija del único retry, no backoff exponencial ni jitter. Revisar si no reduce llamadas o no recupera. Relación: ADR-001 complementario, se desactiva en ensayo aislado.

## ADR-004: Aislar becas y salud mediante bulkhead
Estado: propuesta. Fecha: 2026-12-15. Neil responsable de exposición.
Contexto: QS04, competencia por capacidad.
Decisión: pool compartido de ocho plazas en baseline; variante divide en dos pools de ocho, con rechazo 503 tras 150ms. Alternativas: pool único (contención), despliegue y DB separados (mejor aislamiento, mayor costo). La variante reserva capacidad adicional: documentar ese confusor y no atribuir toda mejora exclusivamente al aislamiento.
Hipótesis: salud p95 <800 ms, error <1%, cero doble reserva. E5-bulkhead, 3×2; evidencia pendiente.
Consecuencias: capacidad ociosa y DB compartida; evaluar comparación adicional con presupuesto total igual antes de producción. Revisar si el beneficio es insuficiente. Relación: ADR-002 separado.

No aprobar ADR hasta registrar resultados reales y consecuencias. Los ejemplos del instructivo no son mediciones de este equipo.
