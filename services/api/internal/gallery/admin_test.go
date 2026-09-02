package gallery

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/amtc131/kno-demo/services/api/internal/auth"
	"github.com/amtc131/kno-demo/services/api/internal/business"
)

const (
	ownerEmail    = "dueno@yin-barber.mx"
	otherEmail    = "otro@salon-maria.mx"
	testPassword  = "una-contrasena-larga"
	yinImageID    = "img-yin"
	mariaImageID  = "img-maria"
	yinBusinessID = "yin-barber"
)

type adminFixture struct {
	mux      *http.ServeMux
	repo     *MemoryRepository
	authRepo *auth.MemoryRepository
	authSvc  *auth.Service
	// admin queda a mano para que los tests de subida le enchufen un cliente de
	// imágenes falso con WithUploads; ver upload_test.go.
	admin *AdminHandler
}

func newAdminFixture(t *testing.T) adminFixture {
	t.Helper()

	authRepo := auth.NewMemoryRepository()
	// bcrypt.MinCost mantiene los tests rápidos.
	authSvc := auth.NewService(authRepo, time.Hour, bcrypt.MinCost)
	ctx := context.Background()

	for _, c := range []struct{ email, business string }{
		{ownerEmail, yinBusinessID},
		{otherEmail, "salon-maria"},
	} {
		user, err := authSvc.Register(ctx, c.email, testPassword)
		if err != nil {
			t.Fatalf("Register(%s): %v", c.email, err)
		}
		if err := authSvc.GrantOwnership(ctx, c.business, user.ID); err != nil {
			t.Fatalf("GrantOwnership(%s): %v", c.email, err)
		}
	}

	repo := NewMemoryRepository()
	// La imagen de cada negocio: imita la clave foránea compuesta del esquema.
	repo.KnownImages = map[string]bool{
		yinBusinessID + "/" + yinImageID: true,
		"salon-maria/" + mariaImageID:    true,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	admin := NewAdminHandler(repo, authSvc, imageBase, logger)
	admin.Register(mux)
	// El endpoint público se monta también para comprobar que publicar y
	// despublicar se refleja en él.
	NewHandler(repo, business.NewMemoryRepository(business.Seed()), imageBase, logger).Register(mux)

	return adminFixture{mux: mux, repo: repo, authRepo: authRepo, authSvc: authSvc, admin: admin}
}

// session abre sesión y devuelve las dos cookies que emite el login.
type session struct {
	cookie *http.Cookie
	csrf   string
}

func (f adminFixture) login(t *testing.T, email string) session {
	t.Helper()

	credentials, user, err := f.authSvc.Login(context.Background(), email, testPassword)
	if err != nil {
		t.Fatalf("Login(%s): %v", email, err)
	}
	_ = user

	return session{
		cookie: &http.Cookie{Name: auth.SessionCookieName, Value: credentials.SessionToken},
		csrf:   credentials.CSRFToken,
	}
}

// request lanza una petición administrativa. `s` nil = sin sesión;
// `withCSRF` false = sin la cabecera.
func (f adminFixture) request(
	t *testing.T,
	method, path, body string,
	s *session,
	withCSRF bool,
) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if s != nil {
		req.AddCookie(s.cookie)
		if withCSRF {
			req.Header.Set(auth.CSRFHeaderName, s.csrf)
		}
	}

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func adminPath(businessID string, suffix ...string) string {
	path := "/api/v1/admin/businesses/" + businessID + "/gallery"
	if len(suffix) > 0 {
		path += "/" + suffix[0]
	}
	return path
}

func decodeAdminItem(t *testing.T, rec *httptest.ResponseRecorder) AdminItemResponse {
	t.Helper()
	var item AdminItemResponse
	if err := json.NewDecoder(rec.Body).Decode(&item); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return item
}

func decodeAdminList(t *testing.T, rec *httptest.ResponseRecorder) adminListResponse {
	t.Helper()
	var list adminListResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return list
}

// createItem crea un elemento y devuelve su id.
func (f adminFixture) createItem(t *testing.T, s session, published bool) string {
	t.Helper()

	body := `{"imageId":"` + yinImageID + `","title":"Trabajo reciente","altText":"alt",` +
		`"position":1,"published":` + boolJSON(published) + `}`

	rec := f.request(t, http.MethodPost, adminPath(yinBusinessID), body, &s, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create devolvió %d: %s", rec.Code, rec.Body.String())
	}
	return decodeAdminItem(t, rec).ID
}

func boolJSON(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

/* ————————————————— Listado administrativo ————————————————— */

func TestAdminListIncluyeBorradores(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	publicado := f.createItem(t, s, true)
	borrador := f.createItem(t, s, false)

	list := decodeAdminList(t, f.request(t, http.MethodGet, adminPath(yinBusinessID), "", &s, false))
	if len(list.Items) != 2 {
		t.Fatalf("len = %d, se esperaban 2: %+v", len(list.Items), list.Items)
	}

	seen := map[string]bool{}
	for _, item := range list.Items {
		seen[item.ID] = true
		if item.ImageID != yinImageID {
			t.Errorf("imageId inesperado: %+v", item)
		}
	}
	if !seen[publicado] || !seen[borrador] {
		t.Errorf("faltan elementos en el listado: %+v", list.Items)
	}
}

func TestAdminListSinAutenticacion(t *testing.T) {
	f := newAdminFixture(t)

	rec := f.request(t, http.MethodGet, adminPath(yinBusinessID), "", nil, false)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, se esperaba 401", rec.Code)
	}
}

// Autenticado pero sin membresía del negocio de la URL.
func TestAdminListDeOtroNegocio(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, otherEmail)

	rec := f.request(t, http.MethodGet, adminPath(yinBusinessID), "", &s, false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

// Un negocio inexistente responde igual que uno ajeno: distinguirlos permitiría
// averiguar qué negocios hay dados de alta.
func TestAdminListDeNegocioInexistente(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	rec := f.request(t, http.MethodGet, adminPath("negocio-fantasma"), "", &s, false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

/* ————————————————— Crear ————————————————— */

func TestAdminCreateCorrecto(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	body := `{"imageId":"` + yinImageID + `","title":"Fade clásico","altText":"corte","position":2,"published":true}`
	rec := f.request(t, http.MethodPost, adminPath(yinBusinessID), body, &s, true)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, se esperaba 201: %s", rec.Code, rec.Body.String())
	}

	item := decodeAdminItem(t, rec)
	if item.ID == "" || item.Title != "Fade clásico" || item.Position != 2 || !item.Published {
		t.Errorf("elemento inesperado: %+v", item)
	}
	if item.ImageURL == "" || !strings.Contains(item.ImageURL, imageBase) {
		t.Errorf("imageUrl inesperada: %q", item.ImageURL)
	}
}

func TestAdminCreateSinCSRF(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	body := `{"imageId":"` + yinImageID + `","title":"Fade clásico"}`
	rec := f.request(t, http.MethodPost, adminPath(yinBusinessID), body, &s, false)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

// La imagen de otro negocio no puede publicarse aquí: lo impide la clave
// foránea compuesta.
func TestAdminCreateConImagenDeOtroNegocio(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	body := `{"imageId":"` + mariaImageID + `","title":"Ajena"}`
	rec := f.request(t, http.MethodPost, adminPath(yinBusinessID), body, &s, true)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "unknown_image") {
		t.Errorf("cuerpo inesperado: %s", rec.Body.String())
	}
}

func TestAdminCreateEnNegocioAjeno(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, otherEmail)

	body := `{"imageId":"` + yinImageID + `","title":"Intruso"}`
	rec := f.request(t, http.MethodPost, adminPath(yinBusinessID), body, &s, true)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

func TestAdminCreateValidaElCuerpo(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	casos := map[string]string{
		"sin imageId":     `{"title":"Sin imagen"}`,
		"sin title":       `{"imageId":"` + yinImageID + `"}`,
		"title en blanco": `{"imageId":"` + yinImageID + `","title":"   "}`,
		"position < 0":    `{"imageId":"` + yinImageID + `","title":"x","position":-1}`,
		"campo ajeno":     `{"imageId":"` + yinImageID + `","title":"x","businessId":"otro"}`,
		"json inválido":   `no soy json`,
	}

	for nombre, body := range casos {
		rec := f.request(t, http.MethodPost, adminPath(yinBusinessID), body, &s, true)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, se esperaba 400 (%s)", nombre, rec.Code, rec.Body.String())
		}
	}
}

/* ————————————————— Actualizar ————————————————— */

func TestAdminPatchTitulo(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	rec := f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{"title":"Nuevo título"}`, &s, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200: %s", rec.Code, rec.Body.String())
	}

	item := decodeAdminItem(t, rec)
	if item.Title != "Nuevo título" {
		t.Errorf("title = %q", item.Title)
	}
	// Lo no enviado no se toca.
	if item.Position != 1 || !item.Published {
		t.Errorf("un campo no enviado cambió: %+v", item)
	}
}

// position:0 es un valor legítimo, no "no enviado".
func TestAdminPatchPositionCero(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	item := decodeAdminItem(t,
		f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{"position":0}`, &s, true))

	if item.Position != 0 {
		t.Errorf("position = %d, se esperaba 0", item.Position)
	}
	if item.Title != "Trabajo reciente" {
		t.Errorf("el título cambió sin haberse enviado: %q", item.Title)
	}
}

// published:false tampoco debe confundirse con "no enviado".
func TestAdminPatchPublishedFalse(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	item := decodeAdminItem(t,
		f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{"published":false}`, &s, true))

	if item.Published {
		t.Error("published debería haber pasado a false")
	}
}

func TestAdminPatchVariosCampos(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, false)

	body := `{"title":"Otro","altText":"","position":5,"published":true}`
	item := decodeAdminItem(t, f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), body, &s, true))

	if item.Title != "Otro" || item.AltText != "" || item.Position != 5 || !item.Published {
		t.Errorf("elemento inesperado: %+v", item)
	}
}

func TestAdminPatchSinCSRF(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	rec := f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{"title":"x"}`, &s, false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
}

// Un elemento de otro negocio no es editable: para ese usuario no existe.
func TestAdminPatchRecursoAjeno(t *testing.T) {
	f := newAdminFixture(t)
	dueno := f.login(t, ownerEmail)
	id := f.createItem(t, dueno, true)

	otro := f.login(t, otherEmail)

	// Desde el negocio propio del otro usuario: el id no está ahí → 404.
	rec := f.request(t, http.MethodPatch, adminPath("salon-maria", id), `{"title":"secuestrado"}`, &otro, true)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, se esperaba 404", rec.Code)
	}

	// Apuntando al negocio ajeno: ni siquiera pasa la autorización.
	rec = f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{"title":"secuestrado"}`, &otro, true)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, se esperaba 403", rec.Code)
	}

	// Y el título sigue intacto.
	item, err := f.repo.ByID(context.Background(), yinBusinessID, id)
	if err != nil {
		t.Fatalf("ByID: %v", err)
	}
	if item.Title != "Trabajo reciente" {
		t.Errorf("el elemento se modificó: %q", item.Title)
	}
}

func TestAdminPatchSinCamposEditables(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	rec := f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{}`, &s, true)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, se esperaba 400", rec.Code)
	}
}

// imageId, businessId y galleryItemId no son editables: llegan como campo
// desconocido y el cuerpo se rechaza.
func TestAdminPatchNoPermiteCambiarIdentificadores(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	for _, body := range []string{
		`{"imageId":"` + mariaImageID + `"}`,
		`{"businessId":"salon-maria"}`,
		`{"galleryItemId":"otro"}`,
	} {
		rec := f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), body, &s, true)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, se esperaba 400", body, rec.Code)
		}
	}

	item, _ := f.repo.ByID(context.Background(), yinBusinessID, id)
	if item.ImageID != yinImageID {
		t.Errorf("imageId cambió: %q", item.ImageID)
	}
}

func TestAdminPatchInexistente(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	rec := f.request(t, http.MethodPatch, adminPath(yinBusinessID, "gal-no-existe"), `{"title":"x"}`, &s, true)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, se esperaba 404", rec.Code)
	}
}

/* ————————————————— Eliminar ————————————————— */

func TestAdminDeleteCorrecto(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	rec := f.request(t, http.MethodDelete, adminPath(yinBusinessID, id), "", &s, true)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, se esperaba 204: %s", rec.Code, rec.Body.String())
	}

	// Desapareció de gallery_items...
	if _, err := f.repo.ByID(context.Background(), yinBusinessID, id); err == nil {
		t.Error("el elemento seguía existiendo")
	}
	// ...pero la imagen sigue disponible para volver a usarse.
	if !f.repo.KnownImages[yinBusinessID+"/"+yinImageID] {
		t.Error("la imagen no debe borrarse al quitar el elemento de la galería")
	}
	nuevo := f.createItem(t, s, true)
	if nuevo == "" {
		t.Error("la imagen debería seguir siendo utilizable")
	}
}

func TestAdminDeleteSinCSRF(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)
	id := f.createItem(t, s, true)

	rec := f.request(t, http.MethodDelete, adminPath(yinBusinessID, id), "", &s, false)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, se esperaba 403", rec.Code)
	}
	if _, err := f.repo.ByID(context.Background(), yinBusinessID, id); err != nil {
		t.Error("el elemento no debía eliminarse")
	}
}

func TestAdminDeleteRecursoAjeno(t *testing.T) {
	f := newAdminFixture(t)
	dueno := f.login(t, ownerEmail)
	id := f.createItem(t, dueno, true)

	otro := f.login(t, otherEmail)

	if rec := f.request(t, http.MethodDelete, adminPath(yinBusinessID, id), "", &otro, true); rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, se esperaba 403", rec.Code)
	}
	if rec := f.request(t, http.MethodDelete, adminPath("salon-maria", id), "", &otro, true); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, se esperaba 404", rec.Code)
	}

	if _, err := f.repo.ByID(context.Background(), yinBusinessID, id); err != nil {
		t.Error("el elemento ajeno fue eliminado")
	}
}

func TestAdminDeleteInexistente(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	rec := f.request(t, http.MethodDelete, adminPath(yinBusinessID, "gal-no-existe"), "", &s, true)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, se esperaba 404", rec.Code)
	}
}

/* ————————————————— Efecto en la vista pública ————————————————— */

// publicItems consulta el endpoint público, que no lleva sesión.
func (f adminFixture) publicItems(t *testing.T, slug string) []ItemResponse {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/businesses/"+slug+"/gallery", nil)
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("el endpoint público devolvió %d: %s", rec.Code, rec.Body.String())
	}

	var list ListResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	return list.Items
}

func TestPublicarYDespublicarSeReflejaEnPublico(t *testing.T) {
	f := newAdminFixture(t)
	s := f.login(t, ownerEmail)

	// Nace como borrador: no debe verse.
	id := f.createItem(t, s, false)
	if items := f.publicItems(t, yinBusinessID); len(items) != 0 {
		t.Fatalf("un borrador apareció en público: %+v", items)
	}

	// Publicar lo hace visible.
	f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{"published":true}`, &s, true)
	items := f.publicItems(t, yinBusinessID)
	if len(items) != 1 || items[0].ID != id {
		t.Fatalf("tras publicar no aparece: %+v", items)
	}

	// Despublicar lo retira.
	f.request(t, http.MethodPatch, adminPath(yinBusinessID, id), `{"published":false}`, &s, true)
	if items := f.publicItems(t, yinBusinessID); len(items) != 0 {
		t.Fatalf("tras despublicar sigue visible: %+v", items)
	}
}

// El endpoint público no debe empezar a pedir sesión por haber añadido el admin.
func TestEndpointPublicoSigueSinSesion(t *testing.T) {
	f := newAdminFixture(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/businesses/"+yinBusinessID+"/gallery", nil)
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, se esperaba 200 sin sesión", rec.Code)
	}
}
