package s3

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"time"
)

var (
	postsBucket    = "posts-bucket"    // Бакет для постов
	commentsBucket = "comments-bucket" // Бакет для комментариев
)

var (
	endpoint  string
	accessKey string
	secretKey string

	objectKey string
	region    string
	filePath  string
)

type MinioClient struct {
	Endpoint  string // e.g. http://minio:9000
	AccessKey string
	SecretKey string
}

func NewMinioClient(endpoint, accessKey, secretKey string) *MinioClient {
	return &MinioClient{
		Endpoint:  endpoint,
		AccessKey: accessKey,
		SecretKey: secretKey,
	}
}

type MinoStorage struct{}

func NewMinioStorage() *MinoStorage {
	return &MinoStorage{}
}

func InitMinio() {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	accessKey := os.Getenv("MINIO_ACCESSKEY")
	secretKey := os.Getenv("MINIO_SECRETKEY")
	region := os.Getenv("MINIO_REGION")

	if err := WaitForMinIO(endpoint); err != nil {
		log.Fatalf("Failed to connect to MinIO: %v", err)
	}

	// Создание бакетов
	createBucket(endpoint, accessKey, secretKey, postsBucket, region)
	createBucket(endpoint, accessKey, secretKey, commentsBucket, region)

	err := ConfigureMinIOWithMc()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ MinIO ready and both buckets are public.")
	fmt.Println("✅ Registration to MinIO complete.")
}

// ===== HELPER FUNCTIONS =====

func HexSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func HmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func GetSignatureKey(secret, date, region, service string) []byte {
	kDate := HmacSHA256([]byte("AWS4"+secret), date)
	kRegion := HmacSHA256(kDate, region)
	kService := HmacSHA256(kRegion, service)
	kSigning := HmacSHA256(kService, "aws4_request")
	return kSigning
}

func RunMcCommand(name string, args ...string) error {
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
	_ = RunMcCommand("mc", "alias", "remove", host)

	// 2. Добавим alias (host)
	err := RunMcCommand("mc", "alias", "set", host, endpoint, accessKey, secretKey)
	if err != nil {
		return fmt.Errorf("failed to set alias: %v", err)
	}

	// 3. Создаём бакет (может уже существовать)
	_ = RunMcCommand("mc", "mb", fmt.Sprintf("%s/%s", host, bucket))

	// 4. Делаем бакет публичным
	err = RunMcCommand("mc", "anonymous", "set", "download", fmt.Sprintf("%s/%s", host, bucket))
	if err != nil {
		return fmt.Errorf("failed to set public policy: %v", err)
	}

	fmt.Println("✅ MinIO bucket configured via mc (modern syntax).")
	return nil
}

func WaitForMinIO(endpoint string) error {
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
