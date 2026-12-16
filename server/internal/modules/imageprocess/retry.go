package imageprocess

import (
	"context"
	"errors"
	"io"
	"log"
	"syscall"
	"time"

	imageseg "github.com/alibabacloud-go/imageseg-20191230/v3/client"
)

// Each attempt must construct a fresh request because the SDK consumes the upload stream.
func retrySegment(ctx context.Context, call func() (*imageseg.SegmentCommodityResponse, error), delay time.Duration) (*imageseg.SegmentCommodityResponse, error) {
	const maxAttempts = 3
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		output, err := call()
		if err == nil || attempt >= maxAttempts || !(errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET)) {
			return output, err
		}
		log.Printf("Aliyun segmentation retry: attempt=%d reason=%s delay=%s", attempt+1, networkReason(err), delay)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
		delay *= 2
	}
}
