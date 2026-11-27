package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ResponseCreateInvoice struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Number  string `json:"number"`
}

func CreateInvoice(data []map[string]string, merged bool) (bool, error) {
	positions := []map[string]interface{}{}

	// Populate the positions slice from your data
	for _, item := range data {
		newItem := map[string]interface{}{
			"name":             item["Product"],
			"tax":              0,
			"total_price_gross": item["Price"],
			"quantity":         item["Quantity"],
		}
		positions = append(positions, newItem)
	}
	client := &http.Client{}

	dateOnly, err := parseDate(data[0]["Sale Date"])
	if err != nil {
		return false, err
	}

	if data[0]["Invoice Number"] == "auto" || data[0]["Invoice Number"] == "" {
		data[0]["Invoice Number"] = ""
	}

	data[0]["Invoice Date"], err = parseDate(data[0]["Invoice Date"])
	if err != nil {
		return false, err
	}



	invoiceData := map[string]interface{}{
		"api_token": API_KEY,
		"invoice": map[string]interface{}{
			"kind":              data[0]["Invoice Type"],
			"number":            data[0]["Invoice Number"], 
			"status":            "paid",
			"currency":          data[0]["Currency"],
			"exchange_currency": "PLN",
			"lang":"pl/en",
			"seller_person":			data[0]["Signature"],
			"sell_date":         dateOnly,
			"issue_date":        data[0]["Invoice Date"],
			"place":             City,
			"payment_type":      "transfer",
			"payment_to_kind":   "off",
			"client_id":         ClientId,
			"description":       strings.ReplaceAll(data[0]["Additional Notes"], `\n`, "\n"),
			"buyer_override":    true,
			"buyer_tax_no":      data[0]["VATID"],
			"positions":         positions, // Add the positions slice here
		},
	}
	invoiceDataJSON, err := json.Marshal(invoiceData)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequest("POST", fmt.Sprintf("https://%s.fakturownia.pl/invoices.json", Domain), strings.NewReader(string(invoiceDataJSON)))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}
	var responseData ResponseCreateInvoice
	err = json.Unmarshal(bodyText, &responseData)
	if err != nil {
		err := errors.New(string(string(bodyText)))
		return false, err
	}

	if resp.StatusCode == 201 {
		if responseData.Number != "" {
			err := errors.New(string(responseData.Number))
			return true, err
		} else {
			err := errors.New(string(responseData.Message))
			return true, err
		}
	} else {

		err := errors.New(string(responseData.Message))
		return false, err
	}
}

// parseDate returns the date as YYYY-MM-DD; "auto", "today" or empty means today's date.
func parseDate(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "auto") || strings.EqualFold(value, "today") {
		return time.Now().Format("2006-01-02"), nil
	}
	dateTime, err := time.Parse("2006-01-02 15:04:05", value)
	if err != nil {
		dateTime, err = time.Parse("2006-01-02", value)
		if err != nil {
			return "", err
		}
	}
	return dateTime.Format("2006-01-02"), nil
}
