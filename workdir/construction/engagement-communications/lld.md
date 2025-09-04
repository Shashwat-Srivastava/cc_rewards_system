# Engagement & Communications - Low Level Design

## Overview
Engagement & Communications manages customer campaigns, notifications, achievements, and automated communications. Implements event-driven messaging with multi-channel delivery.

## Performance Benchmarks
- **Campaign Processing**: 100,000 customers/hour processing capacity
- **Notification Delivery**: < 200ms P95 latency, 50,000 notifications/minute
- **Template Rendering**: < 50ms P95 latency
- **Memory Usage**: < 150MB per service instance

## Data Models

```go
// Campaign represents marketing campaign
type Campaign struct {
    ID              string    `json:"id" validate:"required"`
    Name            string    `json:"name" validate:"required,min=2"`
    Description     string    `json:"description" validate:"max=500"`
    Type            string    `json:"type" validate:"required,oneof=promotional tier_upgrade achievement welcome"`
    Status          string    `json:"status" validate:"required,oneof=draft active paused completed"`
    TargetSegment   string    `json:"target_segment"`
    StartDate       time.Time `json:"start_date"`
    EndDate         time.Time `json:"end_date"`
    TemplateID      string    `json:"template_id"`
    Channels        []string  `json:"channels"` // email, sms, push, in_app
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

// Notification represents customer notification
type Notification struct {
    ID              string    `json:"id" validate:"required,uuid"`
    CustomerID      string    `json:"customer_id" validate:"required,uuid"`
    CampaignID      string    `json:"campaign_id"`
    Type            string    `json:"type" validate:"required"`
    Channel         string    `json:"channel" validate:"required,oneof=email sms push in_app"`
    Subject         string    `json:"subject"`
    Content         string    `json:"content" validate:"required"`
    Status          string    `json:"status" validate:"required,oneof=pending sent delivered failed"`
    ScheduledAt     time.Time `json:"scheduled_at"`
    SentAt          time.Time `json:"sent_at"`
    DeliveredAt     time.Time `json:"delivered_at"`
    CreatedAt       time.Time `json:"created_at"`
}

// Achievement represents customer achievement
type Achievement struct {
    ID              string    `json:"id" validate:"required"`
    Name            string    `json:"name" validate:"required"`
    Description     string    `json:"description"`
    Type            string    `json:"type" validate:"required,oneof=spending_milestone tier_upgrade category_expert streak"`
    Criteria        string    `json:"criteria"` // JSON criteria
    RewardPoints    int       `json:"reward_points" validate:"gte=0"`
    BadgeImageURL   string    `json:"badge_image_url" validate:"url"`
    IsActive        bool      `json:"is_active"`
    CreatedAt       time.Time `json:"created_at"`
}

// CustomerAchievement tracks customer achievements
type CustomerAchievement struct {
    ID              string    `json:"id" validate:"required,uuid"`
    CustomerID      string    `json:"customer_id" validate:"required,uuid"`
    AchievementID   string    `json:"achievement_id" validate:"required"`
    EarnedAt        time.Time `json:"earned_at"`
    NotificationSent bool     `json:"notification_sent"`
}
```

## Service Layer

```go
// CampaignService manages campaign execution
type CampaignService struct {
    campaignRepo    CampaignRepository
    customerRepo    CustomerRepository
    notificationRepo NotificationRepository
    templateEngine  TemplateEngine
    deliveryService DeliveryService
    segmentService  SegmentationService
}

func (cs *CampaignService) ExecuteCampaign(ctx context.Context, campaignID string) error {
    campaign, err := cs.campaignRepo.GetByID(ctx, campaignID)
    if err != nil {
        return fmt.Errorf("campaign not found: %w", err)
    }
    
    // Get target customers
    customers, err := cs.segmentService.GetCustomersBySegment(ctx, campaign.TargetSegment)
    if err != nil {
        return fmt.Errorf("failed to get target customers: %w", err)
    }
    
    // Process customers in batches
    batchSize := 1000
    for i := 0; i < len(customers); i += batchSize {
        end := i + batchSize
        if end > len(customers) {
            end = len(customers)
        }
        
        batch := customers[i:end]
        go cs.processCampaignBatch(ctx, campaign, batch)
    }
    
    return nil
}

func (cs *CampaignService) processCampaignBatch(ctx context.Context, campaign *Campaign, customers []*Customer) {
    for _, customer := range customers {
        for _, channel := range campaign.Channels {
            notification := cs.createNotification(campaign, customer, channel)
            cs.notificationRepo.Create(ctx, notification)
            
            // Schedule delivery
            cs.deliveryService.ScheduleDelivery(ctx, notification)
        }
    }
}

// NotificationService handles notification delivery
type NotificationService struct {
    notificationRepo NotificationRepository
    emailClient     EmailClient
    smsClient       SMSClient
    pushClient      PushNotificationClient
    templateEngine  TemplateEngine
}

func (ns *NotificationService) ProcessNotifications(ctx context.Context) {
    // Get pending notifications
    notifications, err := ns.notificationRepo.GetPending(ctx, 100)
    if err != nil {
        return
    }
    
    for _, notification := range notifications {
        go ns.deliverNotification(ctx, notification)
    }
}

func (ns *NotificationService) deliverNotification(ctx context.Context, notification *Notification) {
    // Render content
    content, err := ns.templateEngine.Render(notification.Content, notification.CustomerID)
    if err != nil {
        ns.updateNotificationStatus(ctx, notification.ID, "failed")
        return
    }
    
    // Deliver based on channel
    var deliveryErr error
    switch notification.Channel {
    case "email":
        deliveryErr = ns.emailClient.Send(ctx, notification.CustomerID, notification.Subject, content)
    case "sms":
        deliveryErr = ns.smsClient.Send(ctx, notification.CustomerID, content)
    case "push":
        deliveryErr = ns.pushClient.Send(ctx, notification.CustomerID, notification.Subject, content)
    }
    
    if deliveryErr != nil {
        ns.updateNotificationStatus(ctx, notification.ID, "failed")
    } else {
        ns.updateNotificationStatus(ctx, notification.ID, "sent")
    }
}

// AchievementService tracks and awards achievements
type AchievementService struct {
    achievementRepo         AchievementRepository
    customerAchievementRepo CustomerAchievementRepository
    notificationService     *NotificationService
    eventConsumer          EventConsumer
}

func (as *AchievementService) ProcessTransactionEvent(ctx context.Context, event *TransactionProcessedEvent) {
    achievements, err := as.achievementRepo.GetActive(ctx)
    if err != nil {
        return
    }
    
    for _, achievement := range achievements {
        if as.checkAchievementCriteria(event, achievement) {
            // Check if already earned
            if exists, _ := as.customerAchievementRepo.Exists(ctx, event.CustomerID, achievement.ID); exists {
                continue
            }
            
            // Award achievement
            customerAchievement := &CustomerAchievement{
                ID:            uuid.New().String(),
                CustomerID:    event.CustomerID,
                AchievementID: achievement.ID,
                EarnedAt:      time.Now(),
            }
            
            as.customerAchievementRepo.Create(ctx, customerAchievement)
            
            // Send notification
            as.sendAchievementNotification(ctx, event.CustomerID, achievement)
        }
    }
}
```

## API Contracts

```go
type EngagementHandler struct {
    campaignService     *CampaignService
    notificationService *NotificationService
    achievementService  *AchievementService
}

func (h *EngagementHandler) CreateCampaign(c *gin.Context) {
    var req CreateCampaignRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    
    campaign, err := h.campaignService.CreateCampaign(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create campaign"})
        return
    }
    
    c.JSON(http.StatusCreated, campaign)
}

func (h *EngagementHandler) GetCustomerAchievements(c *gin.Context) {
    customerID := c.Param("customerId")
    achievements, err := h.achievementService.GetCustomerAchievements(c.Request.Context(), customerID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get achievements"})
        return
    }
    c.JSON(http.StatusOK, achievements)
}

func (h *EngagementHandler) GetNotificationHistory(c *gin.Context) {
    customerID := c.Param("customerId")
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
    
    notifications, err := h.notificationService.GetCustomerNotifications(c.Request.Context(), customerID, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get notifications"})
        return
    }
    c.JSON(http.StatusOK, notifications)
}
```

## Event Processing

```go
// EventProcessor handles real-time event processing
type EventProcessor struct {
    achievementService *AchievementService
    campaignService    *CampaignService
    eventConsumer     EventConsumer
}

func (ep *EventProcessor) Start(ctx context.Context) {
    // Process transaction events for achievements
    go func() {
        for event := range ep.eventConsumer.Subscribe("transaction-processed") {
            var txnEvent TransactionProcessedEvent
            if err := json.Unmarshal(event.Data, &txnEvent); err != nil {
                continue
            }
            ep.achievementService.ProcessTransactionEvent(ctx, &txnEvent)
        }
    }()
    
    // Process tier change events for campaigns
    go func() {
        for event := range ep.eventConsumer.Subscribe("tier-changed") {
            var tierEvent TierChangedEvent
            if err := json.Unmarshal(event.Data, &tierEvent); err != nil {
                continue
            }
            ep.campaignService.ProcessTierChangeEvent(ctx, &tierEvent)
        }
    }()
}
```

## Repository Interfaces

```go
type CampaignRepository interface {
    Create(ctx context.Context, campaign *Campaign) error
    GetByID(ctx context.Context, id string) (*Campaign, error)
    Update(ctx context.Context, campaign *Campaign) error
    GetActive(ctx context.Context) ([]*Campaign, error)
    GetByStatus(ctx context.Context, status string) ([]*Campaign, error)
}

type NotificationRepository interface {
    Create(ctx context.Context, notification *Notification) error
    GetByID(ctx context.Context, id string) (*Notification, error)
    Update(ctx context.Context, notification *Notification) error
    GetPending(ctx context.Context, limit int) ([]*Notification, error)
    GetByCustomerID(ctx context.Context, customerID string, limit int) ([]*Notification, error)
}

type AchievementRepository interface {
    GetAll(ctx context.Context) ([]*Achievement, error)
    GetByID(ctx context.Context, id string) (*Achievement, error)
    GetActive(ctx context.Context) ([]*Achievement, error)
    Create(ctx context.Context, achievement *Achievement) error
    Update(ctx context.Context, achievement *Achievement) error
}

type CustomerAchievementRepository interface {
    Create(ctx context.Context, customerAchievement *CustomerAchievement) error
    GetByCustomerID(ctx context.Context, customerID string) ([]*CustomerAchievement, error)
    Exists(ctx context.Context, customerID, achievementID string) (bool, error)
    MarkNotificationSent(ctx context.Context, id string) error
}

type CustomerRepository interface {
    GetBySegment(ctx context.Context, segment string) ([]*Customer, error)
    GetByIDs(ctx context.Context, customerIDs []string) ([]*Customer, error)
    GetActive(ctx context.Context, limit, offset int) ([]*Customer, error)
}
```

## External Service Interfaces

```go
type EmailClient interface {
    Send(ctx context.Context, customerID, subject, content string) error
    SendBulk(ctx context.Context, emails []*EmailMessage) error
}

type SMSClient interface {
    Send(ctx context.Context, customerID, content string) error
    SendBulk(ctx context.Context, messages []*SMSMessage) error
}

type PushNotificationClient interface {
    Send(ctx context.Context, customerID, title, content string) error
    SendBulk(ctx context.Context, notifications []*PushMessage) error
}

type TemplateEngine interface {
    Render(templateContent, customerID string) (string, error)
    RenderWithData(templateID string, data map[string]interface{}) (string, error)
    GetTemplate(templateID string) (*Template, error)
}

type SegmentationService interface {
    GetCustomersBySegment(ctx context.Context, segment string) ([]*Customer, error)
    CreateSegment(ctx context.Context, criteria *SegmentCriteria) (string, error)
    EvaluateCustomerSegment(ctx context.Context, customerID string) (string, error)
}
```

## Missing Data Models

```go
type Customer struct {
    ID        string `json:"id"`
    Email     string `json:"email"`
    Phone     string `json:"phone"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Segment   string `json:"segment"`
    IsActive  bool   `json:"is_active"`
}

type CreateCampaignRequest struct {
    Name          string    `json:"name" validate:"required"`
    Description   string    `json:"description"`
    Type          string    `json:"type" validate:"required"`
    TargetSegment string    `json:"target_segment" validate:"required"`
    StartDate     time.Time `json:"start_date"`
    EndDate       time.Time `json:"end_date"`
    TemplateID    string    `json:"template_id" validate:"required"`
    Channels      []string  `json:"channels" validate:"required,min=1"`
}

type EmailMessage struct {
    CustomerID string `json:"customer_id"`
    Subject    string `json:"subject"`
    Content    string `json:"content"`
    Email      string `json:"email"`
}

type SMSMessage struct {
    CustomerID string `json:"customer_id"`
    Content    string `json:"content"`
    Phone      string `json:"phone"`
}

type PushMessage struct {
    CustomerID string `json:"customer_id"`
    Title      string `json:"title"`
    Content    string `json:"content"`
    DeviceToken string `json:"device_token"`
}

type Template struct {
    ID      string `json:"id"`
    Name    string `json:"name"`
    Content string `json:"content"`
    Type    string `json:"type"`
}
```

## Sequence Diagram - Campaign Execution

```
Admin -> API: POST /campaigns/{id}/execute
API -> Campaign Service: ExecuteCampaign()
Campaign Service -> Segmentation Service: GetCustomersBySegment()
Segmentation Service -> Campaign Service: Customer list
Campaign Service -> Template Engine: Render()
Template Engine -> Campaign Service: Rendered content
Campaign Service -> Notification Repo: Create()
Campaign Service -> Delivery Service: ScheduleDelivery()
Delivery Service -> Email Client: Send()
Email Client -> Delivery Service: Success
Delivery Service -> Notification Repo: UpdateStatus()
```