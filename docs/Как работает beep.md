# Что делает speaker.Play()
speaker.Play() принимает beep.Streamer и передаёт его на воспроизведение через аудиоустройство.

```go
speaker.Play(beep.Seq(
    streamer,
    beep.Callback(func() {
        close(done)
    }),
))
```

При этом:
- speaker.Play() не ждёт окончания звука;
- функция возвращает управление практически сразу;
- воспроизведение продолжается в отдельном внутреннем механизме библиотеки.

Что делает beep.Seq()

```go
beep.Seq(
    streamer,
    beep.Callback(func() {
        close(done)
    }),
)
```
beep.Seq() объединяет несколько Streamer-ов в последовательность.

В нашем случае:
1. Сначала воспроизводится streamer — твой MP3.
2. Когда он заканчивается, вызывается beep.Callback.
3. Callback закрывает канал done.

# Зачем нужен канал
```go
done := make(chan struct{})

speaker.Play(beep.Seq(
    streamer,
    beep.Callback(func() {
        close(done)
    }),
))

<-done
```

Горутина останавливается на cтроке `<-done` и ждёт, пока канал закроется.

