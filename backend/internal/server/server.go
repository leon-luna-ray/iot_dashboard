package server

import (
	"context"
	"errors"
	"iot_dashboard/internal/config"
	"log"
	"net"
	"net/http"
	"time"
)

func getOutboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "localhost"
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

func Start(ctx context.Context, cfg *config.Config, router http.Handler) error {
	ip := getOutboundIP()
	log.Printf("Server started 📡")
	log.Printf("(💻 Local):  http://localhost:%s", cfg.Port)
	log.Printf("(🌐 Network):  http://%s:%s", ip, cfg.Port)

	// Open streams end with ctx, so stopping the container is quick
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
