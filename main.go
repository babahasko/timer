package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"github.com/babahasko/timer/sound"
)

// TODO: спроектировать удобную апишку(команды)

var duration = time.Duration(time.Minute * 30)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGQUIT,
	)
	defer stop()
	
	if len(os.Args) == 2 {
		parsedDuration, err := time.ParseDuration(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		duration = parsedDuration
	}
	start := time.Now()
	endTime := start.Add(duration)
	ticker := time.NewTicker(time.Second * 1)
	defer ticker.Stop()

	fmt.Printf("start time: %v\n", start.Format("15:04:05"))
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			if now.After(endTime) {
				if err := sound.Play(); err != nil {
					log.Printf("sound error: %v", err)
				}
				fmt.Printf("\r\033[2KTimeout\n")
				fmt.Println("start: ", start.Format("15:04:05"))
				fmt.Println("end: ", endTime.Format("15:04:05"))
				fmt.Println("duration: ", duration)
				return
			}
			fmt.Printf("\rnow: %v last: %v",time.Now().Format("15:04:05"), time.Duration(endTime.Sub(now)).Truncate(time.Second))
		case <-ctx.Done():
			fmt.Printf("\nTimer interrupted")
			return
		}
	}		
}
