package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// geminiServer levanta un servidor de pruebas que responde lo que el test
// necesite. Ningún test de la suite habla con la API real.
func geminiServer(t *testing.T, status int, body string) (*GeminiInterpreter, *int, *[]byte) {
	t.Helper()

	var (
		hits    int
		lastReq []byte
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		lastReq, _ = io.ReadAll(r.Body)

		if r.Header.Get("x-goog-api-key") == "" {
			t.Error("la petición no lleva la cabecera de la clave")
		}
		if strings.Contains(r.URL.RawQuery, "key=") {
			t.Error("la clave no debe viajar en la URL")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	interpreter, err := NewGeminiInterpreter(GeminiConfig{
		APIKey:  "clave-de-prueba",
		Timeout: 2 * time.Second,
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewGeminiInterpreter: %v", err)
	}

	return interpreter, &hits, &lastReq
}

// candidate envuelve un JSON del contrato como lo devolvería Gemini.
func candidate(payload string) string {
	body, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{{
			"content":      map[string]any{"parts": []map[string]any{{"text": payload}}},
			"finishReason": "STOP",
		}},
		"usageMetadata": map[string]any{
			"promptTokenCount":     120,
			"candidatesTokenCount": 18,
			"totalTokenCount":      138,
		},
	})
	return string(body)
}

func TestGeminiInterpretaYReportaUsage(t *testing.T) {
	interpreter, _, _ := geminiServer(t, http.StatusOK,
		candidate(`{"intent":"price","service_hint":"corte con barba","day_hint":"","confidence":0.94}`))

	got, err := interpreter.Interpret(context.Background(), "cuánto sale el corte con barba")
	if err != nil {
		t.Fatalf("Interpret devolvió error: %v", err)
	}
	if got.Intent != IntentPrice || got.ServiceHint != "corte con barba" {
		t.Fatalf("interpretación = %+v", got)
	}
	if got.Usage.TotalTokens != 138 || got.Usage.InputTokens != 120 {
		t.Errorf("usage = %+v", got.Usage)
	}
}

/*
 * La petición lleva el esquema estricto y no lleva datos del negocio.
 *
 * El esquema reduce las respuestas mal formadas; que el prompt no incluya
 * catálogo, precios ni enlaces es lo que impide que el modelo pueda "saber"
 * algo que le tocaría decidir a PostgreSQL.
 */
func TestGeminiEnviaEsquemaEstrictoYNadaDelNegocio(t *testing.T) {
	interpreter, _, lastReq := geminiServer(t, http.StatusOK,
		candidate(`{"intent":"unknown","service_hint":"","day_hint":"","confidence":0}`))

	if _, err := interpreter.Interpret(context.Background(), "hola"); err != nil {
		t.Fatalf("Interpret: %v", err)
	}

	var sent struct {
		GenerationConfig struct {
			ResponseMimeType string `json:"responseMimeType"`
			ResponseSchema   struct {
				Properties struct {
					Intent struct {
						Enum []string `json:"enum"`
					} `json:"intent"`
				} `json:"properties"`
				Required []string `json:"required"`
			} `json:"responseSchema"`
			Temperature     float64 `json:"temperature"`
			MaxOutputTokens int     `json:"maxOutputTokens"`
		} `json:"generationConfig"`
	}
	if err := json.Unmarshal(*lastReq, &sent); err != nil {
		t.Fatalf("la petición no es JSON válido: %v", err)
	}

	if sent.GenerationConfig.ResponseMimeType != "application/json" {
		t.Errorf("responseMimeType = %q", sent.GenerationConfig.ResponseMimeType)
	}
	if sent.GenerationConfig.Temperature != 0 {
		t.Errorf("temperature = %v, se esperaba 0", sent.GenerationConfig.Temperature)
	}
	if sent.GenerationConfig.MaxOutputTokens != defaultMaxOutputTokens {
		t.Errorf("maxOutputTokens = %d", sent.GenerationConfig.MaxOutputTokens)
	}
	if len(sent.GenerationConfig.ResponseSchema.Required) != 4 {
		t.Errorf("required = %v", sent.GenerationConfig.ResponseSchema.Required)
	}

	// El enum del esquema tiene que ser exactamente el que valida Go.
	enum := sent.GenerationConfig.ResponseSchema.Properties.Intent.Enum
	if len(enum) != len(allowedIntents) {
		t.Fatalf("el enum del esquema tiene %d valores y Go acepta %d", len(enum), len(allowedIntents))
	}
	for _, name := range enum {
		if !allowedIntents[Intent(name)] {
			t.Errorf("el esquema ofrece %q, que Go no acepta", name)
		}
	}

	prohibido := []string{
		"setmore", "maps.app.goo.gl", "yin barber", "$100", "08:00",
		"corte de cabello básico", "america/mexico_city", "1356378820884738",
		"clave-de-prueba",
	}
	cuerpo := strings.ToLower(string(*lastReq))
	for _, bad := range prohibido {
		if strings.Contains(cuerpo, strings.ToLower(bad)) {
			t.Errorf("la petición lleva %q", bad)
		}
	}
}

// La validación de Go manda aunque el proveedor tenga esquema: un 200 con algo
// que no cumple el contrato se rechaza igual.
func TestGeminiValidaAunqueElProveedorDevuelva200(t *testing.T) {
	cases := []struct{ name, body string }{
		{"intención fuera del enum", candidate(`{"intent":"descuento","confidence":0.9}`)},
		{"confidence fuera de rango", candidate(`{"intent":"price","confidence":7}`)},
		{"no es JSON", candidate("claro, el corte cuesta $150")},
		{"sin candidatos", `{"candidates":[]}`},
		{"cuerpo vacío", `{}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			interpreter, _, _ := geminiServer(t, http.StatusOK, tc.body)

			if _, err := interpreter.Interpret(context.Background(), "algo"); !errors.Is(err, ErrInvalidInterpretation) {
				t.Fatalf("se esperaba ErrInvalidInterpretation, se obtuvo %v", err)
			}
		})
	}
}

/*
 * Un no-2xx llega como APIError con el código y un mensaje corto.
 *
 * El mensaje sirve para diagnosticar ("model not found" contra "invalid
 * argument"), pero cualquier cosa con pinta de credencial se tapa antes.
 */
func TestGeminiErroresDeLaAPI(t *testing.T) {
	const claveFalsa = "AIzaSyD3sT0nlyF4k3K3yF0rT3st1ng1234567"

	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			body := `{"error":{"code":` + strconv.Itoa(status) +
				`,"message":"API key not valid: ` + claveFalsa + `","status":"INVALID_ARGUMENT"}}`
			interpreter, _, _ := geminiServer(t, status, body)

			_, err := interpreter.Interpret(context.Background(), "algo")
			if err == nil {
				t.Fatal("se esperaba error")
			}

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("se esperaba *APIError, se obtuvo %T", err)
			}
			if apiErr.StatusCode != status {
				t.Errorf("StatusCode = %d, se esperaba %d", apiErr.StatusCode, status)
			}
			if !strings.Contains(apiErr.Message, "API key not valid") {
				t.Errorf("el mensaje perdió la parte útil: %q", apiErr.Message)
			}
			if strings.Contains(err.Error(), claveFalsa) {
				t.Fatalf("el error filtró la credencial: %v", err)
			}
			if !strings.Contains(apiErr.Message, "[oculto]") {
				t.Errorf("la credencial debía taparse, mensaje = %q", apiErr.Message)
			}
		})
	}
}

// Un cuerpo que no es el JSON de error esperado no se copia al mensaje.
func TestGeminiErrorConCuerpoInesperadoNoCopiaNada(t *testing.T) {
	interpreter, _, _ := geminiServer(t, http.StatusBadGateway, "<html>proxy interno secreto</html>")

	_, err := interpreter.Interpret(context.Background(), "algo")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("se esperaba *APIError, se obtuvo %T", err)
	}
	if apiErr.Message != "" {
		t.Fatalf("no debía copiarse nada del cuerpo: %q", apiErr.Message)
	}
	if strings.Contains(err.Error(), "proxy interno") {
		t.Fatalf("el error filtró el cuerpo: %v", err)
	}
}

// El mensaje del proveedor se recorta: nada de volcados largos en el log.
func TestGeminiRecortaMensajesLargos(t *testing.T) {
	largo := strings.Repeat("detalle ", 200)
	interpreter, _, _ := geminiServer(t, http.StatusBadRequest,
		`{"error":{"message":"`+largo+`"}}`)

	_, err := interpreter.Interpret(context.Background(), "algo")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("se esperaba *APIError, se obtuvo %T", err)
	}
	if len(apiErr.Message) > maxProviderMessageLen+len("…") {
		t.Fatalf("el mensaje no se recortó: %d caracteres", len(apiErr.Message))
	}
}

func TestGeminiRespetaElContexto(t *testing.T) {
	// Un servidor lento: responde mucho después del timeout del cliente. No se
	// espera al contexto de la petición porque httptest.Close bloquearía hasta
	// que el handler volviera.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
		io.WriteString(w, candidate(`{"intent":"price","confidence":1}`))
	}))
	t.Cleanup(srv.Close)

	interpreter, err := NewGeminiInterpreter(GeminiConfig{
		APIKey: "clave", Timeout: time.Minute, BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewGeminiInterpreter: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	started := time.Now()
	if _, err := interpreter.Interpret(ctx, "algo"); err == nil {
		t.Fatal("se esperaba error por timeout")
	}
	if elapsed := time.Since(started); elapsed > 200*time.Millisecond {
		t.Fatalf("el contexto no cortó la llamada: tardó %v", elapsed)
	}
}

func TestNewGeminiInterpreterExigeClaveYTimeout(t *testing.T) {
	if _, err := NewGeminiInterpreter(GeminiConfig{Timeout: time.Second}); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("se esperaba ErrMissingAPIKey, se obtuvo %v", err)
	}
	if _, err := NewGeminiInterpreter(GeminiConfig{APIKey: "k"}); err == nil {
		t.Fatal("un timeout de cero debería ser error")
	}

	interpreter, err := NewGeminiInterpreter(GeminiConfig{APIKey: "k", Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewGeminiInterpreter: %v", err)
	}
	if interpreter.Model() != DefaultModel {
		t.Errorf("Model = %q, se esperaba %q", interpreter.Model(), DefaultModel)
	}
	// El nombre va al log: nunca puede llevar la clave.
	if strings.Contains(interpreter.Name(), "k") && interpreter.Name() != "gemini" {
		t.Errorf("Name = %q", interpreter.Name())
	}
}

// Un texto vacío no gasta una llamada.
func TestGeminiNoLlamaConTextoVacio(t *testing.T) {
	interpreter, hits, _ := geminiServer(t, http.StatusOK, candidate(`{"intent":"price","confidence":1}`))

	got, err := interpreter.Interpret(context.Background(), "   ")
	if err != nil {
		t.Fatalf("Interpret: %v", err)
	}
	if got.Intent != IntentUnknown {
		t.Errorf("Intent = %q", got.Intent)
	}
	if *hits != 0 {
		t.Fatalf("se llamó a la API %d veces con texto vacío", *hits)
	}
}

// sentBody devuelve el generationConfig que se envió, ya decodificado.
func sentGenerationConfig(t *testing.T, raw []byte) map[string]any {
	t.Helper()

	var sent struct {
		GenerationConfig map[string]any `json:"generationConfig"`
	}
	if err := json.Unmarshal(raw, &sent); err != nil {
		t.Fatalf("la petición no es JSON válido: %v", err)
	}
	return sent.GenerationConfig
}

/*
 * El nivel de razonamiento va como thinkingLevel dentro de thinkingConfig.
 *
 * Los modelos 3.x razonan por defecto; para clasificar una frase eso solo suma
 * latencia. thinkingBudget es de la generación 2.5 y no debe aparecer.
 */
func TestGeminiEnviaThinkingLevelMinimal(t *testing.T) {
	interpreter, _, lastReq := geminiServer(t, http.StatusOK,
		candidate(`{"intent":"unknown","service_hint":"","day_hint":"","confidence":0}`))

	if _, err := interpreter.Interpret(context.Background(), "hola"); err != nil {
		t.Fatalf("Interpret: %v", err)
	}

	generation := sentGenerationConfig(t, *lastReq)
	thinking, ok := generation["thinkingConfig"].(map[string]any)
	if !ok {
		t.Fatalf("falta thinkingConfig en generationConfig: %v", generation)
	}
	if thinking["thinkingLevel"] != DefaultThinkingLevel {
		t.Errorf("thinkingLevel = %v, se esperaba %q", thinking["thinkingLevel"], DefaultThinkingLevel)
	}
	if _, hay := thinking["thinkingBudget"]; hay {
		t.Error("thinkingBudget no debe enviarse con modelos 3.x")
	}
	if strings.Contains(string(*lastReq), "thinkingBudget") {
		t.Error("la petición menciona thinkingBudget")
	}
}

// El nivel es configurable, y "none" quita el campo por completo: es la vía de
// escape si algún modelo lo rechazara.
func TestGeminiThinkingLevelConfigurable(t *testing.T) {
	cases := []struct {
		name      string
		configura string
		quiere    any
		presente  bool
	}{
		{"por defecto", "", DefaultThinkingLevel, true},
		{"explícito", "low", "low", true},
		{"desactivado", "none", nil, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				var sent struct {
					GenerationConfig map[string]any `json:"generationConfig"`
				}
				json.Unmarshal(body, &sent)

				thinking, hay := sent.GenerationConfig["thinkingConfig"].(map[string]any)
				if hay != tc.presente {
					t.Errorf("thinkingConfig presente = %v, se esperaba %v", hay, tc.presente)
				}
				if tc.presente && thinking["thinkingLevel"] != tc.quiere {
					t.Errorf("thinkingLevel = %v, se esperaba %v", thinking["thinkingLevel"], tc.quiere)
				}

				io.WriteString(w, candidate(`{"intent":"unknown","service_hint":"","day_hint":"","confidence":0}`))
			}))
			t.Cleanup(srv.Close)

			interpreter, err := NewGeminiInterpreter(GeminiConfig{
				APIKey: "clave", Timeout: 2 * time.Second, BaseURL: srv.URL,
				ThinkingLevel: tc.configura,
			})
			if err != nil {
				t.Fatalf("NewGeminiInterpreter: %v", err)
			}
			if _, err := interpreter.Interpret(context.Background(), "hola"); err != nil {
				t.Fatalf("Interpret: %v", err)
			}
		})
	}
}

/*
 * Si el modelo agota el techo pensando, se dice con esas palabras.
 *
 * Es el fallo que confunde: la API responde 200, pero sin texto. Nombrarlo
 * evita perseguirlo como si fuera un problema de parseo.
 */
func TestGeminiDetectaMaxTokensSinTexto(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{{
			"content":      map[string]any{"parts": []map[string]any{}},
			"finishReason": "MAX_TOKENS",
		}},
		"usageMetadata": map[string]any{"totalTokenCount": 2048},
	})
	interpreter, _, _ := geminiServer(t, http.StatusOK, string(body))

	_, err := interpreter.Interpret(context.Background(), "algo")
	if !errors.Is(err, ErrInvalidInterpretation) {
		t.Fatalf("se esperaba ErrInvalidInterpretation, se obtuvo %v", err)
	}
	if !strings.Contains(err.Error(), "MAX_TOKENS") {
		t.Fatalf("el error debería nombrar la causa: %v", err)
	}
}

/*
 * El techo de salida se ajusta a lo que se midió, con margen.
 *
 * Un corpus real dio ~21 tokens de salida por respuesta. El valor elegido deja
 * margen de sobra sin regalar presupuesto, y por arriba se acota para que un
 * descuido no vuelva a dejarlo en miles de tokens sin motivo.
 */
func TestGeminiTechoDeTokensAjustadoALoMedido(t *testing.T) {
	interpreter, _, lastReq := geminiServer(t, http.StatusOK,
		candidate(`{"intent":"unknown","service_hint":"","day_hint":"","confidence":0}`))

	if _, err := interpreter.Interpret(context.Background(), "hola"); err != nil {
		t.Fatalf("Interpret: %v", err)
	}

	generation := sentGenerationConfig(t, *lastReq)
	if got := generation["maxOutputTokens"]; got != float64(defaultMaxOutputTokens) {
		t.Fatalf("maxOutputTokens = %v, se esperaba %d", got, defaultMaxOutputTokens)
	}

	const observado = 24 // tokens de salida medidos en el corpus real
	if defaultMaxOutputTokens < 4*observado {
		t.Errorf("un techo de %d deja poco margen sobre los %d tokens medidos",
			defaultMaxOutputTokens, observado)
	}
	if defaultMaxOutputTokens > 512 {
		t.Errorf("un techo de %d es mucho más de lo que la respuesta necesita",
			defaultMaxOutputTokens)
	}
}

/*
 * Las capas de InterpretWith se pueden quitar una a una.
 *
 * Es lo que permite aislar contra la API real qué campo rompe, sin editar
 * código en medio del diagnóstico.
 */
func TestInterpretWithRecortaLaPeticion(t *testing.T) {
	interpreter, _, lastReq := geminiServer(t, http.StatusOK,
		candidate(`{"intent":"unknown","service_hint":"","day_hint":"","confidence":0}`))

	// Capa A: solo contents.
	if _, err := interpreter.InterpretWith(context.Background(), "hola", Features{}); err != nil {
		t.Fatalf("InterpretWith: %v", err)
	}

	var sent map[string]any
	if err := json.Unmarshal(*lastReq, &sent); err != nil {
		t.Fatalf("la petición no es JSON válido: %v", err)
	}
	if _, hay := sent["systemInstruction"]; hay {
		t.Error("la capa mínima no debe llevar systemInstruction")
	}
	if _, hay := sent["generationConfig"]; hay {
		t.Error("la capa mínima no debe llevar generationConfig")
	}
	if _, hay := sent["contents"]; !hay {
		t.Error("falta contents")
	}
}

/*
 * Probe no valida el contrato: eso es cosa de ParseInterpretation.
 *
 * Una respuesta de texto libre con 200 es un éxito de transporte. Confundir
 * ambas cosas era lo que hacía inservible el diagnóstico por capas.
 */
func TestProbeDevuelveTextoLibreSinError(t *testing.T) {
	const libre = "¡Claro! Con gusto te cuento sobre nuestros servicios."
	body, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{{
			"content":      map[string]any{"parts": []map[string]any{{"text": libre}}},
			"finishReason": "STOP",
		}},
		"usageMetadata": map[string]any{
			"promptTokenCount": 30, "candidatesTokenCount": 12, "totalTokenCount": 42,
		},
	})
	interpreter, _, _ := geminiServer(t, http.StatusOK, string(body))

	result, err := interpreter.Probe(context.Background(), "hola", Features{})
	if err != nil {
		t.Fatalf("Probe devolvió error con una respuesta válida de la API: %v", err)
	}
	if result.Text != libre {
		t.Errorf("Text = %q", result.Text)
	}
	if result.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d", result.StatusCode)
	}
	if result.FinishReason != "STOP" {
		t.Errorf("FinishReason = %q", result.FinishReason)
	}
	if result.Usage.TotalTokens != 42 {
		t.Errorf("Usage = %+v", result.Usage)
	}

	// La misma respuesta por el camino de producción sí se rechaza.
	if _, err := interpreter.InterpretWith(context.Background(), "hola", Features{}); !errors.Is(err, ErrInvalidInterpretation) {
		t.Fatalf("Interpret debía rechazar el texto libre, se obtuvo %v", err)
	}
}

// Sin texto, Probe lo informa en vez de fallar: el finishReason es el dato.
func TestProbeSinTextoNoEsError(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{{
			"content":      map[string]any{"parts": []map[string]any{}},
			"finishReason": "MAX_TOKENS",
		}},
		"usageMetadata": map[string]any{"totalTokenCount": 2048},
	})
	interpreter, _, _ := geminiServer(t, http.StatusOK, string(body))

	result, err := interpreter.Probe(context.Background(), "hola", DefaultFeatures())
	if err != nil {
		t.Fatalf("Probe devolvió error: %v", err)
	}
	if result.Text != "" {
		t.Errorf("Text = %q, se esperaba vacío", result.Text)
	}
	if result.FinishReason != "MAX_TOKENS" {
		t.Errorf("FinishReason = %q", result.FinishReason)
	}
}

// Un no-2xx sí es error de Probe, y conserva el código.
func TestProbeErrorDeLaAPI(t *testing.T) {
	interpreter, _, _ := geminiServer(t, http.StatusNotFound,
		`{"error":{"message":"model not found"}}`)

	result, err := interpreter.Probe(context.Background(), "hola", DefaultFeatures())
	if err == nil {
		t.Fatal("se esperaba error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("se esperaba *APIError 404, se obtuvo %v", err)
	}
	if result.StatusCode != http.StatusNotFound {
		t.Errorf("el resultado debía conservar el código: %d", result.StatusCode)
	}
}

/*
 * El esquema se queda en lo mínimo.
 *
 * También se paga en tokens de entrada en cada mensaje: cuatro propiedades, el
 * enum de intent y los required. Las descripciones sobran porque lo que hay que
 * explicar ya está en el prompt.
 */
func TestResponseSchemaEsMinimo(t *testing.T) {
	schema := responseSchema()

	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("el esquema no declara properties")
	}
	if len(props) != 4 {
		t.Fatalf("propiedades = %d, se esperaban 4", len(props))
	}

	for _, nombre := range []string{"intent", "service_hint", "day_hint", "confidence"} {
		if _, hay := props[nombre]; !hay {
			t.Errorf("falta la propiedad %q", nombre)
		}
	}

	// Sin descripciones en ninguna propiedad.
	for nombre, def := range props {
		campo, ok := def.(map[string]any)
		if !ok {
			t.Fatalf("la propiedad %q no es un objeto", nombre)
		}
		if _, hay := campo["description"]; hay {
			t.Errorf("la propiedad %q lleva una description que se paga en cada mensaje", nombre)
		}
	}

	// El enum cerrado es lo que no se puede perder.
	intent := props["intent"].(map[string]any)
	enum, ok := intent["enum"].([]string)
	if !ok || len(enum) != len(allowedIntents) {
		t.Fatalf("el enum de intent no coincide con lo que valida Go: %v", intent["enum"])
	}

	required, ok := schema["required"].([]string)
	if !ok || len(required) != 4 {
		t.Fatalf("required = %v, se esperaban las cuatro propiedades", schema["required"])
	}
}

// El modelo se puede cambiar por entorno sin tocar código: es lo que permite
// comparar dos modelos con el mismo corpus.
func TestGeminiModeloConfigurable(t *testing.T) {
	for _, modelo := range []string{"gemini-3.1-flash-lite", "gemini-3.5-flash-lite", "gemini-3.8-flash"} {
		t.Run(modelo, func(t *testing.T) {
			var pedido string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				pedido = r.URL.Path
				io.WriteString(w, candidate(`{"intent":"unknown","service_hint":"","day_hint":"","confidence":0}`))
			}))
			t.Cleanup(srv.Close)

			interpreter, err := NewGeminiInterpreter(GeminiConfig{
				APIKey: "clave", Timeout: time.Second, BaseURL: srv.URL, Model: modelo,
			})
			if err != nil {
				t.Fatalf("NewGeminiInterpreter: %v", err)
			}
			if _, err := interpreter.Interpret(context.Background(), "hola"); err != nil {
				t.Fatalf("Interpret: %v", err)
			}

			if !strings.Contains(pedido, modelo) {
				t.Fatalf("la ruta no usó el modelo pedido: %s", pedido)
			}
			if interpreter.Model() != modelo {
				t.Errorf("Model = %q", interpreter.Model())
			}
		})
	}
}

/*
 * El modelo por defecto es el que ganó el benchmark.
 *
 * Con el mismo corpus de 15 frases: p50 728 ms frente a 1650 ms, p95 839 ms
 * frente a 10 s y cero timeouts frente a uno. Si alguien lo cambia sin repetir
 * la medición, este test lo hace explícito.
 */
func TestModeloPorDefecto(t *testing.T) {
	if DefaultModel != "gemini-3.5-flash-lite" {
		t.Fatalf("DefaultModel = %q, se esperaba gemini-3.5-flash-lite", DefaultModel)
	}
}
