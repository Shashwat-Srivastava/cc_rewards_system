# Rewards Engine - Low Level Design

## Overview
The Rewards Engine is the foundational unit responsible for real-time transaction processing, point calculation, category management, and tier progression. This LLD defines tactical components, data models, API contracts, and implementation specifications using Go best practices.

## Performance Benchmarks

### Target Performance Metrics
- **Transaction Processing**: < 50ms P95 latency, 50,000 TPS throughput
- **Point Calculation**: < 10ms P95 latency, 100,000 calculations/second
- **API Queries**: < 100ms P95 latency, 10,000 concurrent requests
- **Memory Usage**: < 100MB per service instance
- **Database Queries**: < 5ms P95 latency for reads, < 20ms for writes
- **Event Publishing**: < 2ms P95 latency, 200,000 events/second

### Load Testing Scenarios
- **Peak Transaction Load**: 50K TPS for 10 minutes
- **Sustained Load**: 25K TPS for 2 hours
- **Burst Load**: 100K TPS for 30 seconds
- **Memory Stress**: 1M concurrent point calculations

## Data Models

### Core Domain Entities

```go
// Transaction represents a customer purchase transaction
type Transaction struct {
    ID              string    `json:"id" db:"id" validate:"required,uuid"`
    CustomerID      string    `json:"customer_id" db:"customer_id" validate:"required,uuid"`
    MerchantID      string    `json:"merchant_id" db:"merchant_id" validate:"required"`
    Amount          float64   `json:"amount" db:"amount" validate:"required,gt=0"`
    Currency        string    `json:"currency" db:"currency" validate:"required,len=3"`
    CategoryID      string    `json:"category_id" db:"category_id" validate:"required"`
    Timestamp       time.Time `json:"timestamp" db:"timestamp" validate:"required"`
    Status          string    `json:"status" db:"status" validate:"required,oneof=pending processed failed"`
    ExternalTxnID   string    `json:"external_txn_id" db:"external_txn_id" validate:"required"`
    Metadata        string    `json:"metadata" db:"metadata"` // JSON string
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// PointsCalculation represents the result of point calculation
type PointsCalculation struct {
    ID              string    `json:"id" db:"id" validate:"required,uuid"`
    TransactionID   string    `json:"transaction_id" db:"transaction_id" validate:"required,uuid"`
    CustomerID      string    `json:"customer_id" db:"customer_id" validate:"required,uuid"`
    BasePoints      int       `json:"base_points" db:"base_points" validate:"gte=0"`
    CategoryBonus   int       `json:"category_bonus" db:"category_bonus" validate:"gte=0"`
    TierBonus       int       `json:"tier_bonus" db:"tier_bonus" validate:"gte=0"`
    PromoBonus      int       `json:"promo_bonus" db:"promo_bonus" validate:"gte=0"`
    TotalPoints     int       `json:"total_points" db:"total_points" validate:"gte=0"`
    Multiplier      float64   `json:"multiplier" db:"multiplier" validate:"gte=1"`
    CalculatedAt    time.Time `json:"calculated_at" db:"calculated_at"`
}

// Category represents spending categories with multipliers
type Category struct {
    ID              string    `json:"id" db:"id" validate:"required"`
    Name            string    `json:"name" db:"name" validate:"required,min=2,max=50"`
    Description     string    `json:"description" db:"description" validate:"max=200"`
    BaseMultiplier  float64   `json:"base_multiplier" db:"base_multiplier" validate:"gte=1,lte=10"`
    BonusMultiplier float64   `json:"bonus_multiplier" db:"bonus_multiplier" validate:"gte=1,lte=20"`
    IsBonusActive   bool      `json:"is_bonus_active" db:"is_bonus_active"`
    BonusStartDate  time.Time `json:"bonus_start_date" db:"bonus_start_date"`
    BonusEndDate    time.Time `json:"bonus_end_date" db:"bonus_end_date"`
    IsActive        bool      `json:"is_active" db:"is_active"`
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// CustomerTier represents customer tier information
type CustomerTier struct {
    ID              string    `json:"id" db:"id" validate:"required,uuid"`
    CustomerID      string    `json:"customer_id" db:"customer_id" validate:"required,uuid"`
    TierID          string    `json:"tier_id" db:"tier_id" validate:"required"`
    CurrentSpend    float64   `json:"current_spend" db:"current_spend" validate:"gte=0"`
    QualifyingSpend float64   `json:"qualifying_spend" db:"qualifying_spend" validate:"gte=0"`
    TierStartDate   time.Time `json:"tier_start_date" db:"tier_start_date"`
    TierEndDate     time.Time `json:"tier_end_date" db:"tier_end_date"`
    IsActive        bool      `json:"is_active" db:"is_active"`
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// Tier represents tier configuration
type Tier struct {
    ID              string  `json:"id" db:"id" validate:"required"`
    Name            string  `json:"name" db:"name" validate:"required,min=2,max=30"`
    Description     string  `json:"description" db:"description" validate:"max=200"`
    MinSpend        float64 `json:"min_spend" db:"min_spend" validate:"gte=0"`
    MaxSpend        float64 `json:"max_spend" db:"max_spend" validate:"gte=0"`
    PointsMultiplier float64 `json:"points_multiplier" db:"points_multiplier" validate:"gte=1,lte=5"`
    BonusMultiplier float64 `json:"bonus_multiplier" db:"bonus_multiplier" validate:"gte=1,lte=3"`
    Priority        int     `json:"priority" db:"priority" validate:"gte=1,lte=10"`
    IsActive        bool    `json:"is_active" db:"is_active"`
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// PointsLedger represents points balance and transactions
type PointsLedger struct {
    ID              string    `json:"id" db:"id" validate:"required,uuid"`
    CustomerID      string    `json:"customer_id" db:"customer_id" validate:"required,uuid"`
    TransactionType string    `json:"transaction_type" db:"transaction_type" validate:"required,oneof=earned redeemed expired adjusted"`
    Points          int       `json:"points" db:"points" validate:"required"`
    Balance         int       `json:"balance" db:"balance" validate:"gte=0"`
    ReferenceID     string    `json:"reference_id" db:"reference_id" validate:"required"`
    ReferenceType   string    `json:"reference_type" db:"reference_type" validate:"required,oneof=transaction redemption expiration adjustment"`
    ExpirationDate  time.Time `json:"expiration_date" db:"expiration_date"`
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
}
```

### Event Models

```go
// TransactionProcessedEvent published when transaction is processed
type TransactionProcessedEvent struct {
    EventID       string    `json:"event_id"`
    EventType     string    `json:"event_type"`
    Timestamp     time.Time `json:"timestamp"`
    CustomerID    string    `json:"customer_id"`
    TransactionID string    `json:"transaction_id"`
    Amount        float64   `json:"amount"`
    CategoryID    string    `json:"category_id"`
    PointsEarned  int       `json:"points_earned"`
    Version       string    `json:"version"`
}

// TierChangedEvent published when customer tier changes
type TierChangedEvent struct {
    EventID      string    `json:"event_id"`
    EventType    string    `json:"event_type"`
    Timestamp    time.Time `json:"timestamp"`
    CustomerID   string    `json:"customer_id"`
    PreviousTier string    `json:"previous_tier"`
    NewTier      string    `json:"new_tier"`
    QualifyingSpend float64 `json:"qualifying_spend"`
    Version      string    `json:"version"`
}

// PointsEarnedEvent published when points are calculated and added
type PointsEarnedEvent struct {
    EventID       string    `json:"event_id"`
    EventType     string    `json:"event_type"`
    Timestamp     time.Time `json:"timestamp"`
    CustomerID    string    `json:"customer_id"`
    TransactionID string    `json:"transaction_id"`
    PointsEarned  int       `json:"points_earned"`
    NewBalance    int       `json:"new_balance"`
    Version       string    `json:"version"`
}
```

## Repository Interfaces

### Go Repository Pattern Implementation

```go
// TransactionRepository interface for transaction data access
type TransactionRepository interface {
    Create(ctx context.Context, transaction *Transaction) error
    GetByID(ctx context.Context, id string) (*Transaction, error)
    GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*Transaction, error)
    Update(ctx context.Context, transaction *Transaction) error
    GetByExternalID(ctx context.Context, externalID string) (*Transaction, error)
}

// PointsCalculationRepository interface for points calculation data access
type PointsCalculationRepository interface {
    Create(ctx context.Context, calc *PointsCalculation) error
    GetByTransactionID(ctx context.Context, transactionID string) (*PointsCalculation, error)
    GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*PointsCalculation, error)
}

// CategoryRepository interface for category management
type CategoryRepository interface {
    GetAll(ctx context.Context) ([]*Category, error)
    GetByID(ctx context.Context, id string) (*Category, error)
    Create(ctx context.Context, category *Category) error
    Update(ctx context.Context, category *Category) error
    GetActiveBonusCategories(ctx context.Context) ([]*Category, error)
}

// TierRepository interface for tier management
type TierRepository interface {
    GetAll(ctx context.Context) ([]*Tier, error)
    GetByID(ctx context.Context, id string) (*Tier, error)
    GetBySpendAmount(ctx context.Context, spendAmount float64) (*Tier, error)
}

// CustomerTierRepository interface for customer tier tracking
type CustomerTierRepository interface {
    GetByCustomerID(ctx context.Context, customerID string) (*CustomerTier, error)
    Create(ctx context.Context, customerTier *CustomerTier) error
    Update(ctx context.Context, customerTier *CustomerTier) error
    UpdateSpend(ctx context.Context, customerID string, additionalSpend float64) error
}

// PointsLedgerRepository interface for points balance management
type PointsLedgerRepository interface {
    Create(ctx context.Context, ledger *PointsLedger) error
    GetBalance(ctx context.Context, customerID string) (int, error)
    GetHistory(ctx context.Context, customerID string, limit, offset int) ([]*PointsLedger, error)
    UpdateBalance(ctx context.Context, customerID string, points int, txnType, refID, refType string) error
}
```

### In-Memory Repository Implementations

```go
// InMemoryTransactionRepository implements TransactionRepository
type InMemoryTransactionRepository struct {
    mu           sync.RWMutex
    transactions map[string]*Transaction
    byCustomer   map[string][]*Transaction
    byExternal   map[string]*Transaction
}

func NewInMemoryTransactionRepository() *InMemoryTransactionRepository {
    return &InMemoryTransactionRepository{
        transactions: make(map[string]*Transaction),
        byCustomer:   make(map[string][]*Transaction),
        byExternal:   make(map[string]*Transaction),
    }
}

func (r *InMemoryTransactionRepository) Create(ctx context.Context, transaction *Transaction) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    
    transaction.CreatedAt = time.Now()
    transaction.UpdatedAt = time.Now()
    
    r.transactions[transaction.ID] = transaction
    r.byCustomer[transaction.CustomerID] = append(r.byCustomer[transaction.CustomerID], transaction)
    r.byExternal[transaction.ExternalTxnID] = transaction
    
    return nil
}

func (r *InMemoryTransactionRepository) GetByID(ctx context.Context, id string) (*Transaction, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    transaction, exists := r.transactions[id]
    if !exists {
        return nil, fmt.Errorf("transaction not found: %s", id)
    }
    
    return transaction, nil
}
```

## Service Layer Architecture

### Core Services with Go Patterns

```go
// TransactionProcessor handles transaction processing workflow
type TransactionProcessor struct {
    transactionRepo TransactionRepository
    pointsCalc      PointsCalculationService
    tierMgmt        TierManagementService
    pointsLedger    PointsLedgerService
    eventPublisher  EventPublisher
    redis          *redis.Client
    logger         *slog.Logger
}

func NewTransactionProcessor(
    transactionRepo TransactionRepository,
    pointsCalc PointsCalculationService,
    tierMgmt TierManagementService,
    pointsLedger PointsLedgerService,
    eventPublisher EventPublisher,
    redis *redis.Client,
    logger *slog.Logger,
) *TransactionProcessor {
    return &TransactionProcessor{
        transactionRepo: transactionRepo,
        pointsCalc:      pointsCalc,
        tierMgmt:        tierMgmt,
        pointsLedger:    pointsLedger,
        eventPublisher:  eventPublisher,
        redis:          redis,
        logger:         logger,
    }
}

// ProcessTransaction implements the main transaction processing workflow
func (tp *TransactionProcessor) ProcessTransaction(ctx context.Context, transaction *Transaction) error {
    // Idempotency check using Redis
    lockKey := fmt.Sprintf("txn_lock:%s", transaction.ExternalTxnID)
    acquired, err := tp.redis.SetNX(ctx, lockKey, "processing", 5*time.Minute).Result()
    if err != nil {
        return fmt.Errorf("failed to acquire lock: %w", err)
    }
    if !acquired {
        return fmt.Errorf("transaction already being processed: %s", transaction.ExternalTxnID)
    }
    defer tp.redis.Del(ctx, lockKey)
    
    // Check if already processed
    if existing, _ := tp.transactionRepo.GetByExternalID(ctx, transaction.ExternalTxnID); existing != nil {
        return nil // Already processed
    }
    
    // Validate transaction
    if err := tp.validateTransaction(transaction); err != nil {
        return fmt.Errorf("transaction validation failed: %w", err)
    }
    
    // Store transaction
    transaction.Status = "processing"
    if err := tp.transactionRepo.Create(ctx, transaction); err != nil {
        return fmt.Errorf("failed to store transaction: %w", err)
    }
    
    // Process asynchronously for performance
    go tp.processTransactionAsync(context.Background(), transaction)
    
    return nil
}

func (tp *TransactionProcessor) processTransactionAsync(ctx context.Context, transaction *Transaction) {
    defer func() {
        if r := recover(); r != nil {
            tp.logger.Error("panic in async processing", "error", r, "transaction_id", transaction.ID)
        }
    }()
    
    // Calculate points
    pointsCalc, err := tp.pointsCalc.CalculatePoints(ctx, transaction)
    if err != nil {
        tp.logger.Error("points calculation failed", "error", err, "transaction_id", transaction.ID)
        tp.updateTransactionStatus(ctx, transaction.ID, "failed")
        return
    }
    
    // Update points ledger
    if err := tp.pointsLedger.AddPoints(ctx, transaction.CustomerID, pointsCalc.TotalPoints, transaction.ID, "transaction"); err != nil {
        tp.logger.Error("points ledger update failed", "error", err, "transaction_id", transaction.ID)
        tp.updateTransactionStatus(ctx, transaction.ID, "failed")
        return
    }
    
    // Update tier if needed
    if err := tp.tierMgmt.UpdateCustomerSpend(ctx, transaction.CustomerID, transaction.Amount); err != nil {
        tp.logger.Error("tier update failed", "error", err, "transaction_id", transaction.ID)
        // Don't fail transaction for tier update errors
    }
    
    // Update transaction status
    tp.updateTransactionStatus(ctx, transaction.ID, "processed")
    
    // Publish events
    tp.publishTransactionEvents(ctx, transaction, pointsCalc)
}
```

### Points Calculation Service with Strategy Pattern

```go
// PointsCalculationStrategy interface for different calculation strategies
type PointsCalculationStrategy interface {
    Calculate(ctx context.Context, transaction *Transaction, category *Category, tier *Tier) (*PointsCalculation, error)
}

// StandardPointsCalculationStrategy implements standard points calculation
type StandardPointsCalculationStrategy struct{}

func (s *StandardPointsCalculationStrategy) Calculate(ctx context.Context, transaction *Transaction, category *Category, tier *Tier) (*PointsCalculation, error) {
    basePoints := int(transaction.Amount) // 1 point per dollar
    
    // Apply category multiplier
    categoryBonus := int(float64(basePoints) * (category.BaseMultiplier - 1))
    if category.IsBonusActive {
        categoryBonus = int(float64(basePoints) * (category.BonusMultiplier - 1))
    }
    
    // Apply tier multiplier
    tierBonus := int(float64(basePoints) * (tier.PointsMultiplier - 1))
    
    totalPoints := basePoints + categoryBonus + tierBonus
    
    return &PointsCalculation{
        ID:            uuid.New().String(),
        TransactionID: transaction.ID,
        CustomerID:    transaction.CustomerID,
        BasePoints:    basePoints,
        CategoryBonus: categoryBonus,
        TierBonus:     tierBonus,
        TotalPoints:   totalPoints,
        Multiplier:    category.BaseMultiplier * tier.PointsMultiplier,
        CalculatedAt:  time.Now(),
    }, nil
}

// PointsCalculationService handles points calculation logic
type PointsCalculationService struct {
    strategy     PointsCalculationStrategy
    categoryRepo CategoryRepository
    tierRepo     TierRepository
    customerTierRepo CustomerTierRepository
    calculationRepo PointsCalculationRepository
}

func (pcs *PointsCalculationService) CalculatePoints(ctx context.Context, transaction *Transaction) (*PointsCalculation, error) {
    // Get category
    category, err := pcs.categoryRepo.GetByID(ctx, transaction.CategoryID)
    if err != nil {
        return nil, fmt.Errorf("failed to get category: %w", err)
    }
    
    // Get customer tier
    customerTier, err := pcs.customerTierRepo.GetByCustomerID(ctx, transaction.CustomerID)
    if err != nil {
        return nil, fmt.Errorf("failed to get customer tier: %w", err)
    }
    
    // Get tier details
    tier, err := pcs.tierRepo.GetByID(ctx, customerTier.TierID)
    if err != nil {
        return nil, fmt.Errorf("failed to get tier: %w", err)
    }
    
    // Calculate points using strategy
    calculation, err := pcs.strategy.Calculate(ctx, transaction, category, tier)
    if err != nil {
        return nil, fmt.Errorf("points calculation failed: %w", err)
    }
    
    // Store calculation
    if err := pcs.calculationRepo.Create(ctx, calculation); err != nil {
        return nil, fmt.Errorf("failed to store calculation: %w", err)
    }
    
    return calculation, nil
}
```

## API Contracts

### REST API Endpoints

```go
// TransactionRequest represents incoming transaction data
type TransactionRequest struct {
    CustomerID    string  `json:"customer_id" validate:"required,uuid"`
    MerchantID    string  `json:"merchant_id" validate:"required"`
    Amount        float64 `json:"amount" validate:"required,gt=0"`
    Currency      string  `json:"currency" validate:"required,len=3"`
    CategoryID    string  `json:"category_id" validate:"required"`
    ExternalTxnID string  `json:"external_txn_id" validate:"required"`
    Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// TransactionResponse represents transaction processing response
type TransactionResponse struct {
    TransactionID string    `json:"transaction_id"`
    Status        string    `json:"status"`
    Message       string    `json:"message"`
    ProcessedAt   time.Time `json:"processed_at"`
}

// PointsBalanceResponse represents customer points balance
type PointsBalanceResponse struct {
    CustomerID    string `json:"customer_id"`
    CurrentBalance int   `json:"current_balance"`
    LifetimeEarned int   `json:"lifetime_earned"`
    LifetimeRedeemed int `json:"lifetime_redeemed"`
    TierName      string `json:"tier_name"`
    NextTierSpend float64 `json:"next_tier_spend"`
}

// API Handler with Gin framework
type TransactionHandler struct {
    processor *TransactionProcessor
    validator *validator.Validate
}

func (h *TransactionHandler) ProcessTransaction(c *gin.Context) {
    var req TransactionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
        return
    }
    
    if err := h.validator.Struct(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    transaction := &Transaction{
        ID:            uuid.New().String(),
        CustomerID:    req.CustomerID,
        MerchantID:    req.MerchantID,
        Amount:        req.Amount,
        Currency:      req.Currency,
        CategoryID:    req.CategoryID,
        ExternalTxnID: req.ExternalTxnID,
        Timestamp:     time.Now(),
        Status:        "pending",
    }
    
    if req.Metadata != nil {
        metadataJSON, _ := json.Marshal(req.Metadata)
        transaction.Metadata = string(metadataJSON)
    }
    
    if err := h.processor.ProcessTransaction(c.Request.Context(), transaction); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "processing failed"})
        return
    }
    
    c.JSON(http.StatusAccepted, TransactionResponse{
        TransactionID: transaction.ID,
        Status:        "accepted",
        Message:       "Transaction accepted for processing",
        ProcessedAt:   time.Now(),
    })
}
```

## Sequence Diagrams

### Transaction Processing Workflow

```
Client -> API Gateway: POST /transactions
API Gateway -> Transaction Handler: ProcessTransaction()
Transaction Handler -> Transaction Processor: ProcessTransaction()
Transaction Processor -> Redis: Check idempotency
Redis -> Transaction Processor: Lock acquired
Transaction Processor -> Transaction Repository: Create()
Transaction Repository -> Transaction Processor: Success
Transaction Processor -> Client: 202 Accepted

# Async Processing
Transaction Processor -> Points Calculation Service: CalculatePoints()
Points Calculation Service -> Category Repository: GetByID()
Category Repository -> Points Calculation Service: Category data
Points Calculation Service -> Customer Tier Repository: GetByCustomerID()
Customer Tier Repository -> Points Calculation Service: Tier data
Points Calculation Service -> Tier Repository: GetByID()
Tier Repository -> Points Calculation Service: Tier details
Points Calculation Service -> Strategy: Calculate()
Strategy -> Points Calculation Service: Points calculation
Points Calculation Service -> Points Calculation Repository: Create()
Points Calculation Repository -> Points Calculation Service: Success

Transaction Processor -> Points Ledger Service: AddPoints()
Points Ledger Service -> Points Ledger Repository: UpdateBalance()
Points Ledger Repository -> Points Ledger Service: Success

Transaction Processor -> Tier Management Service: UpdateCustomerSpend()
Tier Management Service -> Customer Tier Repository: UpdateSpend()
Customer Tier Repository -> Tier Management Service: Success

Transaction Processor -> Event Publisher: PublishEvents()
Event Publisher -> Kafka: TransactionProcessedEvent
Event Publisher -> Kafka: PointsEarnedEvent
Event Publisher -> Kafka: TierChangedEvent (if applicable)
```

### Points Balance Query Workflow

```
Client -> API Gateway: GET /customers/{id}/points
API Gateway -> Points Handler: GetPointsBalance()
Points Handler -> Points Ledger Service: GetBalance()
Points Ledger Service -> Points Ledger Repository: GetBalance()
Points Ledger Repository -> Points Ledger Service: Balance data
Points Ledger Service -> Customer Tier Repository: GetByCustomerID()
Customer Tier Repository -> Points Ledger Service: Tier data
Points Ledger Service -> Tier Repository: GetByID()
Tier Repository -> Points Ledger Service: Tier details
Points Ledger Service -> Points Handler: Balance response
Points Handler -> Client: 200 OK with balance data
```

## Event Publishing

### Kafka Event Publisher Implementation

```go
// EventPublisher interface for publishing domain events
type EventPublisher interface {
    PublishTransactionProcessed(ctx context.Context, event *TransactionProcessedEvent) error
    PublishPointsEarned(ctx context.Context, event *PointsEarnedEvent) error
    PublishTierChanged(ctx context.Context, event *TierChangedEvent) error
}

// KafkaEventPublisher implements EventPublisher using Kafka
type KafkaEventPublisher struct {
    writer *kafka.Writer
    logger *slog.Logger
}

func NewKafkaEventPublisher(brokers []string, logger *slog.Logger) *KafkaEventPublisher {
    return &KafkaEventPublisher{
        writer: &kafka.Writer{
            Addr:         kafka.TCP(brokers...),
            Balancer:     &kafka.LeastBytes{},
            RequiredAcks: kafka.RequireOne,
            Async:        true, // For performance
        },
        logger: logger,
    }
}

func (kep *KafkaEventPublisher) PublishTransactionProcessed(ctx context.Context, event *TransactionProcessedEvent) error {
    eventJSON, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    message := kafka.Message{
        Topic: "transaction-processed",
        Key:   []byte(event.CustomerID),
        Value: eventJSON,
        Headers: []kafka.Header{
            {Key: "event-type", Value: []byte("transaction-processed")},
            {Key: "version", Value: []byte("v1")},
        },
    }
    
    return kep.writer.WriteMessages(ctx, message)
}
```

## Configuration Management

### Environment-based Configuration

```go
// Config represents application configuration
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    Kafka    KafkaConfig    `mapstructure:"kafka"`
    Business BusinessConfig `mapstructure:"business"`
}

type ServerConfig struct {
    Port         int           `mapstructure:"port" default:"8080"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout" default:"30s"`
    WriteTimeout time.Duration `mapstructure:"write_timeout" default:"30s"`
    IdleTimeout  time.Duration `mapstructure:"idle_timeout" default:"120s"`
}

type DatabaseConfig struct {
    Host         string `mapstructure:"host" default:"localhost"`
    Port         int    `mapstructure:"port" default:"5432"`
    Database     string `mapstructure:"database" default:"rewards"`
    Username     string `mapstructure:"username" default:"rewards_user"`
    Password     string `mapstructure:"password"`
    MaxOpenConns int    `mapstructure:"max_open_conns" default:"25"`
    MaxIdleConns int    `mapstructure:"max_idle_conns" default:"5"`
}

type BusinessConfig struct {
    BasePointsRate      float64       `mapstructure:"base_points_rate" default:"1.0"`
    PointsExpiryMonths  int           `mapstructure:"points_expiry_months" default:"24"`
    TierEvaluationCycle time.Duration `mapstructure:"tier_evaluation_cycle" default:"24h"`
}

// Configuration loading with Viper
func LoadConfig() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath("./config")
    viper.AddConfigPath(".")
    
    viper.AutomaticEnv()
    viper.SetEnvPrefix("REWARDS")
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    
    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return nil, fmt.Errorf("failed to read config file: %w", err)
        }
    }
    
    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }
    
    return &config, nil
}
```

## Error Handling

### Comprehensive Error Strategy

```go
// Domain-specific error types
type DomainError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func (e *DomainError) Error() string {
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Predefined error codes
var (
    ErrTransactionNotFound     = &DomainError{Code: "TXN_NOT_FOUND", Message: "Transaction not found"}
    ErrInvalidTransactionData  = &DomainError{Code: "TXN_INVALID_DATA", Message: "Invalid transaction data"}
    ErrDuplicateTransaction    = &DomainError{Code: "TXN_DUPLICATE", Message: "Duplicate transaction"}
    ErrInsufficientPoints      = &DomainError{Code: "POINTS_INSUFFICIENT", Message: "Insufficient points balance"}
    ErrCategoryNotFound        = &DomainError{Code: "CAT_NOT_FOUND", Message: "Category not found"}
    ErrTierCalculationFailed   = &DomainError{Code: "TIER_CALC_FAILED", Message: "Tier calculation failed"}
)

// Error handling middleware
func ErrorHandlingMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        
        if len(c.Errors) > 0 {
            err := c.Errors.Last().Err
            
            switch e := err.(type) {
            case *DomainError:
                c.JSON(http.StatusBadRequest, gin.H{
                    "error": gin.H{
                        "code":    e.Code,
                        "message": e.Message,
                        "details": e.Details,
                    },
                })
            case *validator.ValidationErrors:
                c.JSON(http.StatusBadRequest, gin.H{
                    "error": gin.H{
                        "code":    "VALIDATION_FAILED",
                        "message": "Request validation failed",
                        "details": formatValidationErrors(*e),
                    },
                })
            default:
                c.JSON(http.StatusInternalServerError, gin.H{
                    "error": gin.H{
                        "code":    "INTERNAL_ERROR",
                        "message": "Internal server error",
                    },
                })
            }
        }
    }
}
```

## Testing Strategy

### Unit Testing Structure

```go
// Transaction processor unit tests
func TestTransactionProcessor_ProcessTransaction(t *testing.T) {
    tests := []struct {
        name        string
        transaction *Transaction
        setupMocks  func(*mocks.TransactionRepository, *mocks.PointsCalculationService)
        wantErr     bool
        errCode     string
    }{
        {
            name: "successful_processing",
            transaction: &Transaction{
                ID:            "txn-123",
                CustomerID:    "cust-456",
                Amount:        100.00,
                CategoryID:    "dining",
                ExternalTxnID: "ext-789",
            },
            setupMocks: func(repo *mocks.TransactionRepository, calc *mocks.PointsCalculationService) {
                repo.On("GetByExternalID", mock.Anything, "ext-789").Return(nil, nil)
                repo.On("Create", mock.Anything, mock.AnythingOfType("*Transaction")).Return(nil)
                calc.On("CalculatePoints", mock.Anything, mock.AnythingOfType("*Transaction")).Return(&PointsCalculation{
                    TotalPoints: 100,
                }, nil)
            },
            wantErr: false,
        },
        {
            name: "duplicate_transaction",
            transaction: &Transaction{
                ExternalTxnID: "ext-duplicate",
            },
            setupMocks: func(repo *mocks.TransactionRepository, calc *mocks.PointsCalculationService) {
                repo.On("GetByExternalID", mock.Anything, "ext-duplicate").Return(&Transaction{}, nil)
            },
            wantErr: false, // Should not error for duplicates
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup mocks
            mockRepo := &mocks.TransactionRepository{}
            mockCalc := &mocks.PointsCalculationService{}
            mockTier := &mocks.TierManagementService{}
            mockLedger := &mocks.PointsLedgerService{}
            mockPublisher := &mocks.EventPublisher{}
            mockRedis := &mocks.RedisClient{}
            
            tt.setupMocks(mockRepo, mockCalc)
            
            processor := NewTransactionProcessor(mockRepo, mockCalc, mockTier, mockLedger, mockPublisher, mockRedis, slog.Default())
            
            err := processor.ProcessTransaction(context.Background(), tt.transaction)
            
            if tt.wantErr {
                assert.Error(t, err)
                if tt.errCode != "" {
                    var domainErr *DomainError
                    assert.True(t, errors.As(err, &domainErr))
                    assert.Equal(t, tt.errCode, domainErr.Code)
                }
            } else {
                assert.NoError(t, err)
            }
            
            mockRepo.AssertExpectations(t)
            mockCalc.AssertExpectations(t)
        })
    }
}

// Benchmark tests for performance validation
func BenchmarkTransactionProcessor_ProcessTransaction(b *testing.B) {
    processor := setupBenchmarkProcessor()
    transaction := &Transaction{
        ID:            "bench-txn",
        CustomerID:    "bench-customer",
        Amount:        100.00,
        CategoryID:    "dining",
        ExternalTxnID: "bench-external",
    }
    
    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            transaction.ExternalTxnID = fmt.Sprintf("bench-%d", rand.Int())
            processor.ProcessTransaction(context.Background(), transaction)
        }
    })
}
```

## Deployment Configuration

### Docker Configuration

```dockerfile
# Multi-stage build for optimal image size
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o rewards-engine ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/rewards-engine .
COPY --from=builder /app/config ./config

EXPOSE 8080
CMD ["./rewards-engine"]
```

### Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rewards-engine
  namespace: loyalty-program
spec:
  replicas: 3
  selector:
    matchLabels:
      app: rewards-engine
  template:
    metadata:
      labels:
        app: rewards-engine
    spec:
      containers:
      - name: rewards-engine
        image: rewards-engine:latest
        ports:
        - containerPort: 8080
        env:
        - name: REWARDS_DATABASE_HOST
          value: "postgresql-service"
        - name: REWARDS_REDIS_HOST
          value: "redis-service"
        - name: REWARDS_KAFKA_BROKERS
          value: "kafka-service:9092"
        resources:
          requests:
            memory: "64Mi"
            cpu: "50m"
          limits:
            memory: "128Mi"
            cpu: "200m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```

## Monitoring & Observability

### Metrics Collection

```go
// Prometheus metrics
var (
    transactionProcessedTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "transactions_processed_total",
            Help: "Total number of transactions processed",
        },
        []string{"status", "category"},
    )
    
    transactionProcessingDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "transaction_processing_duration_seconds",
            Help:    "Time spent processing transactions",
            Buckets: prometheus.DefBuckets,
        },
        []string{"category"},
    )
    
    pointsCalculationDuration = prometheus.NewHistogram(
        prometheus.HistogramOpts{
            Name:    "points_calculation_duration_seconds",
            Help:    "Time spent calculating points",
            Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1},
        },
    )
)

// Metrics middleware
func MetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        duration := time.Since(start)
        
        status := strconv.Itoa(c.Writer.Status())
        transactionProcessedTotal.WithLabelValues(status, "api").Inc()
        transactionProcessingDuration.WithLabelValues("api").Observe(duration.Seconds())
    }
}
```

This comprehensive LLD provides the tactical implementation details for the Rewards Engine with Go best practices, detailed sequence diagrams, specific performance benchmarks, and complete code structures ready for implementation.