package s3

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

func createBucket(endpoint, accessKey, secretKey, bucketName, region string) {
	method := "PUT"
	t := time.Now().UTC()
	amzDate := t.Format("20060102T150405Z")
	shortDate := t.Format("20060102")

	payloadHash := HexSHA256([]byte(""))
	canonicalURI := "/" + bucketName
	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", endpoint, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := fmt.Sprintf("%s\n%s\n\n%s\n%s\n%s", method, canonicalURI, canonicalHeaders, signedHeaders, payloadHash)

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", shortDate, region)
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDate, credentialScope, HexSHA256([]byte(canonicalRequest)))
	signingKey := GetSignatureKey(secretKey, shortDate, region, "s3")
	signature := hex.EncodeToString(HmacSHA256(signingKey, stringToSign))

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		accessKey, credentialScope, signedHeaders, signature)

	url := fmt.Sprintf("http://%s/%s", endpoint, bucketName)
	req, _ := http.NewRequest(method, url, nil)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("Authorization", authHeader)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("Bucket creation error:", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		fmt.Println("Bucket created successfully.")
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Println("Bucket creation failed:", resp.Status)
		fmt.Println(string(body))
	}
}

func (m *MinoStorage) UploadToMinIO(filename, bucketType string, fileBytes []byte) (string, error) {
	method := "PUT"

	// Определяем, в какой бакет загружать файл
	var bucketName string
	if bucketType == "posts" {
		bucketName = postBucket
	} else if bucketType == "comments" {
		bucketName = commentsBucket
	} else {
		return "", fmt.Errorf("invalid bucket type: %s", bucketType)
	}

	t := time.Now().UTC()
	amzDate := t.Format("20060102T150405Z")
	shortDate := t.Format("20060102")
	payloadHash := HexSHA256(fileBytes)
	canonicalURI := "/" + bucketName + "/" + filename

	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", endpoint, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := fmt.Sprintf("%s\n%s\n\n%s\n%s\n%s", method, canonicalURI, canonicalHeaders, signedHeaders, payloadHash)

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", shortDate, region)
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDate, credentialScope, HexSHA256([]byte(canonicalRequest)))

	signingKey := GetSignatureKey(secretKey, shortDate, region, "s3")
	signature := hex.EncodeToString(HmacSHA256(signingKey, stringToSign))

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		accessKey, credentialScope, signedHeaders, signature)

	url := fmt.Sprintf("http://%s/%s/%s", endpoint, bucketName, filename)
	req, _ := http.NewRequest(method, url, bytes.NewReader(fileBytes))
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("MinIO upload failed: %s\n%s", resp.Status, string(body))
	}
	log.Printf("[INFO] GetPostByID: fetching post by url %s", url)

	return strings.Replace(url, "minio", "localhost", 1), nil
}
