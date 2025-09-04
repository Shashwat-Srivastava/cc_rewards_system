# Configuration Management - All Units

## Base Configuration Structure
```go
type BaseConfig struct {
    Environment string        `mapstructure:"environment" default:"development"`
    LogLevel    string        `mapstructure:"log_level" default:"info"`
    Server      ServerConfig  `mapstructure:"server"`
    Database    DatabaseConfig `mapstructure:"database"`
    Redis       RedisConfig   `mapstructure:"redis"`
    Kafka       KafkaConfig   `mapstructure:"kafka"`
}

type ServerConfig struct {
    Port         int           `mapstructure:"port" default:"8080"`
    Host         string        `mapstructure:"host" default:"0.0.0.0"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout" default:"30s"`
    WriteTimeout time.Duration `mapstructure:"write_timeout" default:"30s"`
    IdleTimeout  time.Duration `mapstructure:"idle_timeout" default:"120s"`
}

type DatabaseConfig struct {
    Host         string `mapstructure:"host" default:"localhost"`
    Port         int    `mapstructure:"port" default:"5432"`
    Database     string `mapstructure:"database"`
    Username     string `mapstructure:"username"`
    Password     string `mapstructure:"password"`
    SSLMode      string `mapstructure:"ssl_mode" default:"disable"`
    MaxOpenConns int    `mapstructure:"max_open_conns" default:"25"`
    MaxIdleConns int    `mapstructure:"max_idle_conns" default:"5"`
    MaxLifetime  time.Duration `mapstructure:"max_lifetime" default:"5m"`
}

type RedisConfig struct {
    Host         string        `mapstructure:"host" default:"localhost"`
    Port         int           `mapstructure:"port" default:"6379"`
    Password     string        `mapstructure:"password"`
    Database     int           `mapstructure:"database" default:"0"`
    PoolSize     int           `mapstructure:"pool_size" default:"10"`
    DialTimeout  time.Duration `mapstructure:"dial_timeout" default:"5s"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout" default:"3s"`
    WriteTimeout time.Duration `mapstructure:"write_timeout" default:"3s"`
}

type KafkaConfig struct {
    Brokers       []string      `mapstructure:"brokers" default:"localhost:9092"`
    ConsumerGroup string        `mapstructure:"consumer_group"`
    BatchSize     int           `mapstructure:"batch_size" default:"100"`
    BatchTimeout  time.Duration `mapstructure:"batch_timeout" default:"1s"`
    RetryMax      int           `mapstructure:"retry_max" default:"3"`
}
```

## Unit-Specific Configurations

### Rewards Engine Config
```go
type RewardsEngineConfig struct {
    BaseConfig
    Business BusinessConfig `mapstructure:"business"`
    External ExternalConfig `mapstructure:"external"`
}

type BusinessConfig struct {
    BasePointsRate      float64       `mapstructure:"base_points_rate" default:"1.0"`
    PointsExpiryMonths  int           `mapstructure:"points_expiry_months" default:"24"`
    TierEvaluationCycle time.Duration `mapstructure:"tier_evaluation_cycle" default:"24h"`
    MaxTransactionAmount float64      `mapstructure:"max_transaction_amount" default:"10000.0"`
}

type ExternalConfig struct {
    PaymentSystemURL string        `mapstructure:"payment_system_url"`
    PaymentTimeout   time.Duration `mapstructure:"payment_timeout" default:"30s"`
}
```

### Customer Portal Config
```go
type CustomerPortalConfig struct {
    BaseConfig
    WebSocket WebSocketConfig `mapstructure:"websocket"`
    Cache     CacheConfig     `mapstructure:"cache"`
    Auth      AuthConfig      `mapstructure:"auth"`
}

type WebSocketConfig struct {
    ReadBufferSize  int           `mapstructure:"read_buffer_size" default:"1024"`
    WriteBufferSize int           `mapstructure:"write_buffer_size" default:"1024"`
    PingPeriod      time.Duration `mapstructure:"ping_period" default:"54s"`
    PongWait        time.Duration `mapstructure:"pong_wait" default:"60s"`
    WriteWait       time.Duration `mapstructure:"write_wait" default:"10s"`
}

type CacheConfig struct {
    DashboardTTL    time.Duration `mapstructure:"dashboard_ttl" default:"5m"`
    ProfileTTL      time.Duration `mapstructure:"profile_ttl" default:"15m"`
    TransactionTTL  time.Duration `mapstructure:"transaction_ttl" default:"10m"`
}

type AuthConfig struct {
    JWTSecret     string        `mapstructure:"jwt_secret"`
    TokenExpiry   time.Duration `mapstructure:"token_expiry" default:"24h"`
    RefreshExpiry time.Duration `mapstructure:"refresh_expiry" default:"168h"`
}
```

### Redemption Services Config
```go
type RedemptionServicesConfig struct {
    BaseConfig
    Fulfillment FulfillmentConfig `mapstructure:"fulfillment"`
    Inventory   InventoryConfig   `mapstructure:"inventory"`
}

type FulfillmentConfig struct {
    PartnerAPIURL    string        `mapstructure:"partner_api_url"`
    PartnerAPIKey    string        `mapstructure:"partner_api_key"`
    RequestTimeout   time.Duration `mapstructure:"request_timeout" default:"30s"`
    RetryAttempts    int           `mapstructure:"retry_attempts" default:"3"`
    RetryDelay       time.Duration `mapstructure:"retry_delay" default:"5s"`
}

type InventoryConfig struct {
    ReservationTTL   time.Duration `mapstructure:"reservation_ttl" default:"15m"`
    LowStockThreshold int          `mapstructure:"low_stock_threshold" default:"10"`
    AutoReplenish    bool          `mapstructure:"auto_replenish" default:"false"`
}
```

### Analytics & Insights Config
```go
type AnalyticsInsightsConfig struct {
    BaseConfig
    ML         MLConfig         `mapstructure:"ml"`
    Processing ProcessingConfig `mapstructure:"processing"`
}

type MLConfig struct {
    ServiceURL     string        `mapstructure:"service_url"`
    APIKey         string        `mapstructure:"api_key"`
    RequestTimeout time.Duration `mapstructure:"request_timeout" default:"60s"`
    ModelVersion   string        `mapstructure:"model_version" default:"v1"`
}

type ProcessingConfig struct {
    BatchSize        int           `mapstructure:"batch_size" default:"1000"`
    WorkerCount      int           `mapstructure:"worker_count" default:"10"`
    ProcessingWindow time.Duration `mapstructure:"processing_window" default:"1h"`
    RetentionDays    int           `mapstructure:"retention_days" default:"365"`
}
```

### Engagement & Communications Config
```go
type EngagementCommunicationsConfig struct {
    BaseConfig
    Email        EmailConfig        `mapstructure:"email"`
    SMS          SMSConfig          `mapstructure:"sms"`
    Push         PushConfig         `mapstructure:"push"`
    Campaign     CampaignConfig     `mapstructure:"campaign"`
}

type EmailConfig struct {
    SMTPHost     string `mapstructure:"smtp_host"`
    SMTPPort     int    `mapstructure:"smtp_port" default:"587"`
    SMTPUsername string `mapstructure:"smtp_username"`
    SMTPPassword string `mapstructure:"smtp_password"`
    FromEmail    string `mapstructure:"from_email"`
    FromName     string `mapstructure:"from_name"`
}

type SMSConfig struct {
    ProviderURL string `mapstructure:"provider_url"`
    APIKey      string `mapstructure:"api_key"`
    FromNumber  string `mapstructure:"from_number"`
}

type PushConfig struct {
    FCMServerKey string `mapstructure:"fcm_server_key"`
    APNSKeyID    string `mapstructure:"apns_key_id"`
    APNSTeamID   string `mapstructure:"apns_team_id"`
}

type CampaignConfig struct {
    BatchSize           int           `mapstructure:"batch_size" default:"1000"`
    ProcessingDelay     time.Duration `mapstructure:"processing_delay" default:"1s"`
    MaxRetryAttempts    int           `mapstructure:"max_retry_attempts" default:"3"`
    NotificationTimeout time.Duration `mapstructure:"notification_timeout" default:"30s"`
}
```

## Configuration Loading Utility
```go
func LoadConfig[T any](configPath string, envPrefix string) (*T, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(configPath)
    viper.AddConfigPath("./config")
    viper.AddConfigPath(".")
    
    // Environment variable support
    viper.AutomaticEnv()
    viper.SetEnvPrefix(envPrefix)
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    
    // Read config file
    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return nil, fmt.Errorf("failed to read config file: %w", err)
        }
    }
    
    var config T
    if err := viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }
    
    return &config, nil
}

// Usage examples:
// rewardsConfig, err := LoadConfig[RewardsEngineConfig]("./config", "REWARDS")
// portalConfig, err := LoadConfig[CustomerPortalConfig]("./config", "PORTAL")
```

## Environment Variable Examples
```bash
# Rewards Engine
REWARDS_ENVIRONMENT=production
REWARDS_SERVER_PORT=8080
REWARDS_DATABASE_HOST=postgres.example.com
REWARDS_DATABASE_PASSWORD=secret
REWARDS_REDIS_HOST=redis.example.com
REWARDS_KAFKA_BROKERS=kafka1.example.com:9092,kafka2.example.com:9092
REWARDS_BUSINESS_BASE_POINTS_RATE=1.5

# Customer Portal
PORTAL_ENVIRONMENT=production
PORTAL_SERVER_PORT=8081
PORTAL_AUTH_JWT_SECRET=jwt-secret-key
PORTAL_WEBSOCKET_PING_PERIOD=60s
PORTAL_CACHE_DASHBOARD_TTL=10m

# Redemption Services
REDEMPTION_ENVIRONMENT=production
REDEMPTION_SERVER_PORT=8082
REDEMPTION_FULFILLMENT_PARTNER_API_URL=https://partner.example.com/api
REDEMPTION_FULFILLMENT_PARTNER_API_KEY=partner-api-key

# Analytics & Insights
ANALYTICS_ENVIRONMENT=production
ANALYTICS_SERVER_PORT=8083
ANALYTICS_ML_SERVICE_URL=https://ml.example.com/api
ANALYTICS_ML_API_KEY=ml-api-key
ANALYTICS_PROCESSING_WORKER_COUNT=20

# Engagement & Communications
ENGAGEMENT_ENVIRONMENT=production
ENGAGEMENT_SERVER_PORT=8084
ENGAGEMENT_EMAIL_SMTP_HOST=smtp.example.com
ENGAGEMENT_EMAIL_SMTP_USERNAME=noreply@example.com
ENGAGEMENT_SMS_PROVIDER_URL=https://sms.example.com/api
ENGAGEMENT_PUSH_FCM_SERVER_KEY=fcm-server-key
```