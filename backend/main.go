package main

import (
	"context"
	"embed"
	"io/fs"
	"iot_dashboard/internal/api"
	"iot_dashboard/internal/collector"
	"iot_dashboard/internal/config"
	"iot_dashboard/internal/qingping"
	"iot_dashboard/internal/server"
	"iot_dashboard/internal/store"
	"iot_dashboard/internal/thermostat"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	_ "time/tzdata"
)

//go:embed public/dist/*
var staticFiles embed.FS

func main() {
	cfg := config.LoadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(cfg.DataDir)
	if err != nil {
		log.Fatalf("Failed to open the database: %v", err)
	}
	defer db.Close()

	sensor := qingping.New(cfg.QPAuthBase, cfg.QPAPIBase, cfg.QPAppKey, cfg.QPAppSecret)
	readings := collector.New(sensor, db)
	go readings.Run(ctx)
	climate := thermostat.New(cfg.ThermostatURL, db, readings.Notify)
	go climate.Run(ctx)

	router := (&api.API{Store: db, Collector: readings, Thermostat: climate}).Router()
	router.Handle("/", http.FileServer(http.FS(getStaticFS())))

	if err := server.Start(ctx, cfg, enableCors(router)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getStaticFS() fs.FS {
	subFS, err := fs.Sub(staticFiles, "public/dist")
	if err != nil {
		log.Fatal("Failed to create sub filesystem: ", err)
	}
	return subFS
}

// enableCors lets the Vite dev server call the API.
func enableCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
