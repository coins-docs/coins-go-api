package base

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/exception"
	"github.com/coins-docs/coins-go-api/util"
)

// HTTPClient handles HTTP communication with the Coins API
type HTTPClient struct {
	config     *config.CoinsApiConfig
	httpClient *http.Client
}

// NewHTTPClient creates a new HTTP client
func NewHTTPClient(cfg *config.CoinsApiConfig) *HTTPClient {
	return &HTTPClient{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Get executes a signed GET request (params go into URL query string with signature)
func (c *HTTPClient) Get(endpoint string, urlBuilder *util.UrlBuilder, result interface{}) error {
	finalBuilder := util.NewUrlBuilder(c.config.BaseURL + "/" + endpoint)

	// Copy params from input builder
	if urlBuilder != nil {
		for k, v := range urlBuilder.GetParameters() {
			finalBuilder.AddParameter(k, v)
		}
	}

	// Add timestamp and recvWindow
	finalBuilder.AddParameter("timestamp", time.Now().UnixMilli())
	if c.config.RecvWindow > 0 {
		finalBuilder.AddParameter("recvWindow", c.config.RecvWindow)
	}

	// Generate signature
	signatureData := finalBuilder.BuildQueryString()
	signature := util.GenerateSignature(signatureData, c.config.SecretKey)
	finalBuilder.AddParameter("signature", signature)

	fullURL := finalBuilder.Build()

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to create request", err)
	}

	req.Header.Set("X-COINS-APIKEY", c.config.APIKey)
	return c.executeRequest(req, result)
}

// Post executes a signed POST request (params go into URL query string with signature, empty JSON body)
func (c *HTTPClient) Post(endpoint string, urlBuilder *util.UrlBuilder, result interface{}) error {
	finalBuilder := util.NewUrlBuilder(c.config.BaseURL + "/" + endpoint)

	// Copy params from input builder
	if urlBuilder != nil {
		for k, v := range urlBuilder.GetParameters() {
			finalBuilder.AddParameter(k, v)
		}
	}

	// Add timestamp and recvWindow
	finalBuilder.AddParameter("timestamp", time.Now().UnixMilli())
	if c.config.RecvWindow > 0 {
		finalBuilder.AddParameter("recvWindow", c.config.RecvWindow)
	}

	// Generate signature
	signatureData := finalBuilder.BuildQueryString()
	signature := util.GenerateSignature(signatureData, c.config.SecretKey)
	finalBuilder.AddParameter("signature", signature)

	fullURL := finalBuilder.Build()

	req, err := http.NewRequest("POST", fullURL, bytes.NewReader([]byte("")))
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to create request", err)
	}

	req.Header.Set("X-COINS-APIKEY", c.config.APIKey)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	return c.executeRequest(req, result)
}

// PostWithBody executes a POST request with URL-encoded form body.
// The request object is converted to form parameters, signed, and sent as application/x-www-form-urlencoded.
func (c *HTTPClient) PostWithBody(endpoint string, requestBody interface{}, result interface{}) error {
	return c.PostWithBodyAndQuery(endpoint, "", requestBody, result)
}

// PostWithBodyAndQuery executes a POST request with URL-encoded form body and optional query string.
func (c *HTTPClient) PostWithBodyAndQuery(endpoint string, queryString string, requestBody interface{}, result interface{}) error {
	// Convert request body to map
	jsonBytes, err := json.Marshal(requestBody)
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to marshal request body", err)
	}
	var requestMap map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &requestMap); err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to unmarshal request body to map", err)
	}

	// Create UrlBuilder for parameter management
	paramBuilder := util.NewUrlBuilder("")
	for k, v := range requestMap {
		if v != nil {
			paramBuilder.AddParameter(k, v)
		}
	}
	paramBuilder.AddParameter("timestamp", time.Now().UnixMilli())
	if c.config.RecvWindow > 0 {
		paramBuilder.AddParameter("recvWindow", c.config.RecvWindow)
	}

	// Build signature
	signatureData := paramBuilder.BuildQueryString()
	signature := util.GenerateSignature(signatureData, c.config.SecretKey)
	paramBuilder.AddParameter("signature", signature)

	// Build form body
	sortedParams := paramBuilder.GetParameters()
	formValues := url.Values{}
	for k, v := range sortedParams {
		formValues.Set(k, v)
	}

	apiURL := c.config.BaseURL + "/" + endpoint

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader([]byte(formValues.Encode())))
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to create request", err)
	}

	req.Header.Set("X-COINS-APIKEY", c.config.APIKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return c.executeRequest(req, result)
}

// PostJSON executes a POST request with JSON body (application/json).
// Signature is computed over the JSON body and placed in headers along with timestamp.
func (c *HTTPClient) PostJSON(endpoint string, requestBody interface{}, result interface{}) error {
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to marshal request body", err)
	}

	signature := util.GenerateSignature(string(jsonBody), c.config.SecretKey)
	apiURL := c.config.BaseURL + "/" + endpoint
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(jsonBody))
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to create request", err)
	}

	req.Header.Set("X-COINS-APIKEY", c.config.APIKey)
	req.Header.Set("timestamp", timestamp)
	req.Header.Set("signature", signature)
	req.Header.Set("Content-Type", "application/json")
	return c.executeRequest(req, result)
}

// Delete executes a signed DELETE request
func (c *HTTPClient) Delete(endpoint string, urlBuilder *util.UrlBuilder, result interface{}) error {
	finalBuilder := util.NewUrlBuilder(c.config.BaseURL + "/" + endpoint)

	// Copy params from input builder
	if urlBuilder != nil {
		for k, v := range urlBuilder.GetParameters() {
			finalBuilder.AddParameter(k, v)
		}
	}

	// Add timestamp and recvWindow
	finalBuilder.AddParameter("timestamp", time.Now().UnixMilli())
	if c.config.RecvWindow > 0 {
		finalBuilder.AddParameter("recvWindow", c.config.RecvWindow)
	}

	// Generate signature
	signatureData := finalBuilder.BuildQueryString()
	signature := util.GenerateSignature(signatureData, c.config.SecretKey)
	finalBuilder.AddParameter("signature", signature)

	fullURL := finalBuilder.Build()

	req, err := http.NewRequest("DELETE", fullURL, nil)
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to create request", err)
	}

	req.Header.Set("X-COINS-APIKEY", c.config.APIKey)
	return c.executeRequest(req, result)
}

// executeRequest sends the HTTP request and parses the response
func (c *HTTPClient) executeRequest(req *http.Request, result interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "Network error: "+err.Error(), err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return exception.NewCoinsApiExceptionWithCause(-1, "failed to read response body", err)
	}

	responseBody := string(bodyBytes)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return exception.NewCoinsApiException(resp.StatusCode, fmt.Sprintf("HTTP error: %d - %s", resp.StatusCode, responseBody))
	}

	if responseBody == "" {
		return nil
	}

	// Check for API error in response (code or status fields)
	var jsonNode map[string]interface{}
	if json.Unmarshal(bodyBytes, &jsonNode) == nil {
		if code, ok := jsonNode["code"]; ok {
			var errorCode int
			switch v := code.(type) {
			case float64:
				errorCode = int(v)
			}
			if errorCode != 0 {
				errorMsg := "Unknown error"
				if msg, ok := jsonNode["msg"]; ok {
					errorMsg = fmt.Sprintf("%v", msg)
				}
				return exception.NewCoinsApiException(errorCode, errorMsg)
			}
		} else if status, ok := jsonNode["status"]; ok {
			var statusCode int
			switch v := status.(type) {
			case float64:
				statusCode = int(v)
			}
			if statusCode != 0 {
				errorMsg := "Unknown error"
				if errField, ok := jsonNode["error"]; ok {
					errorMsg = fmt.Sprintf("%v", errField)
				}
				return exception.NewCoinsApiException(statusCode, errorMsg)
			}
		}
	}

	if result != nil {
		if err := json.Unmarshal(bodyBytes, result); err != nil {
			return exception.NewCoinsApiExceptionWithCause(-1, "failed to unmarshal response", err)
		}
	}

	return nil
}
