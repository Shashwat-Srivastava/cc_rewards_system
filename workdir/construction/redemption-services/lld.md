# Redemption Services - Low Level Design

## Overview
Redemption Services manages reward catalog, processes redemption requests, handles inventory, and integrates with fulfillment partners. Implements order state machine for reliable processing.

## Performance Benchmarks
- **Redemption Processing**: < 100ms P95 latency, 5,000 redemptions/hour
- **Catalog Queries**: < 50ms P95 latency, 20,000 requests/second
- **Inventory Updates**: < 10ms P95 latency
- **Memory Usage**: < 120MB per service instance

## Data Models

```go
// RewardItem represents items in redemption catalog
type RewardItem struct {
    ID              string    `json:"id" validate:"required"`
    Name            string    `json:"name" validate:"required,min=2"`
    Description     string    `json:"description" validate:"max=500"`
    Category        string    `json:"category" validate:"required"`
    PointsCost      int       `json:"points_cost" validate:"required,gt=0"`
    CashValue       float64   `json:"cash_value" validate:"gte=0"`
    InventoryCount  int       `json:"inventory_count" validate:"gte=0"`
    IsActive        bool      `json:"is_active"`
    ImageURL        string    `json:"image_url" validate:"url"`
    PartnerID       string    `json:"partner_id"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

// RedemptionOrder represents customer redemption request
type RedemptionOrder struct {
    ID              string    `json:"id" validate:"required,uuid"`
    CustomerID      string    `json:"customer_id" validate:"required,uuid"`
    RewardItemID    string    `json:"reward_item_id" validate:"required"`
    Quantity        int       `json:"quantity" validate:"required,gt=0"`
    TotalPointsCost int       `json:"total_points_cost" validate:"required,gt=0"`
    Status          string    `json:"status" validate:"required,oneof=pending confirmed processing fulfilled cancelled"`
    ShippingAddress Address   `json:"shipping_address"`
    TrackingNumber  string    `json:"tracking_number"`
    FulfillmentID   string    `json:"fulfillment_id"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

// Address for shipping information
type Address struct {
    Street1  string `json:"street1" validate:"required"`
    Street2  string `json:"street2"`
    City     string `json:"city" validate:"required"`
    State    string `json:"state" validate:"required"`
    ZipCode  string `json:"zip_code" validate:"required"`
    Country  string `json:"country" validate:"required"`
}
```

## Service Layer

```go
// RedemptionService handles redemption workflow
type RedemptionService struct {
    orderRepo       RedemptionOrderRepository
    catalogRepo     RewardCatalogRepository
    inventoryRepo   InventoryRepository
    pointsClient    PointsServiceClient
    fulfillmentClient FulfillmentClient
    eventPublisher  EventPublisher
}

func (rs *RedemptionService) ProcessRedemption(ctx context.Context, req *RedemptionRequest) (*RedemptionOrder, error) {
    // Validate points balance
    if !rs.pointsClient.HasSufficientPoints(ctx, req.CustomerID, req.TotalPointsCost) {
        return nil, ErrInsufficientPoints
    }
    
    // Reserve inventory
    if err := rs.inventoryRepo.ReserveItems(ctx, req.RewardItemID, req.Quantity); err != nil {
        return nil, fmt.Errorf("inventory reservation failed: %w", err)
    }
    
    // Create order
    order := &RedemptionOrder{
        ID:              uuid.New().String(),
        CustomerID:      req.CustomerID,
        RewardItemID:    req.RewardItemID,
        Quantity:        req.Quantity,
        TotalPointsCost: req.TotalPointsCost,
        Status:          "pending",
        ShippingAddress: req.ShippingAddress,
        CreatedAt:       time.Now(),
    }
    
    if err := rs.orderRepo.Create(ctx, order); err != nil {
        rs.inventoryRepo.ReleaseReservation(ctx, req.RewardItemID, req.Quantity)
        return nil, fmt.Errorf("order creation failed: %w", err)
    }
    
    // Process asynchronously
    go rs.processOrderAsync(context.Background(), order)
    
    return order, nil
}

func (rs *RedemptionService) processOrderAsync(ctx context.Context, order *RedemptionOrder) {
    // Deduct points
    if err := rs.pointsClient.DeductPoints(ctx, order.CustomerID, order.TotalPointsCost, order.ID); err != nil {
        rs.updateOrderStatus(ctx, order.ID, "cancelled")
        rs.inventoryRepo.ReleaseReservation(ctx, order.RewardItemID, order.Quantity)
        return
    }
    
    // Submit to fulfillment partner
    fulfillmentID, err := rs.fulfillmentClient.SubmitOrder(ctx, order)
    if err != nil {
        rs.pointsClient.RefundPoints(ctx, order.CustomerID, order.TotalPointsCost, order.ID)
        rs.updateOrderStatus(ctx, order.ID, "cancelled")
        return
    }
    
    // Update order
    order.FulfillmentID = fulfillmentID
    order.Status = "confirmed"
    rs.orderRepo.Update(ctx, order)
    
    // Publish event
    rs.eventPublisher.PublishRedemptionProcessed(ctx, &RedemptionProcessedEvent{
        OrderID:    order.ID,
        CustomerID: order.CustomerID,
        PointsUsed: order.TotalPointsCost,
    })
}
```

## API Contracts

```go
type RedemptionHandler struct {
    service *RedemptionService
}

func (h *RedemptionHandler) ProcessRedemption(c *gin.Context) {
    var req RedemptionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    
    order, err := h.service.ProcessRedemption(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, order)
}

func (h *RedemptionHandler) GetCatalog(c *gin.Context) {
    category := c.Query("category")
    items, err := h.service.GetCatalogItems(c.Request.Context(), category)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load catalog"})
        return
    }
    c.JSON(http.StatusOK, items)
}
```

## Repository Interfaces

```go
type RedemptionOrderRepository interface {
    Create(ctx context.Context, order *RedemptionOrder) error
    GetByID(ctx context.Context, id string) (*RedemptionOrder, error)
    Update(ctx context.Context, order *RedemptionOrder) error
    GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*RedemptionOrder, error)
    GetByStatus(ctx context.Context, status string, limit int) ([]*RedemptionOrder, error)
}

type RewardCatalogRepository interface {
    GetAll(ctx context.Context) ([]*RewardItem, error)
    GetByID(ctx context.Context, id string) (*RewardItem, error)
    GetByCategory(ctx context.Context, category string) ([]*RewardItem, error)
    Create(ctx context.Context, item *RewardItem) error
    Update(ctx context.Context, item *RewardItem) error
}

type InventoryRepository interface {
    GetAvailableCount(ctx context.Context, itemID string) (int, error)
    ReserveItems(ctx context.Context, itemID string, quantity int) error
    ReleaseReservation(ctx context.Context, itemID string, quantity int) error
    UpdateInventory(ctx context.Context, itemID string, newCount int) error
}
```

## External Service Interfaces

```go
type FulfillmentClient interface {
    SubmitOrder(ctx context.Context, order *RedemptionOrder) (string, error)
    GetOrderStatus(ctx context.Context, fulfillmentID string) (string, error)
    CancelOrder(ctx context.Context, fulfillmentID string) error
}

type PointsServiceClient interface {
    GetBalance(ctx context.Context, customerID string) (int, error)
    HasSufficientPoints(ctx context.Context, customerID string, requiredPoints int) bool
    DeductPoints(ctx context.Context, customerID string, points int, referenceID string) error
    RefundPoints(ctx context.Context, customerID string, points int, referenceID string) error
}
```

## Missing Data Models

```go
type RedemptionRequest struct {
    CustomerID      string  `json:"customer_id" validate:"required,uuid"`
    RewardItemID    string  `json:"reward_item_id" validate:"required"`
    Quantity        int     `json:"quantity" validate:"required,gt=0"`
    TotalPointsCost int     `json:"total_points_cost" validate:"required,gt=0"`
    ShippingAddress Address `json:"shipping_address" validate:"required"`
}

type RedemptionProcessedEvent struct {
    EventID    string    `json:"event_id"`
    EventType  string    `json:"event_type"`
    Timestamp  time.Time `json:"timestamp"`
    OrderID    string    `json:"order_id"`
    CustomerID string    `json:"customer_id"`
    PointsUsed int       `json:"points_used"`
    Status     string    `json:"status"`
}
```

## Sequence Diagram - Redemption Processing

```
Client -> API: POST /redemptions
API -> Redemption Service: ProcessRedemption()
Redemption Service -> Points Client: HasSufficientPoints()
Points Client -> Redemption Service: true
Redemption Service -> Inventory Repo: ReserveItems()
Inventory Repo -> Redemption Service: Reserved
Redemption Service -> Order Repo: Create()
Order Repo -> Redemption Service: Order created
Redemption Service -> Client: 201 Created

# Async Processing
Redemption Service -> Points Client: DeductPoints()
Redemption Service -> Fulfillment Client: SubmitOrder()
Fulfillment Client -> Redemption Service: FulfillmentID
Redemption Service -> Order Repo: Update()
Redemption Service -> Event Publisher: RedemptionProcessed
```