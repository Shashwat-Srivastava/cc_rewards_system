# Standardized Event Schemas - Cross-Unit Integration

## Event Schema Standards

### Base Event Structure
```go
// BaseEvent standard fields for all events
type BaseEvent struct {
    EventID   string    `json:"event_id" validate:"required,uuid"`
    EventType string    `json:"event_type" validate:"required"`
    Version   string    `json:"version" validate:"required"`
    Timestamp time.Time `json:"timestamp" validate:"required"`
    Source    string    `json:"source" validate:"required"`
}
```

## Rewards Engine Events

### TransactionProcessedEvent
```go
type TransactionProcessedEvent struct {
    BaseEvent
    CustomerID    string  `json:"customer_id" validate:"required,uuid"`
    TransactionID string  `json:"transaction_id" validate:"required,uuid"`
    Amount        float64 `json:"amount" validate:"required,gt=0"`
    CategoryID    string  `json:"category_id" validate:"required"`
    PointsEarned  int     `json:"points_earned" validate:"gte=0"`
    TierID        string  `json:"tier_id"`
}
```

### PointsEarnedEvent
```go
type PointsEarnedEvent struct {
    BaseEvent
    CustomerID    string `json:"customer_id" validate:"required,uuid"`
    TransactionID string `json:"transaction_id" validate:"required,uuid"`
    PointsEarned  int    `json:"points_earned" validate:"required,gt=0"`
    NewBalance    int    `json:"new_balance" validate:"gte=0"`
    ExpirationDate time.Time `json:"expiration_date"`
}
```

### TierChangedEvent
```go
type TierChangedEvent struct {
    BaseEvent
    CustomerID      string  `json:"customer_id" validate:"required,uuid"`
    PreviousTier    string  `json:"previous_tier"`
    NewTier         string  `json:"new_tier" validate:"required"`
    QualifyingSpend float64 `json:"qualifying_spend" validate:"gte=0"`
    Benefits        []string `json:"benefits"`
}
```

## Event Publisher Interface
```go
type EventPublisher interface {
    PublishTransactionProcessed(ctx context.Context, event *TransactionProcessedEvent) error
    PublishPointsEarned(ctx context.Context, event *PointsEarnedEvent) error
    PublishTierChanged(ctx context.Context, event *TierChangedEvent) error
}

type EventConsumer interface {
    Subscribe(topic string) <-chan Event
    SubscribeWithHandler(topic string, handler EventHandler) error
    Close() error
}

type Event struct {
    Topic     string
    Key       []byte
    Value     []byte
    Headers   map[string]string
    Timestamp time.Time
}
```