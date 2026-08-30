package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

// ErrDecode indica que el archivo no es una imagen que sepamos leer.
var ErrDecode = errors.New("imaging: no se pudo decodificar la imagen")

// Options son los límites del procesamiento, todos configurables por entorno.
type Options struct {
	// Caja máxima de la versión optimizada. La imagen se reduce para caber,
	// nunca se amplía.
	MaxWidth  int
	MaxHeight int
	// Lado máximo del thumbnail.
	ThumbMax int
	// Calidad WebP (1-100).
	Quality float32
}

// Output es el resultado del procesamiento.
type Output struct {
	Image     []byte
	Thumbnail []byte
	// Dimensiones de `Image`, ya orientada y redimensionada.
	Width  int
	Height int
}

// Processor convierte los bytes subidos en las versiones que se sirven.
//
// Es una interfaz para que el handler no dependa de la librería concreta: si
// mañana entra libvips o un servicio externo, se sustituye aquí.
type Processor interface {
	Process(src []byte) (Output, error)
}

// WebPProcessor procesa en el propio proceso, sin cola ni trabajos en segundo
// plano. Suficiente mientras las subidas sean puntuales y de pocos MB.
type WebPProcessor struct {
	opts Options
}

func NewWebPProcessor(opts Options) *WebPProcessor {
	return &WebPProcessor{opts: opts}
}

func (p *WebPProcessor) Process(src []byte) (Output, error) {
	/*
	 * AutoOrientation aplica la etiqueta EXIF de orientación y la descarta, así
	 * que las fotos de móvil dejan de salir giradas. Además, al reencodificar a
	 * WebP desde una image.Image no sobrevive ningún metadato del original
	 * (EXIF, GPS, perfil de color): la salida va limpia.
	 */
	img, err := imaging.Decode(bytes.NewReader(src), imaging.AutoOrientation(true))
	if err != nil {
		return Output{}, fmt.Errorf("%w: %v", ErrDecode, err)
	}

	optimized := p.fitWithin(img, p.opts.MaxWidth, p.opts.MaxHeight)
	thumbnail := p.fitWithin(img, p.opts.ThumbMax, p.opts.ThumbMax)

	imageBytes, err := p.encode(optimized)
	if err != nil {
		return Output{}, fmt.Errorf("imaging: no se pudo codificar la imagen: %w", err)
	}
	thumbBytes, err := p.encode(thumbnail)
	if err != nil {
		return Output{}, fmt.Errorf("imaging: no se pudo codificar el thumbnail: %w", err)
	}

	bounds := optimized.Bounds()
	return Output{
		Image:     imageBytes,
		Thumbnail: thumbBytes,
		Width:     bounds.Dx(),
		Height:    bounds.Dy(),
	}, nil
}

// fitWithin reduce la imagen para que quepa en la caja, conservando la
// proporción. Si ya cabe, la devuelve tal cual: ampliar solo añadiría peso sin
// añadir detalle.
func (p *WebPProcessor) fitWithin(img image.Image, maxW, maxH int) image.Image {
	if maxW <= 0 || maxH <= 0 {
		return img
	}

	bounds := img.Bounds()
	if bounds.Dx() <= maxW && bounds.Dy() <= maxH {
		return img
	}
	return imaging.Fit(img, maxW, maxH, imaging.Lanczos)
}

func (p *WebPProcessor) encode(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, &webp.Options{Quality: p.opts.Quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
