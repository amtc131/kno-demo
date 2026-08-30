package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func newLocal(t *testing.T) (*LocalStorage, string) {
	t.Helper()
	root := t.TempDir()
	return NewLocalStorage(root, ""), root
}

func TestGuardaYLee(t *testing.T) {
	s, root := newLocal(t)
	ref := ObjectRef{BusinessID: "yin-barber", ImageID: "abc123", Name: "image.webp"}

	if err := s.Save(context.Background(), ref, []byte("contenido")); err != nil {
		t.Fatalf("Save devolvió error: %v", err)
	}

	onDisk := filepath.Join(root, "yin-barber", "abc123", "image.webp")
	if _, err := os.Stat(onDisk); err != nil {
		t.Fatalf("el archivo no quedó en %s: %v", onDisk, err)
	}

	reader, err := s.Open(context.Background(), ref)
	if err != nil {
		t.Fatalf("Open devolvió error: %v", err)
	}
	defer reader.Close()

	data, _ := io.ReadAll(reader)
	if string(data) != "contenido" {
		t.Errorf("contenido leído = %q", data)
	}
}

func TestAislamientoEntreNegocios(t *testing.T) {
	s, _ := newLocal(t)
	ctx := context.Background()

	yin := ObjectRef{BusinessID: "yin-barber", ImageID: "img1", Name: "image.webp"}
	maria := ObjectRef{BusinessID: "salon-maria", ImageID: "img1", Name: "image.webp"}

	if err := s.Save(ctx, yin, []byte("de yin")); err != nil {
		t.Fatalf("Save(yin): %v", err)
	}

	// Mismo imageId, otro negocio: no debe existir ni pisar al anterior.
	if _, err := s.Open(ctx, maria); !errors.Is(err, ErrNotFound) {
		t.Fatalf("un negocio pudo leer el archivo de otro: %v", err)
	}

	if err := s.Save(ctx, maria, []byte("de maria")); err != nil {
		t.Fatalf("Save(maria): %v", err)
	}

	reader, err := s.Open(ctx, yin)
	if err != nil {
		t.Fatalf("Open(yin): %v", err)
	}
	defer reader.Close()

	data, _ := io.ReadAll(reader)
	if string(data) != "de yin" {
		t.Errorf("el archivo de yin quedó sobrescrito: %q", data)
	}
}

func TestRechazaPathTraversal(t *testing.T) {
	s, root := newLocal(t)
	ctx := context.Background()

	casos := []ObjectRef{
		{BusinessID: "../otro", ImageID: "img", Name: "image.webp"},
		{BusinessID: "yin-barber", ImageID: "..", Name: "image.webp"},
		{BusinessID: "yin-barber", ImageID: "img", Name: "../../escape.webp"},
		{BusinessID: "yin-barber", ImageID: "img", Name: "..\\windows.webp"},
		{BusinessID: "/etc", ImageID: "img", Name: "passwd"},
		{BusinessID: "yin-barber", ImageID: "img", Name: ""},
		{BusinessID: "", ImageID: "img", Name: "image.webp"},
		{BusinessID: "Yin Barber", ImageID: "img", Name: "image.webp"},
		{BusinessID: "yin-barber", ImageID: "img", Name: "a\x00b"},
	}

	for _, ref := range casos {
		if err := s.Save(ctx, ref, []byte("x")); !errors.Is(err, ErrInvalidRef) {
			t.Errorf("Save(%+v) debía rechazarse, devolvió %v", ref, err)
		}
		if _, err := s.Open(ctx, ref); !errors.Is(err, ErrInvalidRef) {
			t.Errorf("Open(%+v) debía rechazarse, devolvió %v", ref, err)
		}
	}

	// Nada debió escribirse fuera (ni dentro) del directorio raíz.
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("se crearon entradas inesperadas: %v", entries)
	}
}

func TestURL(t *testing.T) {
	s := NewLocalStorage("/data", "http://localhost:8083")
	got := s.URL(ObjectRef{BusinessID: "yin-barber", ImageID: "abc", Name: "image.webp"})

	if got != "http://localhost:8083/api/v1/images/yin-barber/abc/image.webp" {
		t.Errorf("URL = %q", got)
	}
}

// El handler depende de la interfaz, no de LocalStorage.
var _ Storage = (*LocalStorage)(nil)
