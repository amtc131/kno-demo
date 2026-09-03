/*
 * Cliente de la API de Gemini.
 *
 * net/http contra generateContent, sin SDK: la petición que hace falta para
 * clasificar una frase son tres campos y una cabecera, y el SDK de Google
 * arrastraría un árbol de dependencias que este módulo no necesita.
 *
 * Este tipo solo transporta: recibe texto, devuelve texto. Quien decide si la
 * respuesta es aceptable es ParseInterpretation, aunque el modelo la haya
 * generado contra un esquema.
 */
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

	/*
	 * DefaultModel es el modelo por defecto del intérprete.
	 *
	 * Elegido con el mismo corpus de 15 frases contra gemini-3.1-flash-lite:
	 * p50 728 ms frente a 1650 ms, p95 839 ms frente a 10 s, y cero timeouts
	 * frente a uno. Clasificar una frase corta pide latencia baja, no capacidad
	 * de razonamiento.
	 */
	DefaultModel = "gemini-3.5-flash-lite"

	/*
	 * DefaultThinkingLevel mantiene el razonamiento al mínimo.
	 *
	 * Los modelos 3.x razonan por defecto, y para clasificar una frase eso solo
	 * añade segundos y tokens. El nivel se expresa con thinkingLevel;
	 * thinkingBudget es de la generación 2.5 y no se usa aquí.
	 */
	DefaultThinkingLevel = "minimal"

	/*
	 * defaultMaxOutputTokens es el techo de la respuesta.
	 *
	 * Un corpus real de 15 frases dio ~21 tokens de salida por respuesta, así que
	 * 256 deja doce veces ese margen. No se baja más porque en los modelos que
	 * razonan los tokens de pensamiento pueden contar contra este techo, y
	 * quedarse corto devuelve MAX_TOKENS sin texto —caso que el cliente detecta
	 * y nombra— en vez de una respuesta truncada silenciosa.
	 */
	defaultMaxOutputTokens = 256

	// maxUserTextLen recorta el mensaje del cliente antes de enviarlo. Nadie
	// clasifica mejor con 4 KB de texto, y limita lo que sale del servicio.
	maxUserTextLen = 1000

	// maxResponseBytes acota lo que se lee de la API.
	maxResponseBytes = 64 << 10

	// clientTimeoutMargin separa el corte del http.Client del corte del
	// contexto, para que se pueda distinguir cuál de los dos disparó.
	clientTimeoutMargin = 2 * time.Second
)

// GeminiConfig son los datos que necesita el cliente.
type GeminiConfig struct {
	APIKey  string
	Model   string
	Timeout time.Duration

	// ThinkingLevel sobrescribe el nivel de razonamiento. Vacío usa
	// DefaultThinkingLevel; "none" no manda el campo.
	ThinkingLevel string

	// BaseURL permite apuntar a un servidor de pruebas. Vacío en producción.
	BaseURL string
}

// GeminiInterpreter implementa Interpreter contra la API de Gemini.
type GeminiInterpreter struct {
	apiKey   string
	model    string
	baseURL  string
	features Features
	client   *http.Client
}

var _ Interpreter = (*GeminiInterpreter)(nil)

// ErrMissingAPIKey impide construir un intérprete que fallaría en cada mensaje.
var ErrMissingAPIKey = errors.New("ai: falta GEMINI_API_KEY")

func NewGeminiInterpreter(cfg GeminiConfig) (*GeminiInterpreter, error) {
	if cfg.APIKey == "" {
		return nil, ErrMissingAPIKey
	}
	if cfg.Timeout <= 0 {
		return nil, fmt.Errorf("ai: el timeout debe ser mayor que cero, es %s", cfg.Timeout)
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = geminiBaseURL
	}

	features := DefaultFeatures()
	if cfg.ThinkingLevel != "" {
		// "none" es la vía explícita para no mandar el campo, por si la API lo
		// rechazara en algún modelo.
		if cfg.ThinkingLevel == "none" {
			features.ThinkingLevel = ""
		} else {
			features.ThinkingLevel = cfg.ThinkingLevel
		}
	}

	return &GeminiInterpreter{
		apiKey:   cfg.APIKey,
		model:    cfg.Model,
		baseURL:  strings.TrimSuffix(cfg.BaseURL, "/"),
		features: features,
		// El timeout del cliente es una red de seguridad: el contexto que pasa
		// quien llama es la autoridad, y por eso se le da margen.
		client: &http.Client{Timeout: cfg.Timeout + clientTimeoutMargin},
	}, nil
}

// Name identifica al intérprete en el log. Lleva el modelo, nunca la clave.
func (g *GeminiInterpreter) Name() string { return "gemini" }

// Model es el identificador del modelo, para el log.
func (g *GeminiInterpreter) Model() string { return g.model }

/*
 * responseSchema es el contrato que se le impone al modelo.
 *
 * Lo mínimo que hace falta: cuatro propiedades, la intención como enum cerrado
 * y todas obligatorias. Sin descripciones: el esquema también se paga en tokens
 * de entrada en cada mensaje, y lo que hay que explicar ya está en el prompt.
 *
 * Reduce las respuestas mal formadas; no sustituye a ParseInterpretation, que
 * sigue siendo la frontera de confianza.
 */
func responseSchema() map[string]any {
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"intent":       map[string]any{"type": "STRING", "enum": intentNames()},
			"service_hint": map[string]any{"type": "STRING"},
			"day_hint":     map[string]any{"type": "STRING"},
			"confidence":   map[string]any{"type": "NUMBER"},
		},
		"required":         []string{"intent", "service_hint", "day_hint", "confidence"},
		"propertyOrdering": []string{"intent", "service_hint", "day_hint", "confidence"},
	}
}

// intentNames es el enum del esquema, derivado de la misma lista que valida Go:
// así el esquema y la validación no pueden desalinearse.
func intentNames() []string {
	names := make([]string, 0, len(allowedIntents))
	for intent := range allowedIntents {
		names = append(names, string(intent))
	}
	sort.Strings(names)
	return names
}

/*
 * Features controla qué partes de la petición se envían.
 *
 * En producción se usan todas (DefaultFeatures). Existen por separado para
 * poder aislar, capa por capa y contra la API real, cuál es la que rompe: es
 * exactamente el tipo de fallo que no se reproduce con un servidor de pruebas.
 */
type Features struct {
	SystemInstruction bool
	Sampling          bool // temperature y maxOutputTokens
	JSONMimeType      bool
	ResponseSchema    bool

	// ThinkingLevel es el nivel de razonamiento del modelo. Vacío = no se manda
	// el campo, que es la vía para descartarlo si la API lo rechaza.
	ThinkingLevel string

	// MaxOutputTokens es el techo de la respuesta. En los modelos que razonan,
	// los tokens de pensamiento cuentan aquí: un techo demasiado bajo devuelve
	// MAX_TOKENS sin texto.
	MaxOutputTokens int
}

// DefaultFeatures es la petición completa de producción.
func DefaultFeatures() Features {
	return Features{
		SystemInstruction: true,
		Sampling:          true,
		JSONMimeType:      true,
		ResponseSchema:    true,
		ThinkingLevel:     DefaultThinkingLevel,
		MaxOutputTokens:   defaultMaxOutputTokens,
	}
}

/*
 * ProviderResult es lo que devolvió el proveedor, antes de validarlo.
 *
 * Existe para poder diagnosticar por capas: en una petición sin schema ni
 * instrucciones, que el modelo conteste texto libre es un éxito de transporte,
 * no un fallo. Mezclar "la API respondió" con "la respuesta cumple el contrato"
 * es lo que hacía imposible aislar el problema.
 *
 * No es una Interpretation y no puede convertirse en una sin pasar por
 * ParseInterpretation, así que el camino de producción no puede saltársela.
 */
type ProviderResult struct {
	StatusCode   int
	Text         string
	FinishReason string
	Usage        Usage
}

/*
 * Interpret clasifica un mensaje con la petición completa.
 *
 * temperature 0: esto es una clasificación, no una redacción; se quiere la
 * misma salida para la misma frase. El contexto que llega manda: quien llama le
 * pone el timeout.
 */
func (g *GeminiInterpreter) Interpret(ctx context.Context, text string) (Interpretation, error) {
	return g.InterpretWith(ctx, text, g.features)
}

// InterpretWith permite enviar una petición recortada. Solo para diagnóstico:
// el bot siempre usa Interpret.
func (g *GeminiInterpreter) InterpretWith(ctx context.Context, text string, features Features) (Interpretation, error) {
	if strings.TrimSpace(text) == "" {
		return Interpretation{Intent: IntentUnknown}, nil
	}

	result, err := g.Probe(ctx, text, features)
	if err != nil {
		return Interpretation{}, err
	}

	if strings.TrimSpace(result.Text) == "" {
		// Sin texto y con el techo agotado: el modelo gastó el presupuesto
		// pensando. Se nombra aparte porque se arregla subiendo
		// maxOutputTokens o bajando el nivel de razonamiento, no el parseo.
		if result.FinishReason == "MAX_TOKENS" {
			return Interpretation{}, fmt.Errorf(
				"%w: el modelo agotó maxOutputTokens sin devolver texto (finishReason=MAX_TOKENS)",
				ErrInvalidInterpretation)
		}
		return Interpretation{}, fmt.Errorf(
			"%w: la respuesta no trae texto (finishReason=%s)",
			ErrInvalidInterpretation, result.FinishReason)
	}

	interpretation, err := ParseInterpretation(result.Text)
	if err != nil {
		return Interpretation{}, err
	}
	interpretation.Usage = result.Usage

	return interpretation, nil
}

/*
 * Probe hace la llamada y devuelve la respuesta sin validarla.
 *
 * Es la costura del diagnóstico y solo la usa cmd/ai-test. Devuelve un
 * ProviderResult, no una Interpretation: por construcción no sirve para
 * contestar a un cliente.
 *
 * Un error aquí es un error de transporte o de la API (incluido un no-2xx).
 * Que el texto no cumpla el contrato no es asunto de esta función.
 */
func (g *GeminiInterpreter) Probe(ctx context.Context, text string, features Features) (ProviderResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return ProviderResult{}, nil
	}
	if len(text) > maxUserTextLen {
		text = text[:maxUserTextLen]
	}

	body, err := json.Marshal(g.requestBody(text, features))
	if err != nil {
		return ProviderResult{}, fmt.Errorf("ai: no se pudo componer la petición: %w", err)
	}

	endpoint := fmt.Sprintf("%s/models/%s:generateContent", g.baseURL, url.PathEscape(g.model))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return ProviderResult{}, fmt.Errorf("ai: no se pudo crear la petición: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	// La clave va en cabecera, no en la query: así no acaba en logs de proxies
	// ni en la URL.
	req.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.client.Do(req)
	if err != nil {
		return ProviderResult{}, fmt.Errorf("ai: la petición falló: %w", err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return ProviderResult{}, fmt.Errorf("ai: respuesta ilegible: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return ProviderResult{StatusCode: resp.StatusCode}, &APIError{
			StatusCode: resp.StatusCode,
			Message:    sanitizeProviderMessage(payload),
		}
	}

	result, err := decodeResponse(payload)
	if err != nil {
		return ProviderResult{StatusCode: resp.StatusCode}, err
	}
	result.StatusCode = resp.StatusCode

	return result, nil
}

/*
 * requestBody arma el cuerpo según las capas pedidas.
 *
 * thinkingConfig va dentro de generationConfig. En los modelos 3.x el nivel se
 * expresa con thinkingLevel, no con thinkingBudget: para clasificar una frase
 * el razonamiento profundo solo añade latencia y tokens.
 */
func (g *GeminiInterpreter) requestBody(text string, features Features) map[string]any {
	generation := map[string]any{}

	if features.Sampling {
		generation["temperature"] = 0
		maxTokens := features.MaxOutputTokens
		if maxTokens <= 0 {
			maxTokens = defaultMaxOutputTokens
		}
		generation["maxOutputTokens"] = maxTokens
	}
	if features.JSONMimeType {
		generation["responseMimeType"] = "application/json"
	}
	if features.ResponseSchema {
		generation["responseSchema"] = responseSchema()
	}
	if features.ThinkingLevel != "" {
		generation["thinkingConfig"] = map[string]any{
			"thinkingLevel": features.ThinkingLevel,
		}
	}

	body := map[string]any{
		"contents": []map[string]any{
			{"role": "user", "parts": []map[string]any{{"text": text}}},
		},
	}
	if features.SystemInstruction {
		body["systemInstruction"] = map[string]any{
			"parts": []map[string]any{{"text": SystemPrompt}},
		}
	}
	if len(generation) > 0 {
		body["generationConfig"] = generation
	}

	return body
}

/*
 * decodeResponse extrae del cuerpo el primer texto, el motivo de parada y el
 * consumo de tokens.
 *
 * Que no haya texto no es un error aquí: es un dato (text_received=false) que
 * el diagnóstico necesita ver junto al finishReason.
 */
func decodeResponse(payload []byte) (ProviderResult, error) {
	var decoded struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
		UsageMetadata struct {
			PromptTokenCount     int `json:"promptTokenCount"`
			CandidatesTokenCount int `json:"candidatesTokenCount"`
			TotalTokenCount      int `json:"totalTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return ProviderResult{}, fmt.Errorf("ai: respuesta de la API ilegible: %w", err)
	}

	result := ProviderResult{
		Usage: Usage{
			InputTokens:  decoded.UsageMetadata.PromptTokenCount,
			OutputTokens: decoded.UsageMetadata.CandidatesTokenCount,
			TotalTokens:  decoded.UsageMetadata.TotalTokenCount,
		},
	}

	for _, candidate := range decoded.Candidates {
		if result.FinishReason == "" {
			result.FinishReason = candidate.FinishReason
		}
		for _, part := range candidate.Content.Parts {
			if strings.TrimSpace(part.Text) != "" {
				result.Text = part.Text
				return result, nil
			}
		}
	}

	return result, nil
}
