package main

import (
	"bytes"
	"io"
	"log"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"

	"github.com/babahasko/timer/assets"
)

func main() {
	streamer, format, err := mp3.Decode(io.NopCloser(bytes.NewReader(assets.Notification)))
	if err != nil {
		log.Fatal(err)
	}
	defer streamer.Close()

	err = speaker.Init(
		format.SampleRate,
		format.SampleRate.N(time.Second/10),
	)
	if err != nil {
		log.Fatal(err)
	}

	done := make(chan struct{})

	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		close(done)
	})))

	<-done
}
