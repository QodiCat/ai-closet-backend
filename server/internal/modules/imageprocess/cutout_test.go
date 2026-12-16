package imageprocess

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"math/rand"
	"testing"
)

func TestCompactCutout(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 1600, 800))
	rand.New(rand.NewSource(7)).Read(im.Pix)
	clear(im.Pix[:im.Stride*5])
	var b bytes.Buffer
	png.Encode(&b, im)
	data := compactCutout(b.Bytes())
	out, err := png.Decode(bytes.NewReader(data))
	if err != nil || out.Bounds() != image.Rect(0, 0, 960, 480) || len(data) >= b.Len() {
		t.Fatal("resize")
	}
	if _, _, _, a := out.At(0, 0).RGBA(); a != 0 {
		t.Fatal("lost transparency")
	}
	if !bytes.Equal(data, compactCutout(data)) {
		t.Fatal("small PNG changed")
	}
}
func TestSaveCutout(t *testing.T) {
	n := 0
	err := saveCutout(context.Background(), func() error {
		n++
		if n == 1 {
			return io.ErrUnexpectedEOF
		}
		return nil
	}, 0)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	denied := errors.New("denied")
	n = 0
	err = saveCutout(context.Background(), func() error { n++; return denied }, 0)
	if err != denied || n != 1 {
		t.Fatal(n, err)
	}
}
