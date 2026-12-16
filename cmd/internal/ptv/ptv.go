package ptv

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"myStop/cmd/internal/config"
	"net/http"
	"strings"
)

var BASE_URL = "https://timetableapi.ptv.vic.gov.au"

// Used to make Get Requests to PTV API and using generics
// to allow usage to get responses for all struct
func Get[T any](endpoint string, clientConfig *config.Config) (T, error) {
	var result T

	finalUrl, errUrl := GetURL(endpoint, clientConfig)
	if errUrl != nil {
		slog.Error("failed to get final signed url", "error", errUrl)
		return result, errors.New("ailed to get final signed url")
	}

	resp, errGet := http.Get(finalUrl)
	if errGet != nil {
		slog.Error("failed to make get call to url", "error", errGet, "url", finalUrl)
		return result, errors.New("failed to make get call to url")

	}

	body, errRead := io.ReadAll(resp.Body)
	if errRead != nil {
		slog.Error("failed to read body of response on get call to url", "error", errRead, "url", finalUrl)
		return result, errors.New("failed to make get call to url")
	}
	defer resp.Body.Close()

	errUnmarshal := json.Unmarshal(body, &result)
	if errUnmarshal != nil {
		slog.Error("failed to unmarshal body on get call to url", "error", errUnmarshal, "url", finalUrl)
		return result, errors.New("failed to make get call to url")
	}

	return result, nil
}

func GetURL(endpoint string, clientConfig *config.Config) (string, error) {
	apiKey := clientConfig.GetApiKey()
	devID := clientConfig.GetDevID()

	if apiKey == "" || devID == "" {
		fmt.Printf("Missing apiKey or devID")
		return "", fmt.Errorf("failed to get URL, missing apiKey or devID")
	}

	// building the whole url without signature and base url
	// used to create signature
	operator := "?"
	if strings.Contains(endpoint, operator) {
		operator = "&"
	}
	devID = fmt.Sprintf("devid=%s", devID)
	uriWithDevId := fmt.Sprintf("%s%s%s", endpoint, operator, devID)

	encodedURI := []byte(uriWithDevId)
	keyBytes := []byte(apiKey)

	hasher := hmac.New(sha1.New, keyBytes)
	_, _ = hasher.Write(encodedURI)
	bytesSigned := hasher.Sum(nil)

	signature := fmt.Sprintf("%X", bytesSigned)

	uriWithSignature := fmt.Sprintf("&signature=%s", signature)
	finalURL := fmt.Sprintf("%s%s%s", BASE_URL, uriWithDevId, uriWithSignature)
	return finalURL, nil
}
