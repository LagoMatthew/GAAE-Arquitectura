# GAAE Arquitectura — SIGA+N

Prueba de concepto académica de migración Strangler Fig. **Solo localhost y datos sintéticos.** Go, Docker Compose, PostgreSQL, Redis, RabbitMQ, Toxiproxy, k6, Prometheus, Grafana.

![Arquitectura original del equipo](docs/arquitectura_siga.png)

## 1. Instalar
Docker Desktop con Compose, Git, VS Code, k6 y Python 3. En Windows se recomienda WSL con integración Docker y k6/Python instalados en WSL. No se necesita instalar Go para compilar contenedores.

## 2. Arrancar
```bash
git clone https://github.com/LagoMatthew/GAAE-Arquitectura.git
cd GAAE-Arquitectura
docker compose up -d --build
docker compose ps
bash scripts/smoke.sh
```
Esperar a que /ready responda 200 antes de smoke. Si falla: docker compose logs nuevo legado fachada proxy-init.
- http://localhost:8080 fachada y demo.
- http://localhost:15672 RabbitMQ (lab/labpass).
- http://localhost:3000 Grafana (lab/labpass), dashboard SIGA+N.
- http://localhost:9090 Prometheus.

## 3. Probar cutover / rollback
```bash
ROUTE_STATUS=legacy ROUTE_HEALTH=legacy docker compose up -d --force-recreate fachada
curl 'http://localhost:8080/api/tramites?id=E1'
ROUTE_STATUS=new ROUTE_HEALTH=new docker compose up -d --force-recreate fachada
curl 'http://localhost:8080/api/tramites?id=E1'
```
## 4. Pruebas de carga
Detener la demo antes de las pruebas (mismos puertos). Ejecutar desde la raíz:
```bash
docker compose down
CONFIRM_LAB_RESET=yes VUS=20 REPS=1 bash scripts/run-experiments.sh cache
CONFIRM_LAB_RESET=yes VUS=80 REPS=3 bash scripts/run-experiments.sh all
```
La primera ejecución es piloto, no formal. La segunda crea 24 pruebas con cuatro patrones, línea base/variante, tres repeticiones. Usar la misma carga por comparación; si se cambia VU, repetir ambas variantes. El script elimina los volúmenes **solo** del proyecto siga-experiment entre ensayos. Resultados locales en results/ (JSON, HTML, logs, series CSV, registro.csv, medianas.csv). No subir datos personales. Abrir HTML con el navegador. Un código k6 no cero puede señalar incumplimiento del umbral; revisar log.
Para ejecutar un patrón individual: all → cache, queue, breaker o bulkhead.
## 5. Documentación
docs/E1 a E6 contienen diagnóstico, requisitos, arquitectura, cuatro ADR propuestos, transición, plan, registro vacío y defensa. Completar evidencia experimental antes de la entrega. El alcance de la PoC es trámites, citas, becas; no es una plataforma académica productiva. Ver limitaciones en ADR.
## 6. Herramientas
RabbitMQ desacopla procesamiento; k6 genera sobrecarga; Redis acelera lectura; Toxiproxy inyecta fallos; PostgreSQL protege unicidad; Prometheus recopila métricas; Grafana las visualiza. Referencias oficiales: https://martinfowler.com/bliki/StranglerFigApplication.html ; https://grafana.com/docs/k6/ ; https://www.rabbitmq.com/docs/confirms ; https://github.com/Shopify/toxiproxy ; https://learn.microsoft.com/azure/architecture/patterns/
