# Analytics & Insights - Low Level Design

## Overview
Analytics & Insights processes transaction data, generates customer insights, provides recommendations, and creates business intelligence reports. Implements data pipeline with batch and real-time processing.

## Performance Benchmarks
- **Real-time Analytics**: < 500ms P95 latency for insights
- **Batch Processing**: 1M transactions/hour processing capacity
- **Recommendation Serving**: < 100ms P95 latency, 50,000 requests/second
- **Memory Usage**: < 200MB per service instance

## Data Models

```go
// CustomerInsight aggregated customer analytics
type CustomerInsight struct {
    CustomerID          string    `json:"customer_id" validate:"required,uuid"`
    TotalSpend          float64   `json:"total_spend"`
    AvgMonthlySpend     float64   `json:"avg_monthly_spend"`
    PreferredCategories []string  `json:"preferred_categories"`
    SpendingTrend       string    `json:"spending_trend"` // increasing, decreasing, stable
    RiskScore           float64   `json:"risk_score"` // churn prediction
    LifetimeValue       float64   `json:"lifetime_value"`
    LastAnalyzedAt      time.Time `json:"last_analyzed_at"`
}

// SpendingPattern customer spending behavior
type SpendingPattern struct {
    CustomerID      string             `json:"customer_id"`
    CategorySpend   map[string]float64 `json:"category_spend"`
    MonthlyTrend    []MonthlySpend     `json:"monthly_trend"`
    PeakSpendingDay string             `json:"peak_spending_day"`
    AvgTransactionSize float64         `json:"avg_transaction_size"`
}

// Recommendation personalized customer recommendation
type Recommendation struct {
    ID          string    `json:"id"`
    CustomerID  string    `json:"customer_id"`
    Type        string    `json:"type"` // category_bonus, tier_upgrade, redemption
    Title       string    `json:"title"`
    Description string    `json:"description"`
    ActionURL   string    `json:"action_url"`
    Priority    int       `json:"priority"`
    ExpiresAt   time.Time `json:"expires_at"`
    CreatedAt   time.Time `json:"created_at"`
}

// BusinessMetrics aggregated business intelligence
type BusinessMetrics struct {
    Period              string  `json:"period"`
    TotalTransactions   int     `json:"total_transactions"`
    TotalRevenue        float64 `json:"total_revenue"`
    AvgTransactionSize  float64 `json:"avg_transaction_size"`
    ActiveCustomers     int     `json:"active_customers"`
    NewCustomers        int     `json:"new_customers"`
    ChurnRate           float64 `json:"churn_rate"`
    TopCategories       []CategoryMetric `json:"top_categories"`
}
```

## Service Layer

```go
// AnalyticsService processes customer data and generates insights
type AnalyticsService struct {
    insightRepo     CustomerInsightRepository
    transactionRepo TransactionRepository
    recommendationRepo RecommendationRepository
    mlClient        MLServiceClient
    cache          *redis.Client
}

func (as *AnalyticsService) GenerateCustomerInsights(ctx context.Context, customerID string) (*CustomerInsight, error) {
    // Get transaction history
    transactions, err := as.transactionRepo.GetByCustomerID(ctx, customerID, 1000, 0)
    if err != nil {
        return nil, fmt.Errorf("failed to get transactions: %w", err)
    }
    
    // Calculate spending metrics
    totalSpend := as.calculateTotalSpend(transactions)
    avgMonthlySpend := as.calculateAvgMonthlySpend(transactions)
    preferredCategories := as.getPreferredCategories(transactions)
    
    // Get ML predictions
    riskScore, _ := as.mlClient.PredictChurnRisk(ctx, customerID)
    lifetimeValue, _ := as.mlClient.PredictLifetimeValue(ctx, customerID)
    
    insight := &CustomerInsight{
        CustomerID:          customerID,
        TotalSpend:          totalSpend,
        AvgMonthlySpend:     avgMonthlySpend,
        PreferredCategories: preferredCategories,
        RiskScore:           riskScore,
        LifetimeValue:       lifetimeValue,
        LastAnalyzedAt:      time.Now(),
    }
    
    // Store insight
    as.insightRepo.Upsert(ctx, insight)
    
    return insight, nil
}

// RecommendationEngine generates personalized recommendations
type RecommendationEngine struct {
    insightRepo CustomerInsightRepository
    catalogRepo RewardCatalogRepository
    ruleEngine  RecommendationRuleEngine
}

func (re *RecommendationEngine) GenerateRecommendations(ctx context.Context, customerID string) ([]*Recommendation, error) {
    insight, err := re.insightRepo.GetByCustomerID(ctx, customerID)
    if err != nil {
        return nil, err
    }
    
    var recommendations []*Recommendation
    
    // Category bonus recommendations
    if categoryRecs := re.ruleEngine.GetCategoryRecommendations(insight); len(categoryRecs) > 0 {
        recommendations = append(recommendations, categoryRecs...)
    }
    
    // Tier upgrade recommendations
    if tierRec := re.ruleEngine.GetTierUpgradeRecommendation(insight); tierRec != nil {
        recommendations = append(recommendations, tierRec)
    }
    
    // Redemption recommendations
    if redemptionRecs := re.ruleEngine.GetRedemptionRecommendations(insight); len(redemptionRecs) > 0 {
        recommendations = append(recommendations, redemptionRecs...)
    }
    
    return recommendations, nil
}
```

## Data Pipeline

```go
// BatchProcessor handles large-scale data processing
type BatchProcessor struct {
    transactionRepo TransactionRepository
    insightRepo     CustomerInsightRepository
    metricsRepo     BusinessMetricsRepository
    workerPool      *WorkerPool
}

func (bp *BatchProcessor) ProcessDailyAnalytics(ctx context.Context, date time.Time) error {
    // Get all transactions for the date
    transactions, err := bp.transactionRepo.GetByDateRange(ctx, date, date.Add(24*time.Hour))
    if err != nil {
        return err
    }
    
    // Process in parallel using worker pool
    customerGroups := bp.groupTransactionsByCustomer(transactions)
    
    for customerID, customerTxns := range customerGroups {
        bp.workerPool.Submit(func() {
            bp.processCustomerAnalytics(ctx, customerID, customerTxns)
        })
    }
    
    // Generate business metrics
    metrics := bp.calculateBusinessMetrics(transactions, date)
    bp.metricsRepo.Create(ctx, metrics)
    
    return nil
}

// StreamProcessor handles real-time event processing
type StreamProcessor struct {
    eventConsumer   EventConsumer
    analyticsService *AnalyticsService
}

func (sp *StreamProcessor) ProcessTransactionEvents(ctx context.Context) {
    for event := range sp.eventConsumer.Subscribe("transaction-processed") {
        var txnEvent TransactionProcessedEvent
        if err := json.Unmarshal(event.Data, &txnEvent); err != nil {
            continue
        }
        
        // Update real-time insights
        go sp.analyticsService.UpdateRealTimeInsights(ctx, txnEvent.CustomerID, &txnEvent)
    }
}
```

## API Contracts

```go
type AnalyticsHandler struct {
    service *AnalyticsService
    engine  *RecommendationEngine
}

func (h *AnalyticsHandler) GetCustomerInsights(c *gin.Context) {
    customerID := c.Param("customerId")
    insights, err := h.service.GetCustomerInsights(c.Request.Context(), customerID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get insights"})
        return
    }
    c.JSON(http.StatusOK, insights)
}

func (h *AnalyticsHandler) GetRecommendations(c *gin.Context) {
    customerID := c.Param("customerId")
    recommendations, err := h.engine.GenerateRecommendations(c.Request.Context(), customerID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get recommendations"})
        return
    }
    c.JSON(http.StatusOK, recommendations)
}

func (h *AnalyticsHandler) GetBusinessMetrics(c *gin.Context) {
    period := c.Query("period") // daily, weekly, monthly
    metrics, err := h.service.GetBusinessMetrics(c.Request.Context(), period)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get metrics"})
        return
    }
    c.JSON(http.StatusOK, metrics)
}
```

## Repository Interfaces

```go
type CustomerInsightRepository interface {
    GetByCustomerID(ctx context.Context, customerID string) (*CustomerInsight, error)
    Upsert(ctx context.Context, insight *CustomerInsight) error
    GetByRiskScore(ctx context.Context, minScore, maxScore float64, limit int) ([]*CustomerInsight, error)
    GetBySpendingTrend(ctx context.Context, trend string, limit int) ([]*CustomerInsight, error)
}

type RecommendationRepository interface {
    Create(ctx context.Context, recommendation *Recommendation) error
    GetByCustomerID(ctx context.Context, customerID string, limit int) ([]*Recommendation, error)
    GetActive(ctx context.Context, customerID string) ([]*Recommendation, error)
    MarkExpired(ctx context.Context, recommendationID string) error
}

type BusinessMetricsRepository interface {
    Create(ctx context.Context, metrics *BusinessMetrics) error
    GetByPeriod(ctx context.Context, period string, start, end time.Time) ([]*BusinessMetrics, error)
    GetLatest(ctx context.Context, period string) (*BusinessMetrics, error)
}

type TransactionRepository interface {
    GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*Transaction, error)
    GetByDateRange(ctx context.Context, start, end time.Time) ([]*Transaction, error)
    GetAggregatedByCustomer(ctx context.Context, customerID string) (*CustomerSpendingSummary, error)
}
```

## External Service Interfaces

```go
type MLServiceClient interface {
    PredictChurnRisk(ctx context.Context, customerID string) (float64, error)
    PredictLifetimeValue(ctx context.Context, customerID string) (float64, error)
    GetSpendingPrediction(ctx context.Context, customerID string) (*SpendingPrediction, error)
    GenerateRecommendations(ctx context.Context, customerProfile *CustomerProfile) ([]*MLRecommendation, error)
}

type RewardCatalogRepository interface {
    GetPopularItems(ctx context.Context, limit int) ([]*RewardItem, error)
    GetByCategory(ctx context.Context, category string) ([]*RewardItem, error)
    GetByPointsRange(ctx context.Context, minPoints, maxPoints int) ([]*RewardItem, error)
}
```

## Missing Data Models

```go
type MonthlySpend struct {
    Month  string  `json:"month"`
    Amount float64 `json:"amount"`
    Count  int     `json:"transaction_count"`
}

type CategoryMetric struct {
    Category    string  `json:"category"`
    TotalSpend  float64 `json:"total_spend"`
    TxnCount    int     `json:"transaction_count"`
    AvgAmount   float64 `json:"avg_amount"`
}

type CustomerSpendingSummary struct {
    CustomerID      string             `json:"customer_id"`
    TotalSpend      float64            `json:"total_spend"`
    TxnCount        int                `json:"transaction_count"`
    CategoryBreakdown map[string]float64 `json:"category_breakdown"`
    FirstTxnDate    time.Time          `json:"first_transaction_date"`
    LastTxnDate     time.Time          `json:"last_transaction_date"`
}

type WorkerPool struct {
    workers   int
    taskQueue chan func()
    quit      chan bool
}

func (wp *WorkerPool) Submit(task func()) {
    wp.taskQueue <- task
}
```

## Sequence Diagram - Insight Generation

```
Scheduler -> Batch Processor: ProcessDailyAnalytics()
Batch Processor -> Transaction Repo: GetByDateRange()
Transaction Repo -> Batch Processor: Transaction data
Batch Processor -> Worker Pool: Submit customer jobs
Worker Pool -> Analytics Service: GenerateCustomerInsights()
Analytics Service -> ML Client: PredictChurnRisk()
ML Client -> Analytics Service: Risk score
Analytics Service -> Insight Repo: Upsert()
Analytics Service -> Recommendation Engine: GenerateRecommendations()
Recommendation Engine -> Recommendation Repo: Create()
```