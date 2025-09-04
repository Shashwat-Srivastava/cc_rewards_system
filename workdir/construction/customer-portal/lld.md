# Customer Portal - Low Level Design

## Overview
Customer Portal provides web and mobile interfaces for customers to view balances, transaction history, tier status, and manage preferences. Built as Backend-for-Frontend (BFF) pattern with real-time updates.

## Performance Benchmarks
- **Dashboard Load**: < 200ms P95 latency, 5,000 concurrent users
- **Real-time Updates**: < 100ms WebSocket latency
- **API Queries**: < 150ms P95 latency, 10,000 requests/second
- **Memory Usage**: < 80MB per service instance

## Data Models

```go
// CustomerProfile aggregated customer data
type CustomerProfile struct {
    ID              string    `json:"id" validate:"required,uuid"`
    Email           string    `json:"email" validate:"required,email"`
    FirstName       string    `json:"first_name" validate:"required,min=2"`
    LastName        string    `json:"last_name" validate:"required,min=2"`
    Phone           string    `json:"phone" validate:"required"`
    TierName        string    `json:"tier_name"`
    PointsBalance   int       `json:"points_balance"`
    LifetimeSpend   float64   `json:"lifetime_spend"`
    NextTierSpend   float64   `json:"next_tier_spend"`
    JoinDate        time.Time `json:"join_date"`
    LastLoginAt     time.Time `json:"last_login_at"`
}

// DashboardData aggregated dashboard information
type DashboardData struct {
    Profile         CustomerProfile    `json:"profile"`
    RecentTransactions []TransactionSummary `json:"recent_transactions"`
    PointsActivity  []PointsActivity   `json:"points_activity"`
    TierProgress    TierProgress       `json:"tier_progress"`
    Recommendations []Recommendation   `json:"recommendations"`
}

// TransactionSummary simplified transaction view
type TransactionSummary struct {
    ID          string    `json:"id"`
    MerchantName string   `json:"merchant_name"`
    Amount      float64   `json:"amount"`
    Category    string    `json:"category"`
    PointsEarned int      `json:"points_earned"`
    Date        time.Time `json:"date"`
}
```

## Service Layer

```go
// CustomerPortalService main service for portal operations
type CustomerPortalService struct {
    customerRepo    CustomerRepository
    transactionRepo TransactionRepository
    pointsRepo      PointsRepository
    tierRepo        TierRepository
    cache          *redis.Client
    eventSub       EventSubscriber
}

func (cps *CustomerPortalService) GetDashboard(ctx context.Context, customerID string) (*DashboardData, error) {
    // Check cache first
    if cached := cps.getCachedDashboard(ctx, customerID); cached != nil {
        return cached, nil
    }
    
    // Aggregate data from multiple sources
    profile, _ := cps.getCustomerProfile(ctx, customerID)
    transactions, _ := cps.getRecentTransactions(ctx, customerID, 10)
    pointsActivity, _ := cps.getPointsActivity(ctx, customerID, 30)
    tierProgress, _ := cps.getTierProgress(ctx, customerID)
    
    dashboard := &DashboardData{
        Profile:         *profile,
        RecentTransactions: transactions,
        PointsActivity:  pointsActivity,
        TierProgress:    *tierProgress,
    }
    
    // Cache for 5 minutes
    cps.cacheDashboard(ctx, customerID, dashboard, 5*time.Minute)
    return dashboard, nil
}
```

## API Contracts

```go
// REST endpoints
type CustomerPortalHandler struct {
    service *CustomerPortalService
}

func (h *CustomerPortalHandler) GetDashboard(c *gin.Context) {
    customerID := c.Param("customerId")
    dashboard, err := h.service.GetDashboard(c.Request.Context(), customerID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load dashboard"})
        return
    }
    c.JSON(http.StatusOK, dashboard)
}

// WebSocket for real-time updates
type WebSocketHandler struct {
    hub *WebSocketHub
}

func (h *WebSocketHandler) HandleConnection(c *gin.Context) {
    customerID := c.Query("customer_id")
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        return
    }
    
    client := &Client{
        hub:        h.hub,
        conn:       conn,
        send:       make(chan []byte, 256),
        customerID: customerID,
    }
    
    h.hub.register <- client
    go client.writePump()
    go client.readPump()
}
```

## Repository Interfaces

```go
type CustomerRepository interface {
    GetByID(ctx context.Context, id string) (*CustomerProfile, error)
    Update(ctx context.Context, profile *CustomerProfile) error
    GetPreferences(ctx context.Context, customerID string) (*CustomerPreferences, error)
    UpdatePreferences(ctx context.Context, customerID string, prefs *CustomerPreferences) error
}

type TransactionRepository interface {
    GetRecentByCustomerID(ctx context.Context, customerID string, limit int) ([]*TransactionSummary, error)
    GetByDateRange(ctx context.Context, customerID string, start, end time.Time) ([]*TransactionSummary, error)
}

type PointsRepository interface {
    GetActivity(ctx context.Context, customerID string, days int) ([]*PointsActivity, error)
    GetBalance(ctx context.Context, customerID string) (int, error)
}

type TierRepository interface {
    GetProgress(ctx context.Context, customerID string) (*TierProgress, error)
    GetBenefits(ctx context.Context, tierID string) ([]*TierBenefit, error)
}
```

## Missing Data Models

```go
type PointsActivity struct {
    Date         time.Time `json:"date"`
    PointsEarned int       `json:"points_earned"`
    PointsUsed   int       `json:"points_used"`
    Balance      int       `json:"balance"`
    Source       string    `json:"source"`
}

type TierProgress struct {
    CurrentTier     string  `json:"current_tier"`
    CurrentSpend    float64 `json:"current_spend"`
    NextTierSpend   float64 `json:"next_tier_spend"`
    NextTierName    string  `json:"next_tier_name"`
    ProgressPercent float64 `json:"progress_percent"`
}

type CustomerPreferences struct {
    CustomerID           string   `json:"customer_id"`
    EmailNotifications   bool     `json:"email_notifications"`
    SMSNotifications     bool     `json:"sms_notifications"`
    PushNotifications    bool     `json:"push_notifications"`
    PreferredCategories  []string `json:"preferred_categories"`
    Language             string   `json:"language"`
    Timezone             string   `json:"timezone"`
}
```

## Sequence Diagram - Dashboard Load

```
Client -> API Gateway: GET /customers/{id}/dashboard
API Gateway -> Portal Handler: GetDashboard()
Portal Handler -> Portal Service: GetDashboard()
Portal Service -> Redis: Check cache
Redis -> Portal Service: Cache miss
Portal Service -> Customer Repo: GetProfile()
Portal Service -> Transaction Repo: GetRecent()
Portal Service -> Points Repo: GetActivity()
Portal Service -> Tier Repo: GetProgress()
Portal Service -> Redis: Cache dashboard
Portal Service -> Portal Handler: Dashboard data
Portal Handler -> Client: 200 OK with dashboard
```