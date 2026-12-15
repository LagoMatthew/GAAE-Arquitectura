# E1 — Diagnóstico del legado SIGA-IES
La Universidad Pública del Litoral es una institución ficticia de 12.000 estudiantes, 850 docentes y 300 colaboradores según el enunciado. El sistema heredado acopla módulos académicos, datos históricos y procesos complementarios en hojas de cálculo. Durante picos se reportan demoras, reglas difíciles de modificar, duplicación y baja trazabilidad. Reemplazar todo a la vez arriesga la continuidad académica y reglas no documentadas.

| Capacidad | Datos e integración | Riesgo y prioridad |
|---|---|---|
| Estado de trámites | ID, estado, identidad | Lectura; primera oleada |
| Citas médicas | Cupo, estudiante, bienestar | Escritura y concurrencia; segunda oleada |
| Becas | Postulación, documentos, seguimiento | Datos socioeconómicos sensibles; tercera oleada |
| Oferta y matrícula | Oferta, cupos, registros | Escritura crítica; oleadas futuras |
| Docentes e historial | Horarios, notas, actas, certificados | Consistencia, auditoría; futuro |
| Moodle e identidad | Cuentas, SSO, integraciones | Contratos externos |
| Gimnasio | Reservas de bienestar | Diseño futuro |
| Biblioteca, facturación, firma y títulos | Integraciones posteriores | Fuera del intervalo |

No disponemos del código ni de mediciones de una institución real: el mock supone 12 llamadas simultáneas y 150 ms de servicio. Estos parámetros son control experimental, no diagnóstico medido. Inventariar esquemas, contratos, dependencias y registros con responsables antes de cualquier migración real.
