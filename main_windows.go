//go:build windows

// nosleep impede o Windows de suspender por inatividade enquanto estiver
// rodando, via SetThreadExecutionState(ES_SYSTEM_REQUIRED).
//
//	nosleep.exe               segura sempre
//	nosleep.exe --ac-only     só na tomada (na bateria deixa suspender)
//	nosleep.exe --display     mantém a tela ligada também
//
// Não impede a suspensão por fechar a tampa: isso é ação de energia
// (powercfg LIDACTION), não pedido de execução.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"time"
)

func main() {
	var (
		acOnly   = flag.Bool("ac-only", false, "só impede suspender na tomada")
		display  = flag.Bool("display", false, "mantém a tela ligada também")
		interval = flag.Duration("interval", 30*time.Second, "intervalo de checagem da energia")
		logPath  = flag.String("log", defaultLogPath(), "arquivo de log (vazio = stderr)")
	)
	flag.Parse()

	if *logPath != "" {
		_ = os.MkdirAll(filepath.Dir(*logPath), 0o755)
		f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			log.SetOutput(f)
			defer f.Close()
		}
	}
	log.SetFlags(log.LstdFlags)

	if ok, err := singleInstance(`Local\nosleep-willian`); err != nil {
		log.Fatalf("mutex: %v", err)
	} else if !ok {
		log.Printf("já existe um nosleep rodando — saindo")
		return
	}

	// SetThreadExecutionState vale por thread: tudo roda nesta thread fixa.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pol := Policy{ACOnly: *acOnly}
	log.Printf("nosleep iniciado (pid %d, ac-only=%v, display=%v)", os.Getpid(), *acOnly, *display)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	tick := time.NewTicker(*interval)
	defer tick.Stop()

	lastHold, lastSrc, first := false, PowerUnknown, true
	apply := func() {
		src, pct := powerSource()
		hold := pol.ShouldHold(src)
		if first || hold != lastHold || src != lastSrc {
			state := "liberado (pode suspender)"
			if hold {
				state = "SEGURANDO (não suspende)"
			}
			log.Printf("energia: %s%s → %s", src, pctStr(pct), state)
		}
		// Reaplica sempre: barato e cobre o caso de algo ter resetado o estado.
		if err := setExecutionState(hold, *display); err != nil {
			log.Printf("erro: %v", err)
		}
		lastHold, lastSrc, first = hold, src, false
	}

	apply()
	for {
		select {
		case <-tick.C:
			apply()
		case <-stop:
			_ = setExecutionState(false, false)
			log.Printf("nosleep encerrado — suspensão liberada")
			return
		}
	}
}

func pctStr(p int) string {
	if p < 0 {
		return ""
	}
	return fmt.Sprintf(" (%d%%)", p)
}

// defaultLogPath resolves %LOCALAPPDATA%\nosleep\nosleep.log. Scheduled tasks
// may start without LOCALAPPDATA in the environment, so fall back to the
// profile directory and, last, to the folder holding the executable.
func defaultLogPath() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		if p := os.Getenv("USERPROFILE"); p != "" {
			base = filepath.Join(p, "AppData", "Local")
		}
	}
	if base == "" {
		if exe, err := os.Executable(); err == nil {
			return filepath.Join(filepath.Dir(exe), "nosleep.log")
		}
		return ""
	}
	return filepath.Join(base, "nosleep", "nosleep.log")
}
