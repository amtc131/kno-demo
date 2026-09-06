package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

/*
 * Tests del segundo proveedor. Ninguno habla con la API real.
 *
 * Lo que se prueba es lo mismo que en Gemini y en el mismo orden, porque el
 * contrato es el mismo: los dos entran por Interpreter, los dos devuelven
 * APIError en un no-2xx y los dos pasan por ParseInterpretation. Si un día un
 * proveedor deja de cumplir alguna de esas tres cosas, los decoradores dejarían
 * de funcionar con él sin que nadie se entere.
 */

// openAIServer levanta un servidor de pruebas que responde lo que el test
// necesite, y de paso vigila que la clave viaje donde debe.
func openAIServer(t *testing.T, status int, body string) (*OpenAIInterpreter, *int, *[]byte) {
	t.Helper()

	var (
		hits    int
		lastReq []byte
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		lastReq, _ = io.ReadAll(r.Body)

		if got := r.Header.Get("Authorization"); got != "Bearer clave-de-prueba" {
			t.Errorf("cabecera Authorization = %q", got)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("nada debe viajar en la query: %q", r.URL.RawQuery)
		}
		if r.URL.Path != "/responses" {
			t.Errorf("ruta = %q, se esperaba /responses", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	interpreter, err := NewOpenAIInterpreter(OpenAIConfig{
		APIKey:  "clave-de-prueba",
		Timeout: 2 * time.Second,
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewOpenAIInterpreter: %v", err)
	}

	return interpreter, &hits, &lastReq
}

/*
 * respuesta envuelve un JSON del contrato como lo devolvería /v1/responses.
 *
 * Incluye un item de razonamiento sin contenido delante del mensaje, que es
 * como llega de verdad con un modelo que razona: si el decodificador se quedara
 * con el primer item en vez de con el primer output_text, no encontraría nada.
 */
func respuesta(payload string) string {
	body, _ := json.Marshal(map[string]any{
		"status": "completed",
		"output": []map[string]any{
			{"type": "reasoning", "content": []map[string]any{}},
			{"type": "message", "content": []map[string]any{
				{"type": "output_text", "text": payload},
			}},
		},
		"usage": map[string]any{
			"input_tokens":  120,
			"output_tokens": 18,
			"total_tokens":  138,
		},
	})
	return string(body)
}

// --- JSON válido -------------------------------------------------------------

func TestOpenAIInterpretaYReportaUsage(t *testing.T) {
	interpreter, hits, _ := openAIServer(t, http.StatusOK,
		respuesta(`{"intent":"price","service_hint":"corte con barba","day_hint":"","confidence":0.94}`))

	got, err := interpreter.Interpret(context.Background(), "cuánto sale el corte con barba")
	if err != nil {
		t.Fatalf("Interpret devolvió error: %v", err)
	}
	if got.Intent != IntentPrice || got.ServiceHint != "corte con barba" {
		t.Fatalf("interpretación = %+v", got)
	}
	if got.Confidence != 0.94 {
		t.Errorf("confidence = %v", got.Confidence)
	}
	if got.Usage.TotalTokens != 138 || got.Usage.InputTokens != 120 {
		t.Errorf("usage = %+v", got.Usage)
	}
	if *hits != 1 {
		t.Errorf("peticiones = %d, se esperaba 1", *hits)
	}
}

/*
 * La misma Interpretation que Gemini, campo por campo.
 *
 * Es lo que permite que el handler y el adaptador de pistas no sepan quién
 * contestó: si un proveedor rellenara la struct distinto, ReplyFor y el Hinter
 * se comportarían distinto según la configuración.
 */
func TestOpenAIYGeminiProducenLaMismaInterpretation(t *testing.T) {
	payload := `{"intent":"booking","service_hint":"corte moderno","day_hint":"manana","confidence":0.9}`

	openAI, _, _ := openAIServer(t, http.StatusOK, respuesta(payload))
	gemini, _, _ := geminiServer(t, http.StatusOK, candidate(payload))

	desdeOpenAI, err := openAI.Interpret(context.Background(), "una frase cualquiera")
	if err != nil {
		t.Fatalf("openai: %v", err)
	}
	desdeGemini, err := gemini.Interpret(context.Background(), "una frase cualquiera")
	if err != nil {
		t.Fatalf("gemini: %v", err)
	}

	// Usage y Attempts dependen del transporte; el contrato es el resto.
	desdeOpenAI.Usage, desdeGemini.Usage = Usage{}, Usage{}
	if desdeOpenAI != desdeGemini {
		t.Fatalf("los dos proveedores no producen lo mismo:\n openai = %+v\n gemini = %+v",
			desdeOpenAI, desdeGemini)
	}
}

/*
 * La petición lleva el esquema estricto y no lleva datos del negocio.
 *
 * Mismo control que en Gemini: el esquema reduce las respuestas mal formadas, y
 * que el prompt no incluya catálogo, precios ni enlaces es lo que impide que el
 * modelo "sepa" algo que le toca decidir a PostgreSQL.
 */
func TestOpenAIEnviaEsquemaEstrictoYNadaDelNegocio(t *testing.T) {
	interpreter, _, lastReq := openAIServer(t, http.StatusOK,
		respuesta(`{"intent":"services","service_hint":"","day_hint":"","confidence":0.8}`))

	if _, err := interpreter.Interpret(context.Background(), "qué manejan"); err != nil {
		t.Fatalf("Interpret: %v", err)
	}

	var sent struct {
		Model        string `json:"model"`
		Instructions string `json:"instructions"`
		Input        string `json:"input"`
		Temperature  *any   `json:"temperature"`
		Text         struct {
			Format struct {
				Type   string         `json:"type"`
				Strict bool           `json:"strict"`
				Schema map[string]any `json:"schema"`
			} `json:"format"`
		} `json:"text"`
		Reasoning struct {
			Effort string `json:"effort"`
		} `json:"reasoning"`
	}
	if err := json.Unmarshal(*lastReq, &sent); err != nil {
		t.Fatalf("la petición no era JSON válido: %v", err)
	}

	if sent.Model != DefaultOpenAIModel {
		t.Errorf("model = %q, se esperaba %q", sent.Model, DefaultOpenAIModel)
	}
	if sent.Text.Format.Type != "json_schema" || !sent.Text.Format.Strict {
		t.Errorf("formato = %+v, se esperaba json_schema estricto", sent.Text.Format)
	}
	if sent.Text.Format.Schema["additionalProperties"] != false {
		t.Errorf("strict exige additionalProperties=false: %+v", sent.Text.Format.Schema)
	}
	if sent.Reasoning.Effort != DefaultReasoningEffort {
		t.Errorf("reasoning.effort = %q", sent.Reasoning.Effort)
	}
	// Los modelos de razonamiento rechazan temperature: no se manda.
	if sent.Temperature != nil {
		t.Error("no debe enviarse temperature a un modelo de razonamiento")
	}

	// El enum del esquema sale de la misma lista que valida Go.
	props, _ := sent.Text.Format.Schema["properties"].(map[string]any)
	intent, _ := props["intent"].(map[string]any)
	enum, _ := intent["enum"].([]any)
	if len(enum) != len(allowedIntents) {
		t.Errorf("el enum tiene %d valores y allowedIntents %d", len(enum), len(allowedIntents))
	}

	// Nada del negocio viaja en la petición.
	for _, prohibido := range []string{"$", "http", "Yin", "corte de cabello", "08:00"} {
		if strings.Contains(sent.Instructions, prohibido) {
			t.Errorf("las instrucciones llevan %q: %s", prohibido, sent.Instructions)
		}
	}
	if sent.Instructions != SystemPrompt {
		t.Error("debería enviarse el mismo SystemPrompt que usa el otro proveedor")
	}
}

// --- JSON inválido -----------------------------------------------------------

/*
 * El esquema estricto no sustituye a la validación.
 *
 * Aunque el proveedor prometa un formato, lo que decide es
 * ParseInterpretation: es la misma frontera para los dos proveedores.
 */
func TestOpenAIValidaAunqueElProveedorDevuelva200(t *testing.T) {
	cases := map[string]string{
		"no es JSON":            `lo siento, no puedo ayudarte con eso`,
		"intención fuera":       `{"intent":"descuento","service_hint":"","day_hint":"","confidence":0.9}`,
		"sin confidence":        `{"intent":"price","service_hint":"","day_hint":""}`,
		"confidence fuera":      `{"intent":"price","service_hint":"","day_hint":"","confidence":4}`,
		"pista con salto":       "{\"intent\":\"price\",\"service_hint\":\"corte\\nbarba\",\"day_hint\":\"\",\"confidence\":0.9}",
		"respuesta sin mensaje": "",
	}

	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			body := respuesta(payload)
			if payload == "" {
				// Respuesta bien formada pero sin ningún output_text.
				body = `{"status":"completed","output":[],"usage":{}}`
			}
			interpreter, _, _ := openAIServer(t, http.StatusOK, body)

			if _, err := interpreter.Interpret(context.Background(), "algo"); !errors.Is(err, ErrInvalidInterpretation) {
				t.Fatalf("error = %v, se esperaba ErrInvalidInterpretation", err)
			}
		})
	}
}

// Un cuerpo que ni siquiera es JSON no puede tumbar el cliente.
func TestOpenAICuerpoIlegible(t *testing.T) {
	interpreter, _, _ := openAIServer(t, http.StatusOK, "<html>502</html>")

	if _, err := interpreter.Interpret(context.Background(), "algo"); err == nil {
		t.Fatal("debería devolver error")
	}
}

/*
 * El techo de tokens agotado se nombra aparte.
 *
 * Se arregla subiendo max_output_tokens o bajando el esfuerzo, no tocando el
 * parseo, y sin distinguirlo el diagnóstico se pierde.
 */
func TestOpenAIDetectaMaxTokensSinTexto(t *testing.T) {
	interpreter, _, _ := openAIServer(t, http.StatusOK,
		`{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[],"usage":{}}`)

	_, err := interpreter.Interpret(context.Background(), "algo")
	if !errors.Is(err, ErrInvalidInterpretation) {
		t.Fatalf("error = %v", err)
	}
	if !strings.Contains(err.Error(), "max_output_tokens") {
		t.Errorf("el error debería nombrar el techo: %v", err)
	}
}

// --- errores de la API -------------------------------------------------------

func TestOpenAIErroresDeLaAPI(t *testing.T) {
	cases := []struct {
		name   string
		status int
	}{
		{"401 sin credencial", http.StatusUnauthorized},
		{"404 modelo desconocido", http.StatusNotFound},
		{"429 cuota", http.StatusTooManyRequests},
		{"500 del proveedor", http.StatusInternalServerError},
		{"503 saturado", http.StatusServiceUnavailable},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			interpreter, _, _ := openAIServer(t, c.status,
				`{"error":{"message":"algo pasó","type":"invalid_request_error"}}`)

			_, err := interpreter.Interpret(context.Background(), "algo")

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, se esperaba *APIError", err)
			}
			if apiErr.StatusCode != c.status {
				t.Errorf("status = %d, se esperaba %d", apiErr.StatusCode, c.status)
			}
			if apiErr.Message != "algo pasó" {
				t.Errorf("mensaje = %q", apiErr.Message)
			}
		})
	}
}

/*
 * Sanitización: ni la clave ni el cuerpo entero salen en el error.
 *
 * Se reutiliza el saneado de Gemini porque el cuerpo de error tiene la misma
 * forma; esto fija que sigue aplicándose a este proveedor.
 */
func TestOpenAIErrorNoFiltraLaClave(t *testing.T) {
	// Un cuerpo de error que devuelve la credencial, que es justo lo que hacen
	// algunos proveedores al rechazar una clave.
	cuerpo := `{"error":{"message":"Incorrect API key provided: sk-proj-AAAABBBBCCCCDDDDEEEEFFFFGGGGHHHHIIII. You can find your key at..."}}`
	interpreter, _, _ := openAIServer(t, http.StatusUnauthorized, cuerpo)

	_, err := interpreter.Interpret(context.Background(), "algo")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v", err)
	}
	if strings.Contains(err.Error(), "sk-proj-AAAABBBBCCCCDDDDEEEEFFFFGGGGHHHHIIII") {
		t.Fatalf("el error filtró la clave: %v", err)
	}
	if !strings.Contains(apiErr.Message, "[oculto]") {
		t.Errorf("debería sustituirse por [oculto]: %q", apiErr.Message)
	}
	// Y la clave configurada tampoco aparece nunca.
	if strings.Contains(err.Error(), "clave-de-prueba") {
		t.Fatalf("el error filtró la clave configurada: %v", err)
	}
}

// Un cuerpo de error que no es el JSON esperado no se copia.
func TestOpenAIErrorConCuerpoInesperadoNoCopiaNada(t *testing.T) {
	interpreter, _, _ := openAIServer(t, http.StatusBadGateway, "<html>gateway</html>")

	_, err := interpreter.Interpret(context.Background(), "algo")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v", err)
	}
	if apiErr.Message != "" {
		t.Errorf("no debería copiarse nada del cuerpo: %q", apiErr.Message)
	}
}

// --- timeout -----------------------------------------------------------------

// El contexto de quien llama manda: es el presupuesto de la interpretación.
func TestOpenAIRespetaElContexto(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)

	interpreter, err := NewOpenAIInterpreter(OpenAIConfig{
		APIKey:  "clave-de-prueba",
		Timeout: 5 * time.Second,
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewOpenAIInterpreter: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	started := time.Now()
	_, err = interpreter.Interpret(ctx, "algo")
	elapsed := time.Since(started)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, se esperaba DeadlineExceeded", err)
	}
	if elapsed > time.Second {
		t.Fatalf("no cortó a tiempo: tardó %v", elapsed)
	}
}

// --- política de reintento, sin cambios -------------------------------------

/*
 * El reintento es el mismo decorador y la misma política: 429 y 503 se
 * reintentan una vez, el resto no.
 *
 * No se reimplementa nada en el proveedor; esto comprueba que la pila de
 * producción funciona igual con OpenAI detrás.
 */
func TestOpenAIUsaLaPoliticaDeReintentoExistente(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		wantHits int
	}{
		{"429 se reintenta una vez", http.StatusTooManyRequests, 2},
		{"503 se reintenta una vez", http.StatusServiceUnavailable, 2},
		{"500 no se reintenta", http.StatusInternalServerError, 1},
		{"401 no se reintenta", http.StatusUnauthorized, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			interpreter, hits, _ := openAIServer(t, c.status, `{"error":{"message":"x"}}`)
			pila := NewRetrying(interpreter, time.Millisecond)

			_, err := pila.Interpret(context.Background(), "algo")
			if err == nil {
				t.Fatal("debería fallar")
			}
			if *hits != c.wantHits {
				t.Fatalf("peticiones = %d, se esperaban %d", *hits, c.wantHits)
			}
			if got := AttemptsOf(err); got != c.wantHits {
				t.Errorf("attempts registrados = %d, se esperaban %d", got, c.wantHits)
			}
		})
	}
}

// El 503 seguido de éxito resuelve al segundo intento y lo deja en Attempts.
func TestOpenAIReintentoConExitoAlSegundo(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		if hits == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"error":{"message":"saturado"}}`)
			return
		}
		io.WriteString(w, respuesta(`{"intent":"booking","service_hint":"","day_hint":"","confidence":0.9}`))
	}))
	t.Cleanup(srv.Close)

	interpreter, err := NewOpenAIInterpreter(OpenAIConfig{
		APIKey: "clave-de-prueba", Timeout: 2 * time.Second, BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewOpenAIInterpreter: %v", err)
	}

	got, err := NewRetrying(interpreter, time.Millisecond).Interpret(context.Background(), "algo")
	if err != nil {
		t.Fatalf("Interpret: %v", err)
	}
	if got.Intent != IntentBooking {
		t.Errorf("intención = %q", got.Intent)
	}
	if got.Attempts != 2 {
		t.Errorf("attempts = %d, se esperaban 2", got.Attempts)
	}
	if hits != 2 {
		t.Errorf("peticiones = %d, se esperaban 2", hits)
	}
}

// La cuota se aplica igual: el decorador no conoce al proveedor.
func TestOpenAIRespetaElLimiteDeCuota(t *testing.T) {
	interpreter, hits, _ := openAIServer(t, http.StatusOK,
		respuesta(`{"intent":"services","service_hint":"","day_hint":"","confidence":0.9}`))
	limitado := NewRateLimited(interpreter, 1, time.Minute)

	if _, err := limitado.Interpret(context.Background(), "algo"); err != nil {
		t.Fatalf("la primera debería pasar: %v", err)
	}
	if _, err := limitado.Interpret(context.Background(), "otra"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("error = %v, se esperaba ErrRateLimited", err)
	}
	if *hits != 1 {
		t.Errorf("peticiones = %d: la segunda no debía salir", *hits)
	}
}

// --- construcción ------------------------------------------------------------

func TestNewOpenAIInterpreterExigeClaveYTimeout(t *testing.T) {
	if _, err := NewOpenAIInterpreter(OpenAIConfig{Timeout: time.Second}); !errors.Is(err, ErrMissingOpenAIKey) {
		t.Errorf("sin clave debería fallar con ErrMissingOpenAIKey: %v", err)
	}
	if _, err := NewOpenAIInterpreter(OpenAIConfig{APIKey: "x"}); err == nil {
		t.Error("sin timeout debería fallar")
	}
	if _, err := NewOpenAIInterpreter(OpenAIConfig{APIKey: "x", Timeout: -time.Second}); err == nil {
		t.Error("con timeout negativo debería fallar")
	}
}

func TestOpenAIModeloYNombre(t *testing.T) {
	porDefecto, err := NewOpenAIInterpreter(OpenAIConfig{APIKey: "x", Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewOpenAIInterpreter: %v", err)
	}
	if porDefecto.Name() != "openai" {
		t.Errorf("Name = %q", porDefecto.Name())
	}
	if porDefecto.Model() != DefaultOpenAIModel {
		t.Errorf("Model = %q, se esperaba %q", porDefecto.Model(), DefaultOpenAIModel)
	}
	// Y el modelo se puede configurar, que es lo que lee OPENAI_MODEL.
	otro, err := NewOpenAIInterpreter(OpenAIConfig{APIKey: "x", Model: "gpt-5-mini", Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewOpenAIInterpreter: %v", err)
	}
	if otro.Model() != "gpt-5-mini" {
		t.Errorf("Model = %q", otro.Model())
	}

	// ModelOf lo alcanza a través de los decoradores, que es como llega al log.
	pila := NewRateLimited(NewRetrying(porDefecto, time.Millisecond), 10, time.Minute)
	if got := ModelOf(pila); got != DefaultOpenAIModel {
		t.Errorf("ModelOf tras los decoradores = %q", got)
	}
	if got := pila.Name(); got != "openai" {
		t.Errorf("Name tras los decoradores = %q", got)
	}
}

func TestOpenAIModeloPorDefectoEsGPT5Nano(t *testing.T) {
	if DefaultOpenAIModel != "gpt-5-nano" {
		t.Fatalf("DefaultOpenAIModel = %q, se esperaba gpt-5-nano", DefaultOpenAIModel)
	}
}

// El esfuerzo de razonamiento se puede quitar, igual que en Gemini.
func TestOpenAIReasoningConfigurable(t *testing.T) {
	interpreter, _, lastReq := openAIServer(t, http.StatusOK,
		respuesta(`{"intent":"services","service_hint":"","day_hint":"","confidence":0.9}`))
	interpreter.reasoning = ""

	if _, err := interpreter.Interpret(context.Background(), "algo"); err != nil {
		t.Fatalf("Interpret: %v", err)
	}

	var sent map[string]any
	if err := json.Unmarshal(*lastReq, &sent); err != nil {
		t.Fatalf("petición ilegible: %v", err)
	}
	if _, presente := sent["reasoning"]; presente {
		t.Error(`con "none" no debería mandarse el campo reasoning`)
	}

	// Y "none" en la configuración produce exactamente eso.
	sinRazonamiento, err := NewOpenAIInterpreter(OpenAIConfig{
		APIKey: "x", Timeout: time.Second, ReasoningEffort: "none",
	})
	if err != nil {
		t.Fatalf("NewOpenAIInterpreter: %v", err)
	}
	if sinRazonamiento.reasoning != "" {
		t.Errorf("reasoning = %q, se esperaba vacío", sinRazonamiento.reasoning)
	}
}

// Un mensaje vacío no se manda a ningún proveedor.
func TestOpenAINoLlamaConTextoVacio(t *testing.T) {
	interpreter, hits, _ := openAIServer(t, http.StatusOK, respuesta(`{}`))

	got, err := interpreter.Interpret(context.Background(), "   ")
	if err != nil {
		t.Fatalf("Interpret: %v", err)
	}
	if got.Intent != IntentUnknown {
		t.Errorf("intención = %q, se esperaba unknown", got.Intent)
	}
	if *hits != 0 {
		t.Errorf("peticiones = %d, se esperaba 0", *hits)
	}
}

// El mensaje del cliente se recorta antes de salir del servicio.
func TestOpenAIRecortaMensajesLargos(t *testing.T) {
	interpreter, _, lastReq := openAIServer(t, http.StatusOK,
		respuesta(`{"intent":"unknown","service_hint":"","day_hint":"","confidence":0}`))

	if _, err := interpreter.Interpret(context.Background(), strings.Repeat("a", maxUserTextLen*3)); err != nil {
		t.Fatalf("Interpret: %v", err)
	}

	var sent struct {
		Input string `json:"input"`
	}
	if err := json.Unmarshal(*lastReq, &sent); err != nil {
		t.Fatalf("petición ilegible: %v", err)
	}
	if len(sent.Input) != maxUserTextLen {
		t.Errorf("longitud enviada = %d, se esperaba %d", len(sent.Input), maxUserTextLen)
	}
}
