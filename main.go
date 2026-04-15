/*

Matin Nasiri
@matinnasiri01

API Provider: sms.ir

*/

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type CustomInterceptor struct {
	Next http.RoundTripper
}

func (ci *CustomInterceptor) RoundTrip(req *http.Request) (*http.Response, error) {

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/plain")
	//--				    *Test API-KEY
	req.Header.Set("X-API-KEY", "hTZbkIpvXXllqehmS28VNLRgyqgReDN6hrc9A7dMI0xZSg5k")

	resp, err := ci.Next.RoundTrip(req)
	if err != nil {
		log.Printf("Error during RoundTrip for URL %s: %v", req.URL.String(), err)
	}

	log.Printf("Response - Status: %s, URL: %s", resp.Status, req.URL.String())
	return resp, nil
}

type Request struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

func (h *httpc) REQ(method string, url string, body any) []byte {
	jsonData, err := json.Marshal(body)
	log.Println(bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to marshal data for URL: %v", err)
	}

	req, err := http.NewRequest(method, h.BaseURL+url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to create HTTP request for URL %s: %v", url, err)
	}

	resp, err := h.Client.Do(req)
	if err != nil {
		log.Printf("POST request failed for URL %s: %v", url, err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("POST responseBody failed for URL %s: %v", url, err)

	}

	return responseBody
}

type httpc struct {
	BaseURL string
	Client  *http.Client
}

func NewHttpClient() *httpc {
	client := &http.Client{
		Transport: &CustomInterceptor{
			Next: http.DefaultTransport,
		},
		Timeout: 15 * time.Second,
	}
	return &httpc{
		BaseURL: "https://api.sms.ir/v1/",
		Client:  client,
	}
}

type Respo struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    []int  `json:"data"`
}

func GetLines(h httpc) []int {
	var new = Respo{}
	er := json.Unmarshal(h.REQ("GET", "line", "{}"), &new)
	if er != nil {
		log.Printf("Err in Unmarshal()!, Err:%s", er)
	}
	return new.Data
}

type RespoCre struct {
	Status  int     `json:"status"`
	Message string  `json:"message"`
	Data    float32 `json:"data"`
}

func GetCredit(h httpc) float32 {
	var new = RespoCre{}
	er := json.Unmarshal(h.REQ("GET", "credit", "{}"), &new)
	if er != nil {
		log.Printf("Err in Unmarshal()!, Err:%s", er)
	}
	return new.Data
}

type ReqOTP struct {
	Mobile     string      `json:"mobile"`
	TemplateId int         `json:"templateId"`
	Parameters []Parameter `json:"parameters"`
}
type Parameter struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
type RespoOTP struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    RTOP   `json:"data"`
}
type RTOP struct {
	MessageId int     `json:"messageId"`
	Cost      float32 `json:"cost"`
}

func SendOTP(h httpc) int {
	var new = RespoOTP{}
	np := []Parameter{}
	np = append(np, Parameter{Name: "OTP", Value: "OCI Injast!"})
	req := ReqOTP{
		Mobile:     "989999999999",
		TemplateId: 128762,
		Parameters: np,
	}

	er := json.Unmarshal(h.REQ("POST", "send/verify", req), &new)
	if er != nil {
		return 0
	}
	return new.Status
}

func main() {
	httpClient := NewHttpClient()
	alive := make(chan int, 1)
	println("--------------------------\nSend Simple: 1\nCheck Credit: 2\nExit: 3\n--------------------------")
	go func() {
		for {
			x := -1
			print("-->")
			fmt.Scan(&x)
			if x == 1 {
				SendOTP(*httpClient)
				continue
			}
			if x == 2 {
				log.Println(GetCredit(*httpClient))
				continue
			}
			if x == 3 {
				println("See you soon...")
				alive <- 1
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	<-alive
}
