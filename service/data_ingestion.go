package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Payloadhandler listens continuously and saves every received device state.
// The topic is expected to look like: nephros/123/data
func Payloadhandler(
	ctx context.Context,
	mqttClient mqtt.Client,
	telemetryService *TelemetryService,
) error {
	messages, err := DataIngestion(ctx, mqttClient)
	if err != nil {
		return fmt.Errorf("failed to start data ingestion: %w", err)
	}

	for {
		select {
		case msg, ok := <-messages:
			if !ok {
				return fmt.Errorf("messages channel closed")
			}

			payload := string(msg.Payload())
			topic := msg.Topic()

			fmt.Println("Topic:", topic)
			fmt.Println("Payload:", string(payload))

			deviceID, err := deviceIDFromTopic(topic)
			if err != nil {
				log.Println("Ignoring MQTT message:", err)
				continue
			}

			if err := telemetryService.UpdateDeviceState(ctx, deviceID, payload); err != nil {
				log.Printf("Could not update device %q state: %v\n", deviceID, err)
				continue
			}

			fmt.Println("Saved latest state for device:", deviceID)
		case <-ctx.Done():
			return nil
		}
	}
}

// deviceIDFromTopic gets "123" from "nephros/123/data".
func deviceIDFromTopic(topic string) (string, error) {
	parts := strings.Split(strings.Trim(topic, "/"), "/")
	if len(parts) < 3 {
		return "", fmt.Errorf("MQTT topic %q must look like nephros/<device-id>/data", topic)
	}

	deviceID := strings.TrimSpace(parts[len(parts)-2])
	if deviceID == "" {
		return "", fmt.Errorf("MQTT topic %q has an empty device ID", topic)
	}

	return deviceID, nil
}
