package s3

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
	"log"
)


func StoreObject() {
	endpoint := "localhost:9000" // use "localhost:9000" if running outside Docker
	accessKey := "minioadmin"
	secretKey := "minioadmin"
	bucket := "newbacket"
	objectKey := "hello.txt"
	region := "us-east-1"
	filePath := "hello.txt"

	// Step 1: Create bucket if not exists
	createBucket(endpoint, accessKey, secretKey, bucket, region)

	// Step 2: Upload file
	uploadFile(endpoint, accessKey, secretKey, bucket, objectKey, region, filePath)

	fmt.Println("✅ Registration to MinIO complete.")
}

// ===== HELPER FUNCTIONS =====

func hexSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func getSignatureKey(secret, date, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secret), date)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	kSigning := hmacSHA256(kService, "aws4_request")
	return kSigning
}

func createBucket(endpoint, accessKey, secretKey, bucketName, region string) {
	method := "PUT"
	t := time.Now().UTC()
	amzDate := t.Format("20060102T150405Z")
	shortDate := t.Format("20060102")

	payloadHash := hexSHA256([]byte(""))
	canonicalURI := "/" + bucketName
	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", endpoint, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := fmt.Sprintf("%s\n%s\n\n%s\n%s\n%s", method, canonicalURI, canonicalHeaders, signedHeaders, payloadHash)

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", shortDate, region)
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDate, credentialScope, hexSHA256([]byte(canonicalRequest)))
	signingKey := getSignatureKey(secretKey, shortDate, region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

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


func uploadFile(endpoint, accessKey, secretKey, bucket, objectKey, region, filePath string) {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal("Failed to read file:", err)
	}

	method := "PUT"
	t := time.Now().UTC()
	amzDate := t.Format("20060102T150405Z")
	shortDate := t.Format("20060102")
	payloadHash := hexSHA256(fileData)

	canonicalURI := "/" + bucket + "/" + objectKey
	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", endpoint, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := fmt.Sprintf("%s\n%s\n\n%s\n%s\n%s", method, canonicalURI, canonicalHeaders, signedHeaders, payloadHash)

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", shortDate, region)
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDate, credentialScope, hexSHA256([]byte(canonicalRequest)))

	signingKey := getSignatureKey(secretKey, shortDate, region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		accessKey, credentialScope, signedHeaders, signature)

	url := fmt.Sprintf("http://%s/%s/%s", endpoint, bucket, objectKey)
	req, _ := http.NewRequest(method, url, bytes.NewReader(fileData))
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "text/plain")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("Upload error:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Println("✅ File uploaded:", objectKey)
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Println("❌ Upload failed:", resp.Status)
		fmt.Println(string(body))
	}
}
