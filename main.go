package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

var BASE_URL = "https://timetableapi.ptv.vic.gov.au"

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	endpoint := "/v3/routes"
	DEV_ID := os.Getenv("USER_ID")
	API_KEY := os.Getenv("API_KEY")

	url, errGetURL := getURL(endpoint, API_KEY, DEV_ID)
	if errGetURL != nil {
		return
	}
	_, errResp := http.Get(url)
	if errResp != nil {
		return
	}

}

func getURL(endpoint, apiKey, devID string) (string, error) {
	if apiKey == "" || devID == "" {
		fmt.Printf("Missing apiKey or devID")
		return "", fmt.Errorf("failed to get URL, missing apiKey or devID")
	}

	keyBytes := []byte(apiKey)
	operator := "?"
	if strings.Contains(endpoint, operator) {
		operator = "&"
	}

	devID = fmt.Sprintf("devid=%s", devID)
	uriWithDevId := fmt.Sprintf("%s%s%s", endpoint, operator, devID)

	encodedURI := []byte(uriWithDevId)

	hasher := hmac.New(sha1.New, keyBytes)
	_, _ = hasher.Write(encodedURI)
	bytesSigned := hasher.Sum(nil)

	signature := fmt.Sprintf("%X", bytesSigned)

	uriWithSignature := fmt.Sprintf("&signature=%s", signature)
	finalURL := fmt.Sprintf("%s%s%s", BASE_URL, uriWithDevId, uriWithSignature)
	return finalURL, nil
}
