# E5 — Diseño experimental
4 patrones × 2 variantes × 3 repeticiones = 24 ejecuciones formales. Baseline: CACHE=QUEUE=BREAKER=BULKHEAD=0. Activar solo el patrón correspondiente, mantener VU, perfil, hardware, documento sintético y código iguales. El script reinicia únicamente los volúmenes del proyecto de experimentación. Registrar CPU/RAM, versión de k6, Docker y commit, y evitar tráfico ajeno.

| Ensayo | Script | Variable | Evidencia |
|---|---|---|---|
| cache | qs01-tramites.js | Redis | p95, tasa de error, hits/(hits+misses), intentos |
| queue | qs02-becas.js | RabbitMQ | admisión p95, aceptadas/procesadas, máximo cola, tiempo de drenaje |
| breaker | qs03-degradacion.js | breaker+retry | salud, errores de estado, intentos, cortocircuitos, recuperación |
| bulkhead | qs04-citas-picos.js | pools | p95 y errores salud, conflictos esperados, reservas |

El toxic agrega 1s de latencia entre t≈15 y 40s; guardar timestamps del fallo. La serie cada 2s permite comparar llamadas antes/durante/después y tamaño de cola. El máximo muestreado puede subestimar el máximo real. Diferenciar duración total de drenaje exacta; calcular drenaje desde final de carga hasta primera muestra de cola vacía y reconciliación. Verificar 1 éxito y 11 conflictos concurrentes con smoke.sh. k6 distingue 409 de 5xx en salud. Registrar mediana y rango por variante, no promediar percentiles como si fueran muestras crudas.

No presentar p95 de errores rápidos como disponibilidad. Si un umbral no se cumple, declarar hipótesis no confirmada o inconclusa. La variante bulkhead aumenta capacidad total; ejecutar ensayo complementario de capacidad igual si se quiere aislar causalidad. Sin ejecución no existe resultado formal.
