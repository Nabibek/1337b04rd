package s3

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

var (
	endpoint  string
	accessKey string
	secretKey string
	bucket    string
	objectKey string
	region    string
	filePath  string
)

type MinoStorage struct {}

func NewMinioStorage() *MinoStorage

func InitMinio() {
	endpoint = os.Getenv("MINIO_ENDPOINT") // use "localhost:9000" if running outside Docker
	accessKey = os.Getenv("MINIO_ACCESSKEY")
	secretKey = os.Getenv("MINIO_SECRETKEY")
	bucket = os.Getenv("MINIO_BUCKET")
	region = os.Getenv("MINIO_REGION")
	
	if err := waitForMinIO(endpoint); err != nil {
        log.Fatalf("Failed to connect to MinIO: %v", err)
    }
	// Create bucket if not exists
	createBucket(endpoint, accessKey, secretKey, bucket, region)
	err := ConfigureMinIOWithMc()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ MinIO ready and bucket is public.")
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

func UploadToMinIO(filename string, fileBytes []byte) (string, error) {
	method := "PUT"

	t := time.Now().UTC()
	amzDate := t.Format("20060102T150405Z")
	shortDate := t.Format("20060102")
	payloadHash := hexSHA256(fileBytes)
	canonicalURI := "/" + bucket + "/" + filename

	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", endpoint, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := fmt.Sprintf("%s\n%s\n\n%s\n%s\n%s", method, canonicalURI, canonicalHeaders, signedHeaders, payloadHash)

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", shortDate, region)
	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDate, credentialScope, hexSHA256([]byte(canonicalRequest)))

	signingKey := getSignatureKey(secretKey, shortDate, region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		accessKey, credentialScope, signedHeaders, signature)

	url := fmt.Sprintf("http://%s/%s/%s", endpoint, bucket, filename)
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

	return strings.Replace(url, "minio", "localhost", 1), nil
}

func runMcCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("command failed: %s\n%s", err, string(output))
	}
	return nil
}

func ConfigureMinIOWithMc() error {
	endpoint := "http://minio:9000"
	accessKey := os.Getenv("MINIO_ACCESSKEY")
	secretKey := os.Getenv("MINIO_SECRETKEY")
	bucket := os.Getenv("MINIO_BUCKET")
	host := "local"

	// 1. Удалим старый alias
	_ = runMcCommand("mc", "alias", "remove", host)

	// 2. Добавим alias (host)
	err := runMcCommand("mc", "alias", "set", host, endpoint, accessKey, secretKey)
	if err != nil {
		return fmt.Errorf("failed to set alias: %v", err)
	}

	// 3. Создаём бакет (может уже существовать)
	_ = runMcCommand("mc", "mb", fmt.Sprintf("%s/%s", host, bucket))

	// 4. Делаем бакет публичным
	err = runMcCommand("mc", "anonymous", "set", "download", fmt.Sprintf("%s/%s", host, bucket))
	if err != nil {
		return fmt.Errorf("failed to set public policy: %v", err)
	}

	fmt.Println("✅ MinIO bucket configured via mc (modern syntax).")
	return nil
}

func waitForMinIO(endpoint string) error {
	for i := 0; i < 10; i++ {
		conn, err := net.DialTimeout("tcp", endpoint, 2*time.Second)
		if err == nil {
			conn.Close()
			return nil
		}
		log.Printf("MinIO not ready, retrying in 2s... (%d/10)", i+1)
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("MinIO not reachable after retries")
}
