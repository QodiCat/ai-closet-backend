package imageprocess

import (
	"context"
	"errors"
	"io"
	"net/url"
	"syscall"
	"testing"
	"time"

	imageseg "github.com/alibabacloud-go/imageseg-20191230/v3/client"
)

func TestRetrySegment(t *testing.T) {
	denied := errors.New("denied")
	for _, tt := range []struct {
		name     string
		failures []error
		want     error
	}{
		{"recovery", []error{&url.Error{Err: io.EOF}, io.ErrUnexpectedEOF, nil}, nil},
		{"limit", []error{syscall.ECONNRESET, io.EOF, io.EOF}, io.EOF},
		{"permanent", []error{denied}, denied},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			_, err := retrySegment(context.Background(), func() (*imageseg.SegmentCommodityResponse, error) {
				calls++
				return nil, tt.failures[calls-1]
			}, 0)
			if calls != len(tt.failures) || !errors.Is(err, tt.want) {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}
func TestCancelSegmentRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	_, err := retrySegment(ctx, func() (*imageseg.SegmentCommodityResponse, error) { calls++; cancel(); return nil, io.EOF }, time.Minute)
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatal(calls, err)
	}
}
