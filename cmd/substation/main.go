package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"substation/internal/alarm"
	"substation/internal/audit"
	"substation/internal/console"
	"substation/internal/device"
	"substation/internal/door"
	"substation/internal/env"
	"substation/internal/ns"
	"substation/internal/patrol"
	"substation/internal/quota"
	"substation/internal/rule"
	"substation/internal/sensor"
	"substation/internal/sfd"
	"substation/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataDir := flag.String("data", "data", "data directory")
	seed := flag.Bool("seed", false, "seed demo data when the store is empty")
	flag.Parse()

	root := store.NewRoot(*dataDir)
	clk := sensor.SystemClock{}
	audits := audit.New(root, clk)
	alarms := alarm.New(root, clk)
	quotas := quota.New(root, clk, 24*time.Hour)
	devices := device.New(root, clk)
	sensors := sensor.New(root, clk)
	collector := device.NewCollector(root, clk, sensors.Sessions())
	registry := ns.NewRegistry(root, clk)
	doors := door.New(root, clk, audits)
	rules := rule.New(root, clk, devices)
	sfdSvc := sfd.New(root, clk, devices, doors)
	envSvc := env.New(root, clk, alarms, 5*time.Minute)
	patrols := patrol.New(root, clk)
	server := console.New(root, clk, registry, devices, sensors, envSvc, rules, sfdSvc, doors, alarms, patrols, quotas, audits, collector)

	if *seed {
		empty, err := storeEmpty(root)
		if err != nil {
			log.Fatalf("inspect data dir: %v", err)
		}
		if empty {
			if err := server.SeedDemo(); err != nil {
				log.Fatalf("seed demo data: %v", err)
			}
			log.Printf("seeded demo data into %s", *dataDir)
		}
	}

	handler := server.NewRouter()
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("substation console listening on %s (data=%s)", *addr, *dataDir)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func storeEmpty(root *store.Root) (bool, error) {
	entries, err := os.ReadDir(root.Base())
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, err
	}
	return len(entries) == 0, nil
}
