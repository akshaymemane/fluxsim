package runtime

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/akshaymemane/fluxsim/internal/config"
	"github.com/akshaymemane/fluxsim/internal/generator"
	"github.com/akshaymemane/fluxsim/internal/kafka"
	"github.com/akshaymemane/fluxsim/internal/schema"
)

func Run(ctx context.Context, cfg *config.Config, dryRun bool) {

	s, err := schema.Load(cfg.Schema.File)
	if err != nil {
		fmt.Printf("Failed to load schema: %v\n", err)
		return
	}

	r := rand.New(rand.NewSource(cfg.Run.Seed))

	fieldGenerators := make(map[string]generator.Generator)

	for field, fc := range cfg.Fields {
		g, err := generator.Build(fc)
		if err != nil {
			fmt.Printf("Invalid generator for field %s: %v\n", field, err)
			return
		}
		fieldGenerators[field] = g
	}

	printPlan(cfg, dryRun)

	if dryRun {
		return
	}

	brokers := strings.Split(cfg.Kafka.BootstrapServers, ",")
	producer := kafka.NewProducer(brokers, cfg.Kafka.Topic)
	defer producer.Close()

	fmt.Println("\nSimulation started. Press Ctrl+C to stop.")

	tickInterval := 100 * time.Millisecond
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	eventsPerSecond := cfg.Run.RatePerSecond
	eventsPerTick := eventsPerSecond / int(time.Second/tickInterval)

	if eventsPerTick <= 0 {
		eventsPerTick = 1
	}

	start := time.Now()
	totalProduced := 0

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Simulation stopped. Total events produced: %d\n", totalProduced)
			return

		case <-ticker.C:
			elapsed := int(time.Since(start).Seconds())

			for i := 0; i < eventsPerTick; i++ {
				event := make(map[string]any)
				for field, g := range fieldGenerators {
					event[field] = g.Generate(r)
				}

				if err := s.Validate(event); err != nil {
					fmt.Printf("Schema validation failed: %v\n", err)
					break
				}

				if err := producer.Produce(ctx, event); err != nil {
					fmt.Printf("Failed to produce event: %v\n", err)
					break
				}

				totalProduced++
			}

			fmt.Printf(
				"Elapsed: %ds | Rate: %d/s | Total: %d\n",
				elapsed,
				eventsPerSecond,
				totalProduced,
			)

			if elapsed >= cfg.Run.DurationSeconds {
				fmt.Printf("Simulation completed. Total events produced: %d\n", totalProduced)
				return
			}
		}
	}
}

func printPlan(cfg *config.Config, dryRun bool) {
	fmt.Println("Simulation Plan")
	fmt.Println("---------------")
	fmt.Printf("Mode           : %s\n", cfg.Run.Mode)
	fmt.Printf("Rate           : %d events/sec\n", cfg.Run.RatePerSecond)
	fmt.Printf("Duration       : %d seconds\n", cfg.Run.DurationSeconds)
	fmt.Printf("Seed           : %d\n", cfg.Run.Seed)
	fmt.Printf("Kafka Brokers  : %s\n", cfg.Kafka.BootstrapServers)
	fmt.Printf("Kafka Topic    : %s\n", cfg.Kafka.Topic)
	fmt.Printf("Dry Run        : %v\n", dryRun)

	if dryRun {
		fmt.Println("\nDry run complete. No events were produced.")
	}
}
