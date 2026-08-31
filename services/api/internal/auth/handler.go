package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/amtc131/kno-demo/services/api/internal/httpx"
)

// SessionCookieName es la cookie de sesión: HttpOnly, ilegible desde JavaScript.
const SessionCookieName = "kno_session"

// maxBodyBytes: un login no necesita más que esto.
const maxBodyBytes = 4 << 10

// CookieOptions son los ajustes de cookie que dependen del entorno.
type CookieOptions struct {
	// Secure exige HTTPS. Falso en desarrollo (http://localhost), verdadero en
	// producción; se controla por variable de entorno.
	Secure bool
	// TTL debe coincidir con la vigencia de la sesión en la base.
	TTL time.Duration
}

// RateLimits agrupa los limitadores del login.
type RateLimits struct {
	// ByIP frena a quien prueba muchas cuentas desde la misma dirección.
	ByIP *RateLimiter
	// ByEmail frena la fuerza bruta contra una cuenta concreta, aunque el
	// atacante reparta los intentos entre muchas IPs.
	ByEmail *RateLimiter
	// TrustedProxies dice cuántos proxies de confianza hay delante. Ver
	// httpx.ClientIP.
	TrustedProxies int
}

type Handler struct {
	service *Service
	cookie  CookieOptions
	limits  RateLimits
	logger  *slog.Logger
}

func NewHandler(
	service *Service,
	cookie CookieOptions,
	limits RateLimits,
	logger *slog.Logger,
) *Handler {
	return &Handler{service: service, cookie: cookie, limits: limits, logger: logger}
}

// Register engancha las rutas.
//
// Login no lleva CSRF: todavía no hay sesión con la que comparar, y es
// precisamente la petición que la crea. Logout sí, porque cambia estado con una
// sesión ya abierta.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.Handle("POST /api/v1/auth/logout",
		h.service.RequireAuth(h.logger, RequireCSRF(http.HandlerFunc(h.logout))))
	mux.Handle("GET /api/v1/me", h.service.RequireAuth(h.logger, http.HandlerFunc(h.me)))
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UserResponse es lo único que se expone de una cuenta. `password_hash` no
// aparece aquí, y por eso no puede escaparse en ninguna respuesta.
type UserResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type BusinessResponse struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// SessionResponse es el cuerpo de login y de /me.
type SessionResponse struct {
	User       UserResponse       `json:"user"`
	Businesses []BusinessResponse `json:"businesses"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "el cuerpo debe ser JSON válido")
		return
	}

	ip := httpx.ClientIP(r, h.limits.TrustedProxies)
	email := NormalizeEmail(req.Email)

	/*
	 * Se comprueban los dos límites ANTES de tocar la base o de derivar ningún
	 * hash. La respuesta es idéntica se haya agotado el cupo de la IP o el del
	 * email: si difirieran, un 429 solo para emails registrados serviría para
	 * enumerarlos.
	 */
	if !h.limits.ByIP.Allowed(ip) || !h.limits.ByEmail.Allowed(email) {
		tooManyRequests(w)
		return
	}

	credentials, user, err := h.service.Login(r.Context(), req.Email, req.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		h.limits.ByIP.Fail(ip)
		h.limits.ByEmail.Fail(email)
		// Mismo mensaje para email desconocido, contraseña incorrecta y cuenta
		// desactivada: el login no debe servir para averiguar qué emails existen.
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials",
			"email o contraseña incorrectos")
		return
	}
	if err != nil {
		// Nunca se registra el email ni la contraseña.
		h.logger.Error("fallo al iniciar sesión", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudo iniciar sesión")
		return
	}

	// Acertar limpia el contador de la cuenta: quien se equivoca un par de
	// veces y luego entra no arrastra el bloqueo. El de la IP no se limpia, para
	// que tener una cuenta válida no sirva de llave maestra.
	h.limits.ByEmail.Reset(email)

	http.SetCookie(w, h.sessionCookie(credentials.SessionToken, h.cookie.TTL))
	http.SetCookie(w, h.csrfCookie(credentials.CSRFToken, h.cookie.TTL))

	response, err := h.sessionResponse(r, user)
	if err != nil {
		h.logger.Error("fallo al cargar las membresías", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudieron cargar los negocios")
		return
	}

	httpx.JSON(w, http.StatusOK, response)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	// RequireAuth ya validó la cookie, así que aquí siempre hay una.
	if cookie, err := r.Cookie(SessionCookieName); err == nil {
		if err := h.service.Logout(r.Context(), cookie.Value); err != nil {
			h.logger.Error("fallo al cerrar la sesión", slog.String("error", err.Error()))
			httpx.Error(w, http.StatusInternalServerError, "internal_error",
				"no se pudo cerrar la sesión")
			return
		}
	}

	http.SetCookie(w, h.sessionCookie("", -time.Hour))
	http.SetCookie(w, h.csrfCookie("", -time.Hour))
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		// No debería ocurrir: el middleware ya lo garantiza.
		unauthorized(w)
		return
	}

	response, err := h.sessionResponse(r, user)
	if err != nil {
		h.logger.Error("fallo al cargar las membresías", slog.String("error", err.Error()))
		httpx.Error(w, http.StatusInternalServerError, "internal_error",
			"no se pudieron cargar los negocios")
		return
	}

	httpx.JSON(w, http.StatusOK, response)
}

// sessionResponse arma el cuerpo con el usuario y solo SUS negocios.
func (h *Handler) sessionResponse(r *http.Request, user User) (SessionResponse, error) {
	memberships, err := h.service.Memberships(r.Context(), user.ID)
	if err != nil {
		return SessionResponse{}, err
	}

	businesses := make([]BusinessResponse, 0, len(memberships))
	for _, m := range memberships {
		businesses = append(businesses, BusinessResponse{
			ID:   m.BusinessID,
			Slug: m.BusinessSlug,
			Name: m.BusinessName,
			Role: m.Role,
		})
	}

	return SessionResponse{
		User:       UserResponse{ID: user.ID, Email: user.Email},
		Businesses: businesses,
	}, nil
}

func (h *Handler) sessionCookie(value string, maxAge time.Duration) *http.Cookie {
	return &http.Cookie{
		Name:  SessionCookieName,
		Value: value,
		Path:  "/",
		// El token de sesión no debe ser legible desde JavaScript: el frontend
		// nunca lo ve ni lo guarda.
		HttpOnly: true,
		// Lax como capa añadida, no como única defensa: la protección real
		// contra CSRF es la cabecera X-CSRF-Token.
		SameSite: http.SameSiteLaxMode,
		Secure:   h.cookie.Secure,
		MaxAge:   int(maxAge.Seconds()),
	}
}

// csrfCookie SÍ es legible por JavaScript: el cliente tiene que leerla para
// devolver su valor en la cabecera. No da acceso por sí sola, porque sin la
// cookie de sesión no autentica nada.
func (h *Handler) csrfCookie(value string, maxAge time.Duration) *http.Cookie {
	return &http.Cookie{
		Name:     CSRFCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: false,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.cookie.Secure,
		MaxAge:   int(maxAge.Seconds()),
	}
}

func tooManyRequests(w http.ResponseWriter) {
	httpx.Error(w, http.StatusTooManyRequests, "too_many_attempts",
		"demasiados intentos, inténtalo de nuevo más tarde")
}
