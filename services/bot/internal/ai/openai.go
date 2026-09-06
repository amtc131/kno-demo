/*
 * Cliente de la API de OpenAI.
 *
 * Segundo proveedor del intérprete, al lado de Gemini y con el mismo trato: la
 * costura es Interpreter, así que elegir uno u otro es configuración y nada más.
 * Ni conversation ni el handler saben cuál está detrás.
 *
 * net/http contra /v1/responses, sin SDK, por lo mismo que en gemini.go: la
 * petición son cuatro campos y una cabecera.
 *
 * Este tipo solo transporta. Quien decide si la respuesta es aceptable sigue
 * siendo ParseInterpretation, aunque el modelo la haya generado contra un
 * esquema estricto: el proveedor cambia, la frontera de confianza no.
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
	"strings"
	"time"
)

const (
	openAIBaseURL = "https://api.openai.com/v1"

	/*
	 * DefaultOpenAIModel es el modelo por defecto de este proveedor.
	 *
	 * El más pequeño de la familia, por el mismo criterio que llevó a
	 * flash-lite en Gemini: clasificar una frase corta contra un enum cerrado
	 * pide latencia baja, no capacidad de razonamiento.
	 */
	DefaultOpenAIModel = "gpt-5-nano"

	/*
	 * DefaultReasoningEffort mantiene el razonamiento al mínimo.
	 *
	 * Equivalente a DefaultThinkingLevel en Gemini: para elegir una etiqueta de
	 * una lista de ocho, pensar más solo añade segundos y tokens de salida que
	 * además cuentan contra max_output_tokens.
	 */
	DefaultReasoningEffort = "minimal"
)

// OpenAIConfig son los datos que necesita el cliente.
type OpenAIConfig struct {
	APIKey  string
	Model   string
	Timeout time.Duration

	// ReasoningEffort sobrescribe el esfuerzo de razonamiento. Vacío usa
	// DefaultReasoningEffort; "none" no manda el campo.
	ReasoningEffort string

	// BaseURL permite apuntar a un servidor de pruebas. Vacío en producción.
	BaseURL string
}

// OpenAIInterpreter implementa Interpreter contra la API de OpenAI.
type OpenAIInterpreter struct {
	apiKey    string
	model     string
	baseURL   string
	reasoning string
	client    *http.Client
}

var _ Interpreter = (*OpenAIInterpreter)(nil)

// ErrMissingOpenAIKey impide construir un intérprete que fallaría en cada
// mensaje. Es el equivalente de ErrMissingAPIKey para este proveedor.
var ErrMissingOpenAIKey = errors.New("ai: falta OPENAI_API_KEY")

func NewOpenAIInterpreter(cfg OpenAIConfig) (*OpenAIInterpreter, error) {
	if cfg.APIKey == "" {
		return nil, ErrMissingOpenAIKey
	}
	if cfg.Timeout <= 0 {
		return nil, fmt.Errorf("ai: el timeout debe ser mayor que cero, es %s", cfg.Timeout)
	}
	if cfg.Model == "" {
		cfg.Model = DefaultOpenAIModel
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = openAIBaseURL
	}

	reasoning := DefaultReasoningEffort
	if cfg.ReasoningEffort != "" {
		// "none" es la vía explícita para no mandar el campo, por si la API lo
		// rechazara en algún modelo.
		if cfg.ReasoningEffort == "none" {
			reasoning = ""
		} else {
			reasoning = cfg.ReasoningEffort
		}
	}

	return &OpenAIInterpreter{
		apiKey:    cfg.APIKey,
		model:     cfg.Model,
		baseURL:   strings.TrimSuffix(cfg.BaseURL, "/"),
		reasoning: reasoning,
		// El timeout del cliente es una red de seguridad: el contexto que pasa
		// quien llama es la autoridad, y por eso se le da margen.
		client: &http.Client{Timeout: cfg.Timeout + clientTimeoutMargin},
	}, nil
}

// Name identifica al intérprete en el log. Lleva el modelo, nunca la clave.
func (o *OpenAIInterpreter) Name() string { return "openai" }

// Model es el identificador del modelo, para el log.
func (o *OpenAIInterpreter) Model() string { return o.model }

/*
 * openAISchema es el contrato que se le impone al modelo.
 *
 * Las mismas cuatro propiedades que el esquema de Gemini y el mismo enum, que
 * sale de allowedIntents: si un día se añade una intención, los dos proveedores
 * y la validación cambian a la vez o no cambia ninguno.
 *
 * En JSON Schema los tipos van en minúscula, y strict exige que estén todas las
 * propiedades en required y additionalProperties en false.
 */
func openAISchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"intent":       map[string]any{"type": "string", "enum": intentNames()},
			"service_hint": map[string]any{"type": "string"},
			"day_hint":     map[string]any{"type": "string"},
			"confidence":   map[string]any{"type": "number"},
		},
		"required":             []string{"intent", "service_hint", "day_hint", "confidence"},
		"additionalProperties": false,
	}
}

/*
 * Interpret clasifica un mensaje.
 *
 * Mismo contrato que el de Gemini, error por error: un no-2xx sale como
 * APIError —y por tanto el reintento de Retrying decide igual con 429 y 503—, y
 * una respuesta que no cumple el contrato sale como ErrInvalidInterpretation.
 * Los decoradores no distinguen de qué proveedor vienen.
 */
func (o *OpenAIInterpreter) Interpret(ctx context.Context, text string) (Interpretation, error) {
	if strings.TrimSpace(text) == "" {
		return Interpretation{Intent: IntentUnknown}, nil
	}

	result, err := o.probe(ctx, text)
	if err != nil {
		return Interpretation{}, err
	}

	if strings.TrimSpace(result.Text) == "" {
		/*
		 * Sin texto y con el techo agotado: el modelo gastó el presupuesto
		 * razonando. Se nombra aparte porque se arregla subiendo
		 * max_output_tokens o bajando el esfuerzo, no el parseo.
		 */
		if result.FinishReason == "max_output_tokens" {
			return Interpretation{}, fmt.Errorf(
				"%w: el modelo agotó max_output_tokens sin devolver texto",
				ErrInvalidInterpretation)
		}
		return Interpretation{}, fmt.Errorf(
			"%w: la respuesta no trae texto (status=%s)",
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
 * probe hace la llamada y devuelve la respuesta sin validarla.
 *
 * Un error aquí es de transporte o de la API (incluido un no-2xx). Que el texto
 * no cumpla el contrato no es asunto de esta función.
 */
func (o *OpenAIInterpreter) probe(ctx context.Context, text string) (ProviderResult, error) {
	text = strings.TrimSpace(text)
	if len(text) > maxUserTextLen {
		text = text[:maxUserTextLen]
	}

	body, err := json.Marshal(o.requestBody(text))
	if err != nil {
		return ProviderResult{}, fmt.Errorf("ai: no se pudo componer la petición: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/responses",
		bytes.NewReader(body))
	if err != nil {
		return ProviderResult{}, fmt.Errorf("ai: no se pudo crear la petición: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	// La clave va en cabecera y nunca en la URL: así no acaba en el log de un
	// proxy ni en una traza de red.
	req.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.client.Do(req)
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
			// El mismo saneado que Gemini: el cuerpo de error de OpenAI tiene la
			// forma {"error":{"message":…}}, así que no hace falta otro.
			Message: sanitizeProviderMessage(payload),
		}
	}

	result, err := decodeOpenAIResponse(payload)
	if err != nil {
		return ProviderResult{StatusCode: resp.StatusCode}, err
	}
	result.StatusCode = resp.StatusCode

	return result, nil
}

/*
 * requestBody arma el cuerpo para /v1/responses.
 *
 * Dos diferencias con Gemini, y las dos son de la API, no de criterio:
 *
 *  - no se manda temperature. Los modelos de razonamiento la rechazan, y el
 *    determinismo que aquí importa lo da el esquema estricto: la salida es un
 *    enum de ocho valores y tres campos acotados, no una redacción.
 *  - las instrucciones van en su propio campo (instructions) en vez de en un
 *    bloque de sistema dentro del contenido.
 *
 * El prompt es el mismo SystemPrompt: no lleva catálogo, precios, horarios ni
 * URLs, igual que en el otro proveedor.
 */
func (o *OpenAIInterpreter) requestBody(text string) map[string]any {
	body := map[string]any{
		"model":             o.model,
		"instructions":      SystemPrompt,
		"input":             text,
		"max_output_tokens": defaultMaxOutputTokens,
		"text": map[string]any{
			"format": map[string]any{
				"type":   "json_schema",
				"name":   "interpretation",
				"strict": true,
				"schema": openAISchema(),
			},
		},
	}
	if o.reasoning != "" {
		body["reasoning"] = map[string]any{"effort": o.reasoning}
	}
	return body
}

/*
 * decodeOpenAIResponse saca el texto, el motivo de parada y el consumo.
 *
 * La salida es una lista de items y no todos traen texto: los de razonamiento
 * van en la misma lista y vienen sin contenido. Se recorre buscando el primer
 * output_text con algo dentro, igual que se hace con los candidates de Gemini.
 *
 * Que no haya texto no es un error aquí: es un dato que Interpret interpreta
 * junto al motivo.
 */
func decodeOpenAIResponse(payload []byte) (ProviderResult, error) {
	var decoded struct {
		Status string `json:"status"`
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		IncompleteDetails struct {
			Reason string `json:"reason"`
		} `json:"incomplete_details"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
			TotalTokens  int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return ProviderResult{}, fmt.Errorf("ai: respuesta de la API ilegible: %w", err)
	}

	result := ProviderResult{
		Usage: Usage{
			InputTokens:  decoded.Usage.InputTokens,
			OutputTokens: decoded.Usage.OutputTokens,
			TotalTokens:  decoded.Usage.TotalTokens,
		},
	}

	// El motivo útil es por qué se cortó; si terminó bien, el estado.
	result.FinishReason = decoded.Status
	if decoded.IncompleteDetails.Reason != "" {
		result.FinishReason = decoded.IncompleteDetails.Reason
	}

	for _, item := range decoded.Output {
		for _, content := range item.Content {
			if content.Type != "output_text" {
				continue
			}
			if strings.TrimSpace(content.Text) != "" {
				result.Text = content.Text
				return result, nil
			}
		}
	}

	return result, nil
}
