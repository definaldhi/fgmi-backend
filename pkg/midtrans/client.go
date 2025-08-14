package midtrans

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type MidtransChargeRequest struct {
	PaymentType        string            `json:"payment_type"`
	TransactionDetails TransactionDetail `json:"transaction_details"`
	Qris               QrisDetail        `json:"qris"`
}

type TransactionDetail struct {
	OrderID  string `json:"order_id"`
	GrossAmt int64  `json:"gross_amount"`
}

type QrisDetail struct{}

type MidtransChargeResponse struct {
	StatusCode string `json:"status_code"`
	StatusMsg  string `json:"status_message"`
	Actions    []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"actions"`
}

func CreateQris(orderID string, amount int64) (*MidtransChargeResponse, error) {
	reqData := MidtransChargeRequest{
		PaymentType: "qris",
		TransactionDetails: TransactionDetail{
			OrderID:  orderID,
			GrossAmt: amount,
		},
		Qris: QrisDetail{},
	}

	jsonData, _ := json.Marshal(reqData)
	req, _ := http.NewRequest("POST", os.Getenv("MIDTRANS_API_URL")+"/v2/charge", bytes.NewBuffer(jsonData))
	req.SetBasicAuth(os.Getenv("MIDTRANS_SERVER_KEY"), "")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var resp MidtransChargeResponse
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		return nil, err
	}

	if resp.StatusCode != "201" {
		return nil, fmt.Errorf("Midtrans error: %s", resp.StatusMsg)
	}

	return &resp, nil
}
