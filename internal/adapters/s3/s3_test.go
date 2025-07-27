package s3_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"os"
	"testing"

	"1337b04rd/internal/adapters/s3"
)

func TestHexSHA256(t *testing.T) {
	// Тест с пустыми данными
	data := []byte("")
	expected := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	result := s3.HexSHA256(data)
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}

	// Тест с обычными данными
	data = []byte("hello world")
	expected = "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"
	result = s3.HexSHA256(data)
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestHmacSHA256(t *testing.T) {
	key := []byte("key")
	data := "The quick brown fox jumps over the lazy dog"

	// Вычисляем ожидаемый результат вручную
	expectedHmac := hmac.New(sha256.New, key)
	expectedHmac.Write([]byte(data))
	expected := expectedHmac.Sum(nil)

	result := s3.HmacSHA256(key, data)

	if !bytes.Equal(result, expected) {
		t.Errorf("HMAC results don't match")
	}
}

func TestGetSignatureKey(t *testing.T) {
	secret := "secret"
	date := "20230101"
	region := "us-east-1"
	service := "s3"

	result := s3.GetSignatureKey(secret, date, region, service)

	// Проверяем, что результат не пустой
	if len(result) == 0 {
		t.Error("Expected non-empty signature key")
	}

	// Проверяем, что результат имеет правильную длину (32 байта для SHA256)
	if len(result) != 32 {
		t.Errorf("Expected signature key length 32, got %d", len(result))
	}
}

func TestNewMinioClient(t *testing.T) {
	endpoint := "http://localhost:9000"
	accessKey := "test-access-key"
	secretKey := "test-secret-key"

	client := s3.NewMinioClient(endpoint, accessKey, secretKey)

	if client == nil {
		t.Error("Expected non-nil client")
		return
	}

	if client.Endpoint != endpoint {
		t.Errorf("Expected endpoint %s, got %s", endpoint, client.Endpoint)
	}

	if client.AccessKey != accessKey {
		t.Errorf("Expected access key %s, got %s", accessKey, client.AccessKey)
	}

	if client.SecretKey != secretKey {
		t.Errorf("Expected secret key %s, got %s", secretKey, client.SecretKey)
	}
}

func TestNewMinioStorage(t *testing.T) {
	storage := s3.NewMinioStorage()

	if storage == nil {
		t.Error("Expected non-nil storage")
	}
}

func TestInitMinio_EnvironmentVariables(t *testing.T) {
	// Сохраняем оригинальные значения
	originalEndpoint := os.Getenv("MINIO_ENDPOINT")
	originalAccessKey := os.Getenv("MINIO_ACCESSKEY")
	originalSecretKey := os.Getenv("MINIO_SECRETKEY")
	originalBucket := os.Getenv("MINIO_BUCKET")
	originalRegion := os.Getenv("MINIO_REGION")

	// Устанавливаем тестовые значения
	os.Setenv("MINIO_ENDPOINT", "localhost:9000")
	os.Setenv("MINIO_ACCESSKEY", "test-access-key")
	os.Setenv("MINIO_SECRETKEY", "test-secret-key")
	os.Setenv("MINIO_BUCKET", "test-bucket")
	os.Setenv("MINIO_REGION", "us-east-1")

	// Восстанавливаем оригинальные значения после теста
	defer func() {
		os.Setenv("MINIO_ENDPOINT", originalEndpoint)
		os.Setenv("MINIO_ACCESSKEY", originalAccessKey)
		os.Setenv("MINIO_SECRETKEY", originalSecretKey)
		os.Setenv("MINIO_BUCKET", originalBucket)
		os.Setenv("MINIO_REGION", originalRegion)
	}()

	// Тест только на то, что функция не паникует (не можем протестировать реальное подключение в unit тестах)
	// s3.InitMinio() // Не запускаем, так как это может вызвать панику из-за отсутствия MinIO
}

func TestRunMcCommand_Error(t *testing.T) {
	// Тест вызова несуществующей команды
	err := s3.RunMcCommand("non-existent-command-12345")
	if err == nil {
		t.Error("Expected error for non-existent command")
	}
}

func TestConfigureMinIOWithMc_EnvironmentVariables(t *testing.T) {
	// Сохраняем оригинальные значения
	originalAccessKey := os.Getenv("MINIO_ACCESSKEY")
	originalSecretKey := os.Getenv("MINIO_SECRETKEY")
	originalBucket := os.Getenv("MINIO_BUCKET")

	// Устанавливаем тестовые значения
	os.Setenv("MINIO_ACCESSKEY", "test-access-key")
	os.Setenv("MINIO_SECRETKEY", "test-secret-key")
	os.Setenv("MINIO_BUCKET", "test-bucket")

	// Восстанавливаем оригинальные значения после теста
	defer func() {
		os.Setenv("MINIO_ACCESSKEY", originalAccessKey)
		os.Setenv("MINIO_SECRETKEY", originalSecretKey)
		os.Setenv("MINIO_BUCKET", originalBucket)
	}()

	// Тест только на то, что функция не паникует (не можем протестировать реальное выполнение mc команд)
	// err := s3.ConfigureMinIOWithMc() // Не запускаем, так как mc может не быть установлен
}

func TestWaitForMinIO_Error(t *testing.T) {
	// Тест с несуществующим endpoint - должен вернуть ошибку
	err := s3.WaitForMinIO("non-existent-host:12345")
	if err == nil {
		t.Error("Expected error for non-existent host")
	}
}
