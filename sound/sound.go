package sound

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/babahasko/timer/assets"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
)

var (
	initOnce sync.Once
	initErr  error
)

func Play() error {
	streamer, format, err := mp3.Decode(io.NopCloser(bytes.NewReader(assets.Notification)))
	if err != nil {
		return fmt.Errorf("decode error: %w", err)
	}
	defer streamer.Close()

	initOnce.Do(func() {
		initErr = speaker.Init(
			format.SampleRate,
			format.SampleRate.N(time.Second/10),
		)
	})
	if initErr != nil {
		return fmt.Errorf("initialize speaker error: %w", initErr)
	}

	done := make(chan struct{})

	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		close(done)
	})))

	<-done
	return nil
}
