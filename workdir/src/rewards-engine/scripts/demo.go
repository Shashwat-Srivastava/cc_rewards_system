package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const baseURL = "http://localhost:8080/api/v1"

type TransactionRequest struct {
	CustomerID    string  `json:"customer_id"`
	MerchantID    string  `json:"merchant_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	CategoryID    string  `json:"category_id"`
	ExternalTxnID string  `json:"external_txn_id"`
}

func main() {
	log.Println("🎯 Starting Rewards Engine Demo Script...")

	// Wait for server to be ready
	waitForServer()

	// Generate sample customer
	customerID := uuid.New().String()
	log.Printf("Generated sample customer: %s", customerID)

	// Demo scenarios
	scenarios := []struct {
		name        string
		transaction TransactionRequest
	}{
		{
			name: "Dining Transaction - Bronze Tier",
			transaction: TransactionRequest{
				CustomerID:    customerID,
				MerchantID:    "RESTAURANT_001",
				Amount:        150.00,
				Currency:      "USD",
				CategoryID:    "dining",
				ExternalTxnID: uuid.New().String(),
			},
		},
		{
			name: "Groceries Transaction - Bonus Category",
			transaction: TransactionRequest{
				CustomerID:    customerID,
				MerchantID:    "GROCERY_001",
				Amount:        85.50,
				Currency:      "USD",
				CategoryID:    "groceries",
				ExternalTxnID: uuid.New().String(),
			},
		},
		{
			name: "Travel Transaction - High Multiplier",
			transaction: TransactionRequest{
				CustomerID:    customerID,
				MerchantID:    "AIRLINE_001",
				Amount:        750.00,
				Currency:      "USD",
				CategoryID:    "travel",
				ExternalTxnID: uuid.New().String(),
			},
		},
		{
			name: "Gas Station Transaction",
			transaction: TransactionRequest{
				CustomerID:    customerID,
				MerchantID:    "GAS_001",
				Amount:        45.00,
				Currency:      "USD",
				CategoryID:    "gas",
				ExternalTxnID: uuid.New().String(),
			},
		},
		{
			name: "Large Purchase - Tier Upgrade Trigger",
			transaction: TransactionRequest{
				CustomerID:    customerID,
				MerchantID:    "ELECTRONICS_001",
				Amount:        2500.00,
				Currency:      "USD",
				CategoryID:    "general",
				ExternalTxnID: uuid.New().String(),
			},
		},
	}

	// Process transactions
	for i, scenario := range scenarios {
		log.Printf("\n--- Scenario %d: %s ---", i+1, scenario.name)
		
		// Process transaction
		if err := processTransaction(scenario.transaction); err != nil {
			log.Printf("❌ Failed to process transaction: %v", err)
			continue
		}

		// Wait for async processing
		time.Sleep(1 * time.Second)

		// Check balance
		if err := checkBalance(customerID); err != nil {
			log.Printf("❌ Failed to check balance: %v", err)
		}

		// Small delay between scenarios
		time.Sleep(2 * time.Second)
	}

	// Final summary
	log.Printf("\n--- Final Summary ---")
	if err := getPointsHistory(customerID); err != nil {
		log.Printf("❌ Failed to get points history: %v", err)
	}

	// Show admin data
	log.Printf("\n--- Admin Data ---")
	showCategories()
	showTiers()

	log.Println("\n🎉 Demo completed! Check the web UI at http://localhost:8080")
}

func waitForServer() {
	log.Println("Waiting for server to be ready...")
	for i := 0; i < 30; i++ {
		resp, err := http.Get("http://localhost:8080/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			log.Println("✅ Server is ready!")
			return
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(1 * time.Second)
	}
	log.Fatal("❌ Server not ready after 30 seconds")
}

func processTransaction(req TransactionRequest) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post(baseURL+"/transactions", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("transaction failed: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	log.Printf("✅ Transaction processed: %s (Amount: $%.2f, Category: %s)", 
		result["transaction_id"], req.Amount, req.CategoryID)

	return nil
}

func checkBalance(customerID string) error {
	resp, err := http.Get(fmt.Sprintf("%s/customers/%s/points", baseURL, customerID))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("balance check failed: %s", string(body))
	}

	var balance map[string]interface{}
	if err := json.Unmarshal(body, &balance); err != nil {
		return err
	}

	log.Printf("💰 Balance: %v points | Tier: %s | Next tier spend: $%.2f", 
		balance["current_balance"], balance["tier_name"], balance["next_tier_spend"])

	return nil
}

func getPointsHistory(customerID string) error {
	resp, err := http.Get(fmt.Sprintf("%s/customers/%s/points/history", baseURL, customerID))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("history check failed: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}

	history := result["history"].([]interface{})
	log.Printf("📊 Points History (%d entries):", len(history))
	
	for _, entry := range history {
		h := entry.(map[string]interface{})
		log.Printf("  - %s: %v points (Balance: %v)", 
			h["transaction_type"], h["points"], h["balance"])
	}

	return nil
}

func showCategories() {
	resp, err := http.Get(baseURL + "/admin/categories")
	if err != nil {
		log.Printf("❌ Failed to get categories: %v", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("❌ Failed to read categories: %v", err)
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("❌ Failed to parse categories: %v", err)
		return
	}

	categories := result["categories"].([]interface{})
	log.Printf("🏷️  Categories (%d):", len(categories))
	
	for _, cat := range categories {
		c := cat.(map[string]interface{})
		bonus := ""
		if c["is_bonus_active"].(bool) {
			bonus = fmt.Sprintf(" (BONUS: %.1fx)", c["bonus_multiplier"])
		}
		log.Printf("  - %s: %.1fx%s", c["name"], c["base_multiplier"], bonus)
	}
}

func showTiers() {
	resp, err := http.Get(baseURL + "/admin/tiers")
	if err != nil {
		log.Printf("❌ Failed to get tiers: %v", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("❌ Failed to read tiers: %v", err)
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("❌ Failed to parse tiers: %v", err)
		return
	}

	tiers := result["tiers"].([]interface{})
	log.Printf("🏆 Tiers (%d):", len(tiers))
	
	for _, tier := range tiers {
		t := tier.(map[string]interface{})
		maxSpend := "No limit"
		if t["max_spend"].(float64) > 0 {
			maxSpend = fmt.Sprintf("$%.0f", t["max_spend"])
		}
		log.Printf("  - %s: $%.0f - %s (%.1fx points)", 
			t["name"], t["min_spend"], maxSpend, t["points_multiplier"])
	}
}