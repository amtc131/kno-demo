# Benchmark de modelos locales Ollama para el clasificador de intents de KNO

Fecha de ejecucion: 2026-09-03  
Ollama: `0.33.2` · endpoint `POST /api/generate` · `stream=false` · structured output con JSON Schema  
Parametros identicos para los 3 modelos: `temperature=0`, `seed=42`, `num_predict=256`, timeout 60 s. `think=false` solo en `qwen3:4b`.  
Ejecucion estrictamente secuencial (sin concurrencia). 1 llamada de calentamiento por modelo, descartada.  
Corpus de **40 mensajes** x **3 repeticiones** x **3 modelos** = **360 llamadas**.

## Resultados

| Model       | Accuracy         | Schema valid | Consistency    | p50     | p95     | Avg     | tok/s | Score |
| ----------- | ---------------- | ------------ | -------------- | ------- | ------- | ------- | ----- | ----- |
| qwen2.5:3b  | 90.0% (108/120)  | 100.0%       | 100.0% (40/40) | 1781 ms | 2116 ms | 1826 ms | 16.7  | 95.0  |
| llama3.2:3b | 87.5% (105/120)  | 100.0%       | 100.0% (40/40) | 2234 ms | 2573 ms | 2273 ms | 16.0  | 90.7  |
| qwen3:4b    | 100.0% (120/120) | 100.0%       | 100.0% (40/40) | 2972 ms | 3324 ms | 2992 ms | 12.8  | 94.0  |

Score = 50% accuracy + 20% fiabilidad JSON/schema + 15% consistencia + 15% latencia (normalizada contra el p50 mas bajo).

### Ranking

1. **qwen2.5:3b** — score 95.0
2. **qwen3:4b** — score 94.0
3. **llama3.2:3b** — score 90.7

## Notas de metodologia (importantes para leer los numeros)

- **Structured output soportado por los 3 modelos.** Se envio el JSON Schema completo en
  `format` (enum cerrado de 8 intents, `service_hint`/`day_hint` como `string|null`,
  `confidence` numerico 0-1, `additionalProperties: false`). Las 360 respuestas fueron JSON
  valido y cumplieron el schema validado de forma independiente en el cliente. Cero campos
  extra, cero intents inventados, cero texto fuera del JSON, cero respuestas vacias, cero
  timeouts. **Ningun modelo tuvo que ser marcado como "no soporta schema".**
- **La consistencia no discrimina en este benchmark.** Con `temperature=0` y `seed=42` la
  generacion es determinista: los 3 modelos dieron 100% de consistencia (40/40 mensajes con
  intent identico en las 3 corridas) y 0 mensajes con intents distintos entre ejecuciones.
  El corolario util es el contrario: **cada fallo se repitio 3/3**, o sea son sesgos
  sistematicos del modelo, no ruido de muestreo.
- **La inferencia corre 100% en CPU** (`/api/ps` reporta `size_vram: 0`). A ~13-17 tok/s, la
  latencia esta dominada por `eval_duration` (generar los ~28-35 tokens del JSON), no por el
  prompt (~350 tokens, 136-235 ms). Con GPU estas cifras bajarian varias veces y la
  comparativa contra Gemini cambia por completo.
- El `load_duration` fue ~3-4 ms en todas las llamadas medidas: el calentamiento previo hizo
  su trabajo y ningun modelo pago carga de pesos dentro de las estadisticas.

## Sensibilidad del score

El score ponderado usa latencia relativa (`p50_mejor / p50_modelo`), que castiga mucho al
mas lento. Con esa formula `qwen2.5:3b` (95.0) queda 1.0 punto por encima de `qwen3:4b`
(94.0) **pese a 10 puntos menos de accuracy**: la diferencia sale entera del termino de
latencia, no de la calidad.

Si en vez de latencia relativa se usa un presupuesto de aceptabilidad (para WhatsApp,
cualquier respuesta por debajo de ~3 s es igual de utilizable, y los tres cumplen):

| Modelo | Score latencia relativa | Score con presupuesto de 3 s |
| --- | --- | --- |
| qwen3:4b | 94.0 | **100.0** |
| qwen2.5:3b | 95.0 | 95.0 |
| llama3.2:3b | 90.7 | 93.8 |

El empate qwen2.5/qwen3 es un artefacto de como se normaliza la latencia. La instruccion
explicita del encargo —*"no declares ganador unicamente porque sea el mas rapido; un modelo
ligeramente mas lento puede ganar si es claramente mas preciso y consistente"*— desempata a
favor de qwen3:4b, que es **perfecto en accuracy** contra un rival que falla de forma
sistematica y reproducible en 4 mensajes de cada 40.

## Veredicto

**GANADOR: `qwen3:4b`** — 120/120 aciertos (100%), incluidos los 60 del corpus base y los 45
de casos coloquiales, con errores ortograficos y de saludo+intencion. 100% JSON y schema
validos. p50 2972 ms, p95 3324 ms. Su unica desventaja es ser ~1.2 s mas lento que
qwen2.5:3b.

**SEGUNDO: `qwen2.5:3b`** — 108/120 (90%), el mas rapido con diferencia (p50 1781 ms) y
perfecto en formato. Falla sistematicamente en 4 mensajes: confunde `unknown` con `greeting`
("oye una pregunta") y con `services` ("necesito ayuda"), y lee "cuanto por barba?" como
`services` en vez de `price` — un fallo caro, porque manda al cliente al catalogo cuando
preguntaba el precio.

**TERCERO: `llama3.2:3b`** — 105/120 (87.5%) y ademas el peor equilibrio: es mas lento que
qwen2.5:3b (p50 2234 ms) *y* menos preciso. Sus fallos son los mas graves de los tres:
"cuanto sale barba y corte" -> `services` (caso base 8, pregunta de precio explicita) y
"buenos dias, donde los encuentro" -> `greeting`, que es exactamente la regla de
saludo+intencion que el prompt pide respetar y que qwen2.5 si cumple.

## Respuestas a las preguntas planteadas

**1. Cual usaria para KNO en produccion local?**
`qwen3:4b`. En el rol que define el CLAUDE.md del proyecto —la IA solo entra cuando el
matcher deterministico no entiende— el volumen de llamadas al modelo es bajo por diseno, asi
que 3 s de p50 se pagan pocas veces, mientras que un intent equivocado se paga en cada
conversacion afectada. Sumado a que `AI_TIMEOUT` esta en 5 s, un p95 de 3324 ms cabe en el
presupuesto actual, aunque con poco margen: en CPU un pico deja poco espacio para el
reintento de 429/503 que ya contempla el codigo.

**2. Cual tiene mejor relacion calidad/latencia?**
`qwen2.5:3b`. Es 40% mas rapido que qwen3:4b y solo cede 10 puntos de accuracy, y sus fallos
estan concentrados en la frontera `unknown`/`greeting`, que en KNO es la menos danina: si el
modelo devuelve `greeting` donde tocaba `unknown`, el cliente recibe un saludo en vez de un
"no te entendi", lo cual es aceptable. El fallo que si duele es "cuanto por barba?" ->
`services`. `llama3.2:3b` no compite en ninguna de las dos dimensiones.

**3. Alguno deberia descartarse?**
Si: `llama3.2:3b`. Esta dominado en las dos dimensiones que importan — mas lento que
qwen2.5:3b y menos preciso que ambos — y falla un caso base de precio explicito y la regla de
saludo+intencion. No hay escenario en el que sea la eleccion correcta de estos tres.

**4. La diferencia entre #1 y #2 es suficientemente grande para importar?**
Si, y es mayor de lo que sugiere el 1.0 punto de score. No son 12 fallos aleatorios: son 4
mensajes que qwen2.5:3b falla **siempre**, de forma reproducible. Uno de ellos ("cuanto por
barba?") es una pregunta de precio de las mas frecuentes en una barberia por WhatsApp, y
mandarla a `services` es un error visible para el cliente. Dicho esto, la diferencia es de
grado, no de categoria: qwen2.5:3b es desplegable si la latencia es el limite duro, sobre
todo porque sus fallos son deterministicos y por tanto **parcheables en el matcher
deterministico** de `whatsapp/reply.go` sin tocar el modelo. Esa es probablemente la
combinacion mas barata: qwen2.5:3b + reglas para "cuanto por X".

**5. Tiene sentido seguir con Gemini Flash-Lite en produccion?**
Si, tal como esta hoy la maquina. Los numeros lo dicen sin ambiguedad: el mejor modelo local
tarda **~3 s** contra los ~0.7-1.0 s de Gemini, es decir 3-4x mas lento en el peor momento de
una conversacion de WhatsApp. Pero el matiz importa: esos 3 s son con inferencia **100% en
CPU** (`size_vram: 0`, ~13 tok/s). Con GPU, qwen3:4b entraria plausiblemente en el rango de
Gemini, y ahi la balanza cambia — cero coste por llamada, cero dependencia de red, cero fuga
de mensajes de clientes a un tercero, y el prompt de KNO ya esta disenado para no mandar
catalogo ni precios al modelo.

Recomendacion concreta: **mantener Gemini como proveedor por defecto en produccion** y tratar
`qwen3:4b` como el proveedor local detras de la misma costura `ai.Provider` — util ya mismo
para desarrollo sin API key, para el fallback si Gemini no responde, y como opcion de
despliegue on-premise en cuanto haya GPU. La arquitectura actual (la IA interpreta y nunca
responde, salida validada contra un enum cerrado) ya hace que cambiar de proveedor sea una
decision de configuracion y no de codigo, y este benchmark confirma que los tres modelos
respetan el contrato JSON, que era el riesgo real de irse a local.

### Advertencias sobre el alcance de estos datos

- 40 mensajes x 3 corridas es suficiente para separar 100% de 87.5%, pero no para afinar
  diferencias de 1-2 puntos. Un corpus de mensajes reales de WhatsApp daria conclusiones mas
  firmes.
- Con `temperature=0` y `seed=42` fijos no se midio la varianza del muestreo: en produccion,
  si se sube la temperatura o no se fija seed, la consistencia del 100% no se sostiene.
- Todas las latencias son de esta maquina, en CPU, sin carga concurrente. No extrapolan a
  otro hardware ni a varias conversaciones simultaneas.

## Detalle por modelo

### qwen2.5:3b

| Metrica | Valor |
| --- | --- |
| Intent accuracy (global) | 90.0% (108/120) |
| Accuracy corpus base 1-20 | 90.0% (54/60) |
| Accuracy excluyendo casos marcados ambiguos | 91.4% (96/105) |
| JSON validity rate | 100.0% |
| Schema validity rate | 100.0% |
| Consistencia (mismo intent en las 3 corridas) | 100.0% (40/40) |
| Mensajes con intents distintos entre corridas | 0 |
| p50 / p95 latencia | 1781 ms / 2116 ms |
| Media / min / max latencia | 1826 / 1586 / 2349 ms |
| Tokens/seg (media de eval) | 16.7 |
| Errores / timeouts | 0 |
| Problemas de schema | ninguno |

**Fallos (agregados sobre las 3 corridas)**:

| # | Mensaje | Esperado | Devuelto (veces) |
| --- | --- | --- | --- |
| 19 | oye una pregunta | unknown | greeting x3 |
| 20 | necesito ayuda | unknown | services x3 |
| 24 | cuánto por barba? | price | services x3 |
| 30 * | q onda, tienen lugar hoy? | booking | open_now x3 |

`*` = caso que el benchmark marco como ambiguo (solo entre los casos anadidos; los 20 base no se tocaron).

### llama3.2:3b

| Metrica | Valor |
| --- | --- |
| Intent accuracy (global) | 87.5% (105/120) |
| Accuracy corpus base 1-20 | 90.0% (54/60) |
| Accuracy excluyendo casos marcados ambiguos | 91.4% (96/105) |
| JSON validity rate | 100.0% |
| Schema validity rate | 100.0% |
| Consistencia (mismo intent en las 3 corridas) | 100.0% (40/40) |
| Mensajes con intents distintos entre corridas | 0 |
| p50 / p95 latencia | 2234 ms / 2573 ms |
| Media / min / max latencia | 2273 / 2052 / 2910 ms |
| Tokens/seg (media de eval) | 16.0 |
| Errores / timeouts | 0 |
| Problemas de schema | ninguno |

**Fallos (agregados sobre las 3 corridas)**:

| # | Mensaje | Esperado | Devuelto (veces) |
| --- | --- | --- | --- |
| 8 | cuánto sale barba y corte | price | services x3 |
| 19 | oye una pregunta | unknown | greeting x3 |
| 33 * | me urge un corte hoy mismo | booking | services x3 |
| 35 * | sale y vale | unknown | greeting x3 |
| 40 | buenos dias, dónde los encuentro | location | greeting x3 |

`*` = caso que el benchmark marco como ambiguo (solo entre los casos anadidos; los 20 base no se tocaron).

### qwen3:4b

| Metrica | Valor |
| --- | --- |
| Intent accuracy (global) | 100.0% (120/120) |
| Accuracy corpus base 1-20 | 100.0% (60/60) |
| Accuracy excluyendo casos marcados ambiguos | 100.0% (105/105) |
| JSON validity rate | 100.0% |
| Schema validity rate | 100.0% |
| Consistencia (mismo intent en las 3 corridas) | 100.0% (40/40) |
| Mensajes con intents distintos entre corridas | 0 |
| p50 / p95 latencia | 2972 ms / 3324 ms |
| Media / min / max latencia | 2992 / 2731 / 3465 ms |
| Tokens/seg (media de eval) | 12.8 |
| Errores / timeouts | 0 |
| Problemas de schema | ninguno |

**Fallos (agregados sobre las 3 corridas)**: ninguno

---

# Segunda ronda — 3 modelos adicionales

Fecha: 2026-09-03  
Modelos anadidos: `gemma3:4b`, `ministral-3:3b`, `qwen3.5:2b` (detectados con `ollama list`).  
**Configuracion identica a la primera ronda**: mismo corpus de 40 mensajes, mismos expected intents, mismo prompt,
mismo JSON Schema, `temperature=0`, `seed=42`, `num_predict=256`, timeout 60 s, 3 repeticiones, 1 calentamiento
descartado por modelo, ejecucion secuencial sin concurrencia, mismo metodo de medicion y mismo scoring.
`think=false` se aplico a `qwen3.5:2b` porque declara capacidad `thinking`, siguiendo la misma regla que ya
existia para `qwen3:4b`; `gemma3:4b` y `ministral-3:3b` no la declaran y no reciben el parametro.

360 inferencias nuevas (40 x 3 x 3). Los resultados de la primera ronda **no se re-ejecutaron**: se reutilizan
las mediciones originales del CSV.

## Tabla final — los 6 modelos

| Model            | Accuracy         | Accuracy errors | Schema | Consistency    | p50     | p95     | Avg     | tok/s | Score |
| ---------------- | ---------------- | --------------- | ------ | -------------- | ------- | ------- | ------- | ----- | ----- |
| qwen3:4b         | 100.0% (120/120) | 0/40            | 100.0% | 100.0% (40/40) | 2972 ms | 3324 ms | 2992 ms | 12.8  | 94.0  |
| ministral-3:3b * | 92.5% (111/120)  | 3/40            | 100.0% | 100.0% (40/40) | 2590 ms | 2819 ms | 2611 ms | 15.5  | 91.6  |
| qwen2.5:3b       | 90.0% (108/120)  | 4/40            | 100.0% | 100.0% (40/40) | 1781 ms | 2116 ms | 1826 ms | 16.7  | 95.0  |
| gemma3:4b *      | 90.0% (108/120)  | 4/40            | 100.0% | 100.0% (40/40) | 5701 ms | 6220 ms | 5615 ms | 13.2  | 84.7  |
| llama3.2:3b      | 87.5% (105/120)  | 5/40            | 100.0% | 100.0% (40/40) | 2234 ms | 2573 ms | 2273 ms | 16.0  | 90.7  |
| qwen3.5:2b *     | 85.0% (102/120)  | 6/40            | 100.0% | 100.0% (40/40) | 4790 ms | 5241 ms | 4811 ms | 15.7  | 83.1  |

`*` = modelo anadido en la segunda ronda. Ordenado por accuracy, desempate por p50.  
**Accuracy errors** = cuantos de los 40 mensajes unicos se clasificaron mal (un mensaje cuenta una vez aunque falle en las 3 corridas).

### Ranking global (mismo scoring: 50% accuracy, 20% JSON/schema, 15% consistencia, 15% latencia)

1. **qwen2.5:3b** — 95.0
2. **qwen3:4b** — 94.0
3. **ministral-3:3b** — 91.6
4. **llama3.2:3b** — 90.7
5. **gemma3:4b** — 84.7
6. **qwen3.5:2b** — 83.1

El termino de latencia se normaliza contra el p50 mas bajo del conjunto. Al entrar modelos nuevos ese
denominador cambia, asi que los scores absolutos de la primera ronda se recalculan; las metricas medidas
(accuracy, schema, consistencia, latencias, tok/s) son las mismas mediciones, sin re-ejecutar.

### Pareto frontier (accuracy vs p50)

**qwen2.5:3b** (90.0%, 1781 ms) → **ministral-3:3b** (92.5%, 2590 ms) → **qwen3:4b** (100.0%, 2972 ms)

| Modelo | Domina a | Dominado por |
| --- | --- | --- |
| qwen2.5:3b | llama3.2:3b, gemma3:4b, qwen3.5:2b | — (esta en la frontera) |
| llama3.2:3b | qwen3.5:2b | qwen2.5:3b |
| qwen3:4b | gemma3:4b, qwen3.5:2b | — (esta en la frontera) |
| gemma3:4b | — | qwen2.5:3b, qwen3:4b, ministral-3:3b |
| ministral-3:3b | gemma3:4b, qwen3.5:2b | — (esta en la frontera) |
| qwen3.5:2b | — | qwen2.5:3b, llama3.2:3b, qwen3:4b, ministral-3:3b |

Dominancia = accuracy >= y p50 <=, con al menos una de las dos estrictamente mejor.

## Detalle de los modelos nuevos

### gemma3:4b

| Metrica | Valor |
| --- | --- |
| Intent accuracy (global) | 90.0% (108/120) |
| Mensajes unicos fallados | 4 de 40 |
| Accuracy corpus base 1-20 | 100.0% (60/60) |
| Accuracy excluyendo ambiguos | 97.1% (102/105) |
| JSON validity rate | 100.0% |
| Schema validity rate | 100.0% |
| Consistencia | 100.0% (40/40) |
| Mensajes con intents distintos entre corridas | 0 |
| p50 / p95 latencia | 5701 ms / 6220 ms |
| Media / min / max latencia | 5615 / 3487 / 6385 ms |
| Tokens/seg | 13.2 |
| Errores / timeouts | 0 |
| Problemas de schema | ninguno |

**Mensajes fallados** (4/40):

| # | Mensaje | Esperado | Devuelto |
| --- | --- | --- | --- |
| 25 | quiero quedar chido para una boda | services | booking x3 |
| 30 * | q onda, tienen lugar hoy? | booking | hours x3 |
| 35 * | sale y vale | unknown | price x3 |
| 37 * | ya cerraron? | open_now | hours x3 |

`*` = caso marcado como ambiguo por el benchmark (solo entre los casos anadidos 21-40).

### ministral-3:3b

| Metrica | Valor |
| --- | --- |
| Intent accuracy (global) | 92.5% (111/120) |
| Mensajes unicos fallados | 3 de 40 |
| Accuracy corpus base 1-20 | 95.0% (57/60) |
| Accuracy excluyendo ambiguos | 97.1% (102/105) |
| JSON validity rate | 100.0% |
| Schema validity rate | 100.0% |
| Consistencia | 100.0% (40/40) |
| Mensajes con intents distintos entre corridas | 0 |
| p50 / p95 latencia | 2590 ms / 2819 ms |
| Media / min / max latencia | 2611 / 2422 / 3032 ms |
| Tokens/seg | 15.5 |
| Errores / timeouts | 0 |
| Problemas de schema | ninguno |

**Mensajes fallados** (3/40):

| # | Mensaje | Esperado | Devuelto |
| --- | --- | --- | --- |
| 12 | dónde están | location | open_now x3 |
| 30 * | q onda, tienen lugar hoy? | booking | open_now x3 |
| 33 * | me urge un corte hoy mismo | booking | open_now x3 |

`*` = caso marcado como ambiguo por el benchmark (solo entre los casos anadidos 21-40).

### qwen3.5:2b

| Metrica | Valor |
| --- | --- |
| Intent accuracy (global) | 85.0% (102/120) |
| Mensajes unicos fallados | 6 de 40 |
| Accuracy corpus base 1-20 | 90.0% (54/60) |
| Accuracy excluyendo ambiguos | 88.6% (93/105) |
| JSON validity rate | 100.0% |
| Schema validity rate | 100.0% |
| Consistencia | 100.0% (40/40) |
| Mensajes con intents distintos entre corridas | 0 |
| p50 / p95 latencia | 4790 ms / 5241 ms |
| Media / min / max latencia | 4811 / 2485 / 5592 ms |
| Tokens/seg | 15.7 |
| Errores / timeouts | 0 |
| Problemas de schema | ninguno |

**Mensajes fallados** (6/40):

| # | Mensaje | Esperado | Devuelto |
| --- | --- | --- | --- |
| 5 | ando buscando algo para verme mejor | services | greeting x3 |
| 19 | oye una pregunta | unknown | greeting x3 |
| 25 | quiero quedar chido para una boda | services | greeting x3 |
| 30 * | q onda, tienen lugar hoy? | booking | greeting x3 |
| 35 * | sale y vale | unknown | greeting x3 |
| 36 | manejan tinte o solo corte | services | greeting x3 |

`*` = caso marcado como ambiguo por el benchmark (solo entre los casos anadidos 21-40).

## Segunda ronda: por que gemma3 y qwen3.5 son lentos

El desglose de `prompt_eval_duration` explica casi toda la diferencia de latencia, y no es
la generacion:

| Modelo | prompt tokens | prompt_eval | eval | eval_count | tok/s generacion |
| --- | --- | --- | --- | --- | --- |
| qwen2.5:3b | 350 | 136 ms | 1682 ms | 28.1 | 16.7 |
| llama3.2:3b | 362 | 165 ms | 2099 ms | 33.5 | 16.0 |
| qwen3:4b | 352 | 235 ms | 2748 ms | 35.0 | 12.8 |
| ministral-3:3b | 330 | 138 ms | 2461 ms | 38.1 | 15.5 |
| **gemma3:4b** | 335 | **2644 ms** | 2956 ms | 39.0 | 13.2 |
| **qwen3.5:2b** | 337 | **2320 ms** | 2482 ms | 39.0 | 15.7 |

`gemma3:4b` y `qwen3.5:2b` tardan ~2.3-2.6 s solo en **leer** el prompt del sistema, contra
136-235 ms de los otros cuatro con un prompt del mismo tamano: unas 17-19 veces mas caro. Su
velocidad de generacion (13-16 tok/s) es normal. Dos causas plausibles: `qwen3.5:2b` viene en
**Q8_0** (el resto es Q4_K_M), o sea el doble de bytes de pesos que mover en CPU; y
`gemma3:4b` es un 4.3B multimodal con un embedding mucho mas grande. En KNO ese coste se
paga en **cada** llamada, porque el prompt del sistema son ~335 tokens fijos.

Comprobacion hecha: `think=false` si funciona en `qwen3.5:2b` — la respuesta no trae campo
`thinking` y su `eval_count` (39) esta en linea con el de los demas. Su lentitud **no** es
razonamiento oculto.

## Segunda ronda: los patrones de fallo importan mas que el porcentaje

Los tres modelos nuevos tuvieron 100% de JSON y schema validos, 0 errores, 0 timeouts y 100%
de consistencia (de nuevo, esperable con `temperature=0` y `seed=42`; el corolario util es
que **todos los fallos se repitieron 3/3**, son sesgos sistematicos).

- **`qwen3.5:2b` colapsa a `greeting`.** Sus 6 fallos devuelven `greeting`, los 6. No es
  ruido: es un modo de fallo degenerado — cuando no entiende, saluda en vez de devolver
  `unknown`. En KNO eso significa mandar un saludo a alguien que pregunto "manejan tinte o
  solo corte". Es el peor comportamiento posible para el rol, porque el fallback deja de ser
  detectable: `unknown` activa el estado vacio preparado, `greeting` no.
- **`ministral-3:3b` colapsa a `open_now`.** Sus 3 fallos devuelven `open_now`, incluido el
  caso base 12 `"dónde están"` — una pregunta de ubicacion sin ambiguedad, del corpus
  original. Un modelo que lee "donde estan" como "estan abiertos" falla la pregunta mas
  basica de una ficha de negocio.
- **`gemma3:4b` es el mas preciso de los nuevos donde importa:** 100% en el corpus base 1-20
  (solo el y `qwen3:4b` lo logran) y 97.1% excluyendo ambiguos. 3 de sus 4 fallos son casos
  que el propio benchmark marco como ambiguos. Su problema no es la calidad, es que un p50 de
  5701 ms lo saca de un chat de WhatsApp.

## Tres categorias separadas

- **Mejor calidad: `qwen3:4b`.** Unico con 100% (120/120), 0 de 40 mensajes fallados. Sigue
  sin ser alcanzado por ningun modelo nuevo.
- **Mejor velocidad: `qwen2.5:3b`.** p50 1781 ms, p95 2116 ms. Ningun modelo nuevo se le
  acerca; el mas rapido de los tres nuevos (`ministral-3:3b`, 2590 ms) es 45% mas lento.
- **Mejor equilibrio: `qwen3:4b`**, con `qwen2.5:3b` como alternativa si la latencia es un
  limite duro por debajo de 2 s. El detalle esta en el analisis del Pareto, mas abajo:
  `ministral-3:3b` esta en la frontera pero es una mala compra.

Nota sobre el score: `qwen2.5:3b` vuelve a encabezar el ranking numerico (95.0) por delante
de `qwen3:4b` (94.0), y por la misma razon que en la primera ronda — el termino de latencia
relativa, que pesa 15%, compensa 10 puntos de accuracy que pesan 50%. El ranking por score no
es el veredicto; las tres categorias de arriba si.

## Respuestas a las preguntas

**1. Cual tiene mayor accuracy?**
`qwen3:4b`, 100.0% (120/120), 0 de 40 mensajes fallados. Le sigue `ministral-3:3b` con 92.5%
(3/40 fallados). Ningun modelo nuevo mejoro el techo.

**2. Cual es mas rapido?**
`qwen2.5:3b`: p50 1781 ms, p95 2116 ms, media 1826 ms. Es el mas rapido de los seis por un
margen amplio (el siguiente, `llama3.2:3b`, esta 453 ms por detras en p50).

**3. Cual tiene mejor relacion accuracy/latencia?**
Depende del techo de latencia, y conviene mirarlo como coste marginal desde el mas rapido:

| Salto desde qwen2.5:3b | Coste en p50 | Ganancia de accuracy | ms por punto ganado |
| --- | --- | --- | --- |
| → ministral-3:3b | +809 ms | +2.5 pp | 324 ms/pp |
| → qwen3:4b | +1191 ms | +10.0 pp | 119 ms/pp |

`qwen3:4b` compra accuracy casi 3 veces mas barata que `ministral-3:3b`. Si hay presupuesto
para pasar de 1.8 s, la respuesta correcta es ir directo a `qwen3:4b`, no quedarse a medias.
Si el limite es duro por debajo de 2 s, entonces `qwen2.5:3b` es la unica opcion viable y su
ratio es el mejor por definicion.

**4. Cual elegirias para KNO si Gemini desapareciera manana?**
`qwen3:4b`, sin dudarlo. Es el unico que no falla ningun mensaje del corpus, cumple el
contrato JSON al 100%, y su p95 de 3324 ms cabe dentro del `AI_TIMEOUT` de 5 s que ya tiene
el codigo. En la arquitectura de KNO la IA solo entra cuando el matcher deterministico no
entiende, asi que el volumen de llamadas es bajo por diseno: se paga la latencia pocas veces
y se evita el error de intent siempre. La reserva sigue siendo la misma que en la primera
ronda: 3 s es en CPU pura (`size_vram: 0`), y el p95 deja poco margen para el reintento de
429/503 que contempla el codigo.

**5. Algun modelo nuevo domina a `qwen2.5:3b`?**
**No.** Ninguno de los tres cumple las dos condiciones a la vez:

- `ministral-3:3b`: mejor accuracy (92.5% vs 90.0%) pero peor p50 (2590 vs 1781 ms). No domina.
- `gemma3:4b`: accuracy identica (90.0%) y p50 mucho peor (5701 vs 1781 ms). No domina.
- `qwen3.5:2b`: peor en las dos (85.0%, 4790 ms). Al reves, `qwen2.5:3b` lo domina a el.

De hecho `qwen2.5:3b` sale de esta ronda **dominando a tres modelos** (`llama3.2:3b`,
`gemma3:4b`, `qwen3.5:2b`) y sin ser dominado por ninguno.

**6. Algun modelo nuevo domina a `qwen3:4b`?**
**No, y no puede.** `qwen3:4b` tiene 100% de accuracy, asi que la unica via de dominarlo seria
igualar el 100% con un p50 menor o igual a 2972 ms. Ninguno llega al 100%: el mejor de los
nuevos se queda en 92.5%. `qwen3:4b` domina a `gemma3:4b` y a `qwen3.5:2b`, y no es dominado
por nadie.

**7. Hay algun modelo con >=97.5% accuracy y p50 < 2000 ms?**
**No, ninguno de los seis.** Solo `qwen3:4b` supera el 97.5% de accuracy (100%), y su p50 es
2972 ms. Solo `qwen2.5:3b` baja de 2000 ms (1781 ms), y su accuracy es 90.0%. La casilla
"muy preciso y muy rapido" sigue vacia en esta maquina; es exactamente el hueco que hoy
llena Gemini Flash-Lite.

**8. Cual es el Pareto frontier entre accuracy y latencia?**

**`qwen2.5:3b`** (90.0%, 1781 ms) → **`ministral-3:3b`** (92.5%, 2590 ms) → **`qwen3:4b`**
(100.0%, 2972 ms)

Tres modelos no dominados. Los otros tres quedan fuera: `llama3.2:3b` (dominado por
`qwen2.5:3b`), `gemma3:4b` (dominado por los tres de la frontera) y `qwen3.5:2b` (dominado
por cuatro).

Matiz practico: que `ministral-3:3b` este en la frontera es cierto en el sentido formal, pero
es una posicion economicamente pobre. Esta a solo 382 ms de `qwen3:4b`, que le saca 7.5 puntos
de accuracy. En la practica la frontera util de KNO son sus dos extremos —`qwen2.5:3b` para
minimizar latencia, `qwen3:4b` para maximizar acierto— y el punto intermedio no compra nada
que valga la pena.

### Advertencias sobre el alcance de estos datos

- 40 mensajes x 3 corridas separan bien 100% de 85%, pero no afinan diferencias de 1-2 puntos
  entre modelos vecinos. `ministral-3:3b` (92.5%) y `qwen2.5:3b` (90.0%) se distinguen por un
  solo mensaje de 40: no es una diferencia sobre la que decidir.
- La consistencia del 100% en los seis modelos es consecuencia de `temperature=0` + `seed=42`,
  no una propiedad de los modelos. Con muestreo real no se sostiene.
- Todas las latencias son de esta maquina, en CPU, sin carga concurrente. `gemma3:4b` y
  `qwen3.5:2b` son las mas sensibles a esto: su cuello de botella es `prompt_eval`, que es
  justo lo que mas se beneficia de una GPU. En GPU su posicion relativa podria cambiar
  bastante; en CPU, hoy, estan fuera de juego.
