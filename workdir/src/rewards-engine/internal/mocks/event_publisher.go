package mocks

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"rewards-engine/internal/models"
	"sync"
)

type InMemoryEventPublisher struct {
	mu     sync.RWMutex
	events []Event
}

type Event struct {
	Topic     string
	Key       string
	Value     []byte
	Headers   map[string]string
	Timestamp string
}

func NewInMemoryEventPublisher() *InMemoryEventPublisher {
	return &InMemoryEventPublisher{
		events: make([]Event, 0),
	}
}

func (ep *InMemoryEventPublisher) PublishTransactionProcessed(ctx context.Context, event *models.TransactionProcessedEvent) error {
	ep.mu.Lock()
	defer ep.mu.Unlock()

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	kafkaEvent := Event{
		Topic: "transaction-processed",
		Key:   event.CustomerID,
		Value: eventJSON,
		Headers: map[string]string{
			"event-type": "transaction-processed",
			"version":    "v1",
		},
		Timestamp: event.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
	}

	ep.events = append(ep.events, kafkaEvent)
	log.Printf("Published TransactionProcessedEvent: %s for customer %s", event.EventID, event.CustomerID)

	return nil
}

func (ep *InMemoryEventPublisher) PublishPointsEarned(ctx context.Context, event *models.PointsEarnedEvent) error {
	ep.mu.Lock()
	defer ep.mu.Unlock()

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	kafkaEvent := Event{
		Topic: "points-earned",
		Key:   event.CustomerID,
		Value: eventJSON,
		Headers: map[string]string{
			"event-type": "points-earned",
			"version":    "v1",
		},
		Timestamp: event.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
	}

	ep.events = append(ep.events, kafkaEvent)
	log.Printf("Published PointsEarnedEvent: %s for customer %s, points: %d", event.EventID, event.CustomerID, event.PointsEarned)

	return nil
}

func (ep *InMemoryEventPublisher) PublishTierChanged(ctx context.Context, event *models.TierChangedEvent) error {
	ep.mu.Lock()
	defer ep.mu.Unlock()

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	kafkaEvent := Event{
		Topic: "tier-changed",
		Key:   event.CustomerID,
		Value: eventJSON,
		Headers: map[string]string{
			"event-type": "tier-changed",
			"version":    "v1",
		},
		Timestamp: event.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
	}

	ep.events = append(ep.events, kafkaEvent)
	log.Printf("Published TierChangedEvent: %s for customer %s, %s -> %s", event.EventID, event.CustomerID, event.PreviousTier, event.NewTier)

	return nil
}

func (ep *InMemoryEventPublisher) GetEvents() []Event {
	ep.mu.RLock()
	defer ep.mu.RUnlock()

	// Return copy of events
	events := make([]Event, len(ep.events))
	copy(events, ep.events)
	return events
}

func (ep *InMemoryEventPublisher) GetEventsByTopic(topic string) []Event {
	ep.mu.RLock()
	defer ep.mu.RUnlock()

	var filteredEvents []Event
	for _, event := range ep.events {
		if event.Topic == topic {
			filteredEvents = append(filteredEvents, event)
		}
	}
	return filteredEvents
}

func (ep *InMemoryEventPublisher) Clear() {
	ep.mu.Lock()
	defer ep.mu.Unlock()

	ep.events = make([]Event, 0)
}