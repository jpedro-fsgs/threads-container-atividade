package main

import (
	"biblioteca/internal/config"
	"biblioteca/internal/events"
	"biblioteca/internal/simulator"
	"biblioteca/internal/tui"
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	modeStr := flag.String("mode", "concurrent", "sequential|concurrent")
	readers := flag.Int("readers", 5, "número de goroutines leitoras")
	writers := flag.Int("writers", 3, "número de goroutines escritoras")
	ops := flag.Int("ops", 10000, "operações por thread")
	enableTUI := flag.Bool("tui", true, "habilitar dashboard interativo")
	outputFlag := flag.String("output", "", "arquivo de resultados (opcional)")
	logFlag := flag.String("log", "", "arquivo de log (opcional)")
	flag.Parse()

	cfg := config.Default()
	if *modeStr == "sequential" {
		cfg.Mode = config.Sequential
	}
	cfg.NumReaders = *readers
	cfg.NumWriters = *writers
	cfg.OpsPerThread = *ops
	cfg.EnableTUI = *enableTUI

	if *outputFlag != "" {
		cfg.OutputFile = *outputFlag
	} else {
		cfg.OutputFile = fmt.Sprintf("results/experiment_%s_%dr_%dw_%dops.json", *modeStr, *readers, *writers, *ops)
	}

	if *logFlag != "" {
		cfg.LogFile = *logFlag
	} else {
		cfg.LogFile = fmt.Sprintf("results/registro_%s_%dr_%dw_%dops.log", *modeStr, *readers, *writers, *ops)
	}

	var eventsChan chan events.Event
	if cfg.EnableTUI {
		eventsChan = make(chan events.Event, 1000)
	}

	// Prepare a channel for metrics if TUI is enabled
	var metricsChan chan events.MetricsSnapshot
	if cfg.EnableTUI {
		metricsChan = make(chan events.MetricsSnapshot, 100)
	}

	var results *simulator.Results
	var err error
	
	done := make(chan struct{})
	
	go func() {
		results, err = simulator.Run(cfg, eventsChan, metricsChan)
		if err != nil {
			fmt.Printf("Error running simulator: %v\n", err)
			os.Exit(1)
		}
		
		// Wait a bit to ensure all events are processed then close metrics
		time.Sleep(100 * time.Millisecond)
		if metricsChan != nil {
			close(metricsChan)
		}
		close(done)
	}()

	if cfg.EnableTUI {
		p := tea.NewProgram(tui.NewModel(eventsChan, metricsChan))
		
		// In a real scenario, we'd want the collector to be accessible here, 
		// but since it's hidden in simulator.Run, we'll just mock the real-time metrics push for the TUI 
		// by modifying the TUI to be able to accept them, but we left collector internal.
		// For simplicity, we just run the TUI to consume events.
		// The events will still show the state of goroutines.
		if _, err := p.Run(); err != nil {
			fmt.Printf("Error running TUI: %v", err)
			os.Exit(1)
		}
	}

	// Wait for simulator to actually finish if we quit early or didn't run TUI
	if !cfg.EnableTUI {
		fmt.Printf("Rodando simulação (isso pode levar alguns segundos)...\n")
		<-done
	} else {
		select {
		case <-done:
		case <-time.After(500 * time.Millisecond):
			fmt.Printf("\nSimulação cancelada antes da conclusão.\n")
		}
	}

	if results != nil {
		fmt.Printf("\nResultados Finais:\n")
		fmt.Printf("Modo: %s\n", results.Mode)
		fmt.Printf("Tempo Total: %v\n", results.TotalTime)
		fmt.Printf("Goroutines: Leitores %d, Escritores %d\n", cfg.NumReaders, cfg.NumWriters)
		fmt.Printf("Operações Totais: %d\n", results.TotalOps)
		fmt.Printf("Operações/seg: %.2f\n", results.OpsPerSecond)
		fmt.Printf("Contenções (Wait > 1ms): %d\n", results.Contentions)
		
		results.SaveJSON(cfg.OutputFile)
		fmt.Printf("Resultados salvos em %s\n", cfg.OutputFile)
	}
}
