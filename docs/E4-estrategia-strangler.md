# E4 — Estrategia de migración incremental
1. Inventariar contratos y congelar baseline; fachada inicialmente delega trámites y citas con ROUTE_STATUS=legacy y ROUTE_HEALTH=legacy.
2. Migrar consulta de trámites (solo lectura): ACL convierte contrato legado, Redis acelera lecturas.
3. Migrar citas: toggle new y unicidad PostgreSQL. Tabla compartida solo para coexistencia experimental; producción exige propietario único, réplica/CDC, conciliación y transición de escrituras sin dual write.
4. Introducir becas asíncronas y seguimiento. El mock no implementa becas antiguas; no se afirma rollback de ese dominio.
5. Migrar historia clínica y datos socioeconómicos con controles reforzados; después oferta, matrícula, docentes e historial. Gimnasio e integraciones se priorizan en futuras oleadas.

Rollback local: cambiar ROUTE_STATUS o ROUTE_HEALTH a legacy y ejecutar docker compose up -d --force-recreate fachada. La tabla común conserva reservas; si se separan bases, detener escrituras y reconciliar primero. La reversión de becas exige drenaje y conciliación, no está implementada. Retirar legado solo tras paridad contractual, pruebas repetidas, auditoría, conciliación, aprobación institucional y restauración probada. Canary porcentual es opcional y no se implementa.
