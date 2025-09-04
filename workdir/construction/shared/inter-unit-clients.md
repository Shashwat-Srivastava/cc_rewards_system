# Inter-Unit Communication Clients

## Points Service Client (Used by Redemption Services)
```go
type PointsServiceClient interface {
    GetBalance(ctx context.Context, customerID string) (int, error)
    HasSufficientPoints(ctx context.Context, customerID string, requiredPoints int) bool
    DeductPoints(ctx context.Context, customerID string, points int, referenceID string) error
    RefundPoints(ctx context.Context, customerID string, points int, referenceID string) error
}

type HTTPPointsServiceClient struct {
    baseURL    string
    httpClient *http.Client
}

func (c *HTTPPointsServiceClient) GetBalance(ctx context.Context, customerID string) (int, error) {
    resp, err := c.httpClient.Get(fmt.Sprintf("%s/customers/%s/points", c.baseURL, customerID))
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var balance struct {
        Balance int `json:"current_balance"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&balance); err != nil {
        return 0, err
    }
    return balance.Balance, nil
}
```

## Customer Service Client (Used by Portal, Analytics)
```go
type CustomerServiceClient interface {
    GetProfile(ctx context.Context, customerID string) (*CustomerProfile, error)
    UpdateProfile(ctx context.Context, customerID string, profile *CustomerProfile) error
    GetTierInfo(ctx context.Context, customerID string) (*TierInfo, error)
}

type TierInfo struct {
    CurrentTier     string  `json:"current_tier"`
    CurrentSpend    float64 `json:"current_spend"`
    NextTierSpend   float64 `json:"next_tier_spend"`
    NextTierName    string  `json:"next_tier_name"`
}
```

## Analytics Service Client (Used by Portal, Engagement)
```go
type AnalyticsServiceClient interface {
    GetCustomerInsights(ctx context.Context, customerID string) (*CustomerInsight, error)
    GetRecommendations(ctx context.Context, customerID string) ([]*Recommendation, error)
    GetSpendingPattern(ctx context.Context, customerID string) (*SpendingPattern, error)
}
```

## Notification Service Client (Used by all units)
```go
type NotificationServiceClient interface {
    SendNotification(ctx context.Context, req *NotificationRequest) error
    SendBulkNotifications(ctx context.Context, reqs []*NotificationRequest) error
}

type NotificationRequest struct {
    CustomerID string            `json:"customer_id"`
    Channel    string            `json:"channel"`
    Subject    string            `json:"subject"`
    Content    string            `json:"content"`
    Metadata   map[string]string `json:"metadata"`
}
```