# Changelog

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y
versionado según [Semantic Versioning](https://semver.org/lang/es/).

Este archivo empieza aquí: los cambios anteriores a la primera entrada están en
el historial de Git. El único tag previo es `v0.1.0-bot`, del bot de WhatsApp
multi-tenant, y no se ha documentado en retrospectiva para no inventar el alcance
que tuvo.

## [Unreleased]

## [0.2.0] - 2026-09-03

### Added

- El cliente puede reservar diciendo el servicio, el día y la hora en un mismo
  mensaje —"quiero corte moderno el viernes a las 10:15"— y el bot solo pregunta
  por lo que falte. Responder de una en una sigue funcionando igual.
- Un mensaje que aporta datos pero deja algo sin resolver ya no se pierde: si el
  día pedido está cerrado, al decir otro día la reserva se completa sin volver a
  preguntar por el servicio ni por la hora.
- El primer mensaje de la conversación también se aprovecha, en vez de empezar
  siempre por la lista de servicios.

### Changed

- "quiero corte moderno mañana" abre la reserva en lugar de responder con el
  horario del negocio. Preguntar por el horario o por el precio sigue
  respondiendo eso, aunque el mensaje nombre un servicio y un día.
- Cada dato se valida contra lo real —el catálogo del negocio, los días que
  abre y los huecos libres—: un día cerrado o una hora que no existe no rellenan
  nada y se vuelven a preguntar.

### Fixed

- "el viernes 4 a las 10" ya no confunde el número del día con la hora. Un
  número solo se lee como hora si va pegado a su marca ("a las 10", "10 am").
- Si alguien toma el horario mientras el cliente confirma, la hora elegida se
  suelta y se ofrecen las que siguen libres, en vez de arrastrar la anterior.

### Removed

- Los resultados del benchmark de Ollama salen del repositorio: eran la medición
  de una sesión y se regeneran ejecutando la prueba otra vez.
