package db_config

import (
	"context"
	"fmt"
	"log"
	"os"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
)

// MQTTConnection creates and verifies the application's MQTT connection.

func MqttConnection(c context.Context) (mqtt.Client, error) {
	_ = godotenv.Load()

	MqttBroker := os.Getenv("MQTT_BROKER")
	Mqtt_TOPIC := os.Getenv("MQTT_TOPIC")
	MQTT_ID := os.Getenv("MQTT_ID")
	MQTT_USERNAME := os.Getenv("MQTT_USERNAME")
	MQTT_PASSWORD := os.Getenv("MQTT_PASSWORD")

	if MQTT_USERNAME == "" || MQTT_PASSWORD == "" {
		return nil, fmt.Errorf("MQTT_USERNAME and MQTT_PASSWORD are required")
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(MqttBroker)
	opts.SetClientID(MQTT_ID)
	opts.SetUsername(MQTT_USERNAME)
	opts.SetPassword(MQTT_PASSWORD)
	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		log.Printf("Received message on topic: %s\nMessage: %s\n", msg.Topic(), msg.Payload())
	})
	opts.OnConnect = func(client mqtt.Client) {
		log.Println("Connected to MQTT broker")
		token := client.Subscribe(Mqtt_TOPIC, 0, nil)
		token.Wait()
		if token.Error() != nil {
			log.Printf("Error subscribing to topic %s: %v\n", Mqtt_TOPIC, token.Error())
		} else {
			log.Printf("Subscribed to topic: %s\n", Mqtt_TOPIC)
		}
	}
	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		log.Printf("Connection lost: %v\n", err)
	}
	opts.OnReconnecting = func(client mqtt.Client, opts *mqtt.ClientOptions) {
		log.Println("Reconnecting to MQTT broker...")
	}
	opts.SetAutoReconnect(true)

	client := mqtt.NewClient(opts)

	return client, nil
}
