package ingest

import (
	"context"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// ReadyTopic tells modules that the broker now keeps messages for the
// dashboard, so past readings won't get lost.
const ReadyTopic = "home/dashboard/ready"

var topics = map[string]byte{
	"home/modules/+/status":  1,
	"home/devices/+/info":    1,
	"home/devices/+/state":   1,
	"home/devices/+/history": 1,
}

// Run connects to the broker and takes messages until ctx ends.
func (h *Hub) Run(ctx context.Context, url string) {
	if url == "" {
		log.Println("No MQTT_URL set, running without sensors")
		return
	}
	take := func(_ mqtt.Client, m mqtt.Message) { h.receive(ctx, m.Topic(), m.Payload()) }
	opts := mqtt.NewClientOptions().
		AddBroker(url).
		SetClientID("dashboard").
		// The broker keeps readings for this client while it is away
		SetCleanSession(false).
		SetConnectRetry(true).
		SetConnectRetryInterval(5 * time.Second).
		SetMaxReconnectInterval(30 * time.Second).
		// Queued messages can arrive before the subscription is renewed
		SetDefaultPublishHandler(take).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) { log.Printf("Lost the MQTT broker: %v", err) }).
		SetOnConnectHandler(func(c mqtt.Client) {
			t := c.SubscribeMultiple(topics, take)
			if t.Wait(); t.Error() != nil {
				log.Printf("MQTT subscribe: %v", t.Error())
				return
			}
			log.Println("Connected to the MQTT broker")
			c.Publish(ReadyTopic, 1, true, "1")
		})
	client := mqtt.NewClient(opts)
	client.Connect()
	<-ctx.Done()
	client.Disconnect(250)
}
