// Command qingping reads a Qingping air sensor and sends its readings to the
// dashboard, in the format that /modules/README.md describes.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	key, secret := os.Getenv("QP_APP_KEY"), os.Getenv("QP_APP_SECRET")
	if key == "" || secret == "" {
		log.Println("Set QP_APP_KEY and QP_APP_SECRET, then start again")
		<-ctx.Done()
		return
	}
	src := NewClient(
		env("QP_AUTH_API_BASE", "https://oauth.cleargrass.com/oauth2"),
		env("QP_API_BASE", "https://apis.cleargrass.com/v1/apis"),
		key, secret,
	)

	broker := connect(env("MQTT_URL", "tcp://localhost:1883"))
	defer broker.close()
	module, err := NewModule(src, broker, filepath.Join(env("DATA_DIR", "."), "position.json"))
	if err != nil {
		log.Fatalf("Saved position: %v", err)
	}
	select {
	case <-ctx.Done():
	case <-broker.ready:
		log.Println("The dashboard is ready, sending readings")
		module.Run(ctx)
	}
}

type broker struct {
	client mqtt.Client
	// ready closes when the broker keeps messages for the dashboard
	ready chan struct{}
}

func connect(url string) *broker {
	b := &broker{ready: make(chan struct{})}
	var once sync.Once
	opts := mqtt.NewClientOptions().
		AddBroker(url).
		SetClientID(moduleID).
		SetConnectRetry(true).
		SetConnectRetryInterval(5*time.Second).
		SetMaxReconnectInterval(30*time.Second).
		SetWill(statusTopic, "offline", 1, true).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) { log.Printf("Lost the MQTT broker: %v", err) }).
		SetOnConnectHandler(func(c mqtt.Client) {
			c.Publish(statusTopic, 1, true, "online")
			c.Subscribe("home/dashboard/ready", 1, func(mqtt.Client, mqtt.Message) {
				once.Do(func() { close(b.ready) })
			})
		})
	b.client = mqtt.NewClient(opts)
	b.client.Connect()
	return b
}

func (b *broker) Publish(topic string, retained bool, payload []byte) error {
	t := b.client.Publish(topic, 1, retained, payload)
	if !t.WaitTimeout(30 * time.Second) {
		return errors.New("the MQTT broker doesn't answer")
	}
	return t.Error()
}

func (b *broker) close() {
	b.client.Publish(statusTopic, 1, true, "offline").WaitTimeout(time.Second)
	b.client.Disconnect(250)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
