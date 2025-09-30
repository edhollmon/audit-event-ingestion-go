package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/gin-gonic/gin"
)

type AuditEvent struct {
	UserId int `json:"userId"`
	TenantId int `json:"tenantId"`
	EventType string `json:"eventType"`
	Action string `json:"action"`
	Permitted bool `json:"permitted"`
	RecievedTimestamp time.Time `json:"recievedTimestamp"`
}

func getHealth(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "up"})
}

func handleAuditEvent(p *kafka.Producer) gin.HandlerFunc {
    return func(c *gin.Context) {
        var newAuditEvent AuditEvent
        if err := c.BindJSON(&newAuditEvent); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
            return
        }
		newAuditEvent.RecievedTimestamp = time.Now().UTC()


        topic := "audit-event-topic"
        eventBytes, err := json.Marshal(newAuditEvent)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serialize audit event"})
            return
        }

        // Produce message
        err = p.Produce(&kafka.Message{
            TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
            Key:            []byte(fmt.Sprintf("%d", newAuditEvent.UserId)),
            Value:          eventBytes,
        }, nil)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send to Kafka"})
            return
        }

        c.JSON(http.StatusAccepted, gin.H{"status": "queued"})
    }
}

func main() {
	p, err := kafka.NewProducer(&kafka.ConfigMap{
	"bootstrap.servers": "kafka:9092",
	})

	if err != nil {
		fmt.Printf("Failed to create producer: %s", err)
		os.Exit(1)
	}

	router := gin.Default()
	
	router.GET("/health", getHealth)
	router.POST("/api/v1/audit-event", handleAuditEvent(p))

	router.Run(":3000")
}