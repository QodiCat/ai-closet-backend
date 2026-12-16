package imageprocess

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"log"
	"net"
	"syscall"
	"time"

	"golang.org/x/image/draw"
)

func compactCutout(data []byte) []byte {
	if len(data) <= 2<<20 {
		return data
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 16000000 {
		return data
	}
	edge := max(cfg.Width, cfg.Height)
	if edge <= 960 {
		return data
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return data
	}
	dst := image.NewNRGBA(image.Rect(0, 0, max(1, cfg.Width*960/edge), max(1, cfg.Height*960/edge)))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	if png.Encode(&buf, dst) != nil || buf.Len() >= len(data) {
		return data
	}
	return buf.Bytes()
}

// Retry only the final PUT, reusing the same object key and bytes.
func saveCutout(ctx context.Context, put func() error, delay time.Duration) error {
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		start := time.Now()
		err := put()
		if err == nil {
			return nil
		}
		log.Printf("cutout PUT attempt=%d elapsed=%s reason=%s type=%T", attempt, time.Since(start), networkReason(err), err)
		var ne net.Error
		if attempt >= 2 || !(errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) || errors.As(err, &ne) && ne.Timeout()) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}
