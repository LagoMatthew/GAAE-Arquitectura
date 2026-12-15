# E6 — Informe integral y defensa de 10 minutos
El informe integra E1–E5, diagrama, capturas de ejecución y ADR actualizados. La evidencia está pendiente; no afirmar aceptación de hipótesis antes de medir.

**Brittany (0:00–2:30).** Explicar el diagnóstico, por qué reemplazo gradual y no big bang, fachada y ACL. Mostrar trámite legacy/new y caché. Redis permite compartir lecturas; una réplica de DB acoplaría el esquema. Mostrar intentos, p95 y errores comparados.

**Jorge (2:30–5:00).** Explicar RabbitMQ, productor, cola y consumidores. El HTTP 202 significa recepción confirmada; ACK después de escribir e ID único protegen contra duplicados. Una llamada síncrona espera todo el procesamiento; una cola en memoria no sobrevive al reinicio. Mostrar cola, admisión, drenaje y reconciliación.

**Matthew (5:00–7:30).** Demostrar Toxiproxy, timeout 450ms, un retry con 50ms de pausa, apertura tras tres fallos y sonda a los 5s. Explicar por qué no retry infinito: multiplica llamadas. Mostrar serie antes/durante/después y salud. Reconocer 503 y que el circuito no arregla la dependencia.

**Neil (7:30–10:00).** Explicar bulkhead, PostgreSQL y unicidad del cupo. Mostrar 409 esperado frente a 5xx, métrica p95 salud, Grafana y cierre de ADR. Aclarar que los pools no aíslan totalmente la DB y la variante reserva más capacidad.

Preguntas comunes: ¿por qué k6? tráfico reproducible y métricas; ¿por qué Grafana? visualización de series; ¿por qué Docker? entorno repetible; ¿por qué no Kubernetes? operación innecesaria para PoC; ¿por qué no usar datos reales? privacidad y reproducibilidad; ¿qué sucede si falla una hipótesis? se descarta o revisa el ADR.
