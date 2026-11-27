package service

import (
	"context"
	"fmt"
	db_config "myapp/config"
	"os"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
)

func StartMqtt(ctx context.Context) (mqtt.Client, error) {
	mqttClient, err := db_config.MqttConnection(ctx)
	if err != nil {
		return nil, err
	}
	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}
	return mqttClient, nil

}

func DataIngestion(ctx context.Context, mqttClient mqtt.Client) (<-chan mqtt.Message, error) {
	godotenv.Load()

	//channel to receive messages
	messages := make(chan mqtt.Message, 100)

	// Define the message handler

	messageHandler := func(client mqtt.Client, msg mqtt.Message) {
		select {
		case messages <- msg:
			// Successfully sent the message to the channel
		default:
			// Channel is full, handle the situation (e.g., log, drop message, etc.)
			println("Message channel is full. Dropping message.")
		}
	}

	// Subscribe to the topic with the message handler
	topic := os.Getenv("MQTT_TOPIC")
	if mqttClient == nil {
		return nil, fmt.Errorf("MQTT client is nil")
	}
	if topic == "" {
		return nil, fmt.Errorf("MQTT topic is empty")
	}
	// Replace with your actual topic
	if token := mqttClient.Subscribe(topic, 0, messageHandler); token.Wait() && token.Error() != nil {
		println("Error subscribing to topic:", token.Error().Error())
		return nil, token.Error()
	}

	return messages, nil
}
