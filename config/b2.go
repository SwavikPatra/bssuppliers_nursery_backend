package config

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/gin-gonic/gin"
)

// GenerateB2SignedURL returns a signed URL for a given file in the B2 bucket, valid for 15 minutes
func GenerateB2SignedURL(fileName string) (string, error) {
	keyID := os.Getenv("B2_KEY_ID")
	appKey := os.Getenv("B2_APPLICATION_KEY")
	bucket := os.Getenv("B2_BUCKET_NAME")
	endpoint := "https://s3.us-east-005.backblazeb2.com"

	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String("us-east-005"),
		Endpoint:         aws.String(endpoint),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(keyID, appKey, ""),
	})
	if err != nil {
		return "", err
	}

	svc := s3.New(sess)
	req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(fileName),
	})
	urlStr, err := req.Presign(15 * time.Minute)
	if err != nil {
		return "", err
	}
	return urlStr, nil
}

// B2AuthResponse matches the v3 API response structure
type B2AuthResponse struct {
	AccountId string `json:"accountId"`
	AuthToken string `json:"authorizationToken"`
	ApiInfo   struct {
		StorageApi struct {
			ApiUrl      string `json:"apiUrl"`
			DownloadURL string `json:"downloadUrl"`
		} `json:"storageApi"`
	} `json:"apiInfo"`
}

type B2GetUploadURLResponse struct {
	BucketID  string `json:"bucketId"`
	UploadURL string `json:"uploadUrl"`
	AuthToken string `json:"authorizationToken"`
}

var (
	b2AuthToken string
	b2AccountId string
	b2ApiUrl    string // dynamic per-account API host from auth response
	b2UploadURL string
	b2BucketID  string
	b2Client    *http.Client
	reAuthTime  time.Time
)

func InitB2() {
	keyID := os.Getenv("B2_KEY_ID")
	appKey := os.Getenv("B2_APPLICATION_KEY")
	bucketName := os.Getenv("B2_BUCKET_NAME")
	if keyID == "" || appKey == "" || bucketName == "" {
		log.Println("B2 env vars not set, skipping B2 init")
		return
	}

	b2Client = &http.Client{Timeout: 30 * time.Second}

	// Step 1: Get bucket ID (also triggers authorizeAccount internally)
	bucketID, err := getBucketID(keyID, appKey, bucketName)
	if err != nil {
		log.Printf("Failed to get bucket ID: %v", err)
		return
	}
	b2BucketID = bucketID

	// Step 2: Get upload URL (requires b2BucketID to be set first)
	if err := getUploadURL(); err != nil {
		log.Printf("Failed to get upload URL: %v", err)
		return
	}

	log.Println("Backblaze B2 initialized successfully")
}

// UploadToB2 uploads a file from a multipart form field to B2
func UploadToB2(c *gin.Context, bucketName, formFieldName string) (string, error) {
	if b2UploadURL == "" || b2BucketID == "" {
		return "", fmt.Errorf("B2 not initialized")
	}

	file, err := c.FormFile(formFieldName)
	if err != nil {
		return "", fmt.Errorf("failed to get form file: %w", err)
	}

	return UploadFileHeaderToB2(file, bucketName)
}

// UploadFileHeaderToB2 uploads a multipart.FileHeader to B2
func UploadFileHeaderToB2(file *multipart.FileHeader, bucketName string) (string, error) {
	if b2UploadURL == "" || b2BucketID == "" {
		return "", fmt.Errorf("B2 not initialized")
	}

	f, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	// Read file bytes so we can compute SHA1 and re-use the body
	fileBytes, err := io.ReadAll(f)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Compress image if it's an image file
	filename := filepath.Base(file.Filename)
	if IsImageFile(file) {
		var compressedBytes []byte
		compressedBytes, filename, err = CompressImage(fileBytes, filename)
		if err != nil {
			log.Printf("Image compression failed for %s: %v, uploading original", file.Filename, err)
		} else {
			fileBytes = compressedBytes
			log.Printf("Successfully compressed image %s to %s", file.Filename, filename)
		}
	}

	// Re-authorize if token is older than 20 minutes
	if time.Since(reAuthTime) > 20*time.Minute {
		if err := authorizeAccount(); err != nil {
			return "", fmt.Errorf("re-auth failed: %w", err)
		}
		if err := getUploadURL(); err != nil {
			return "", fmt.Errorf("failed to refresh upload URL: %w", err)
		}
	}

	// Compute SHA1 of file content (required by B2)
	h := sha1.New()
	h.Write(fileBytes)
	sha1Hash := fmt.Sprintf("%x", h.Sum(nil))

	// URL-encode the filename to handle spaces and special characters
	encodedFilename := url.QueryEscape(filename)

	req, err := http.NewRequest("POST", b2UploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", b2AuthToken)
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Length", strconv.FormatInt(int64(len(fileBytes)), 10))
	req.Header.Set("X-Bz-File-Name", encodedFilename) // Required by B2
	req.Header.Set("X-Bz-Content-Sha1", sha1Hash)     // Required by B2
	req.ContentLength = int64(len(fileBytes))

	resp, err := b2Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("upload failed: %s — %s", resp.Status, string(body))
	}

	// Parse response to get the actual stored file name
	var uploadResult struct {
		FileName string `json:"fileName"`
	}
	if err := json.Unmarshal(body, &uploadResult); err != nil {
		uploadResult.FileName = filename
	}

	// Construct public download URL
	publicURL := fmt.Sprintf("https://f005.backblazeb2.com/file/%s/%s", bucketName, uploadResult.FileName)
	return publicURL, nil
}

func UploadFileToB2WithKey(file *multipart.FileHeader, bucketName, fileKey string) (string, error) {
	if b2UploadURL == "" || b2BucketID == "" {
		return "", fmt.Errorf("B2 not initialized")
	}

	f, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	// Read file bytes so we can compute SHA1 and re-use the body
	fileBytes, err := io.ReadAll(f)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Extract base filename for compression
	originalFilename := filepath.Base(fileKey)

	// Compress image if it's an image file
	filename := originalFilename
	if IsImageFile(file) {
		var compressedBytes []byte
		compressedBytes, filename, err = CompressImage(fileBytes, filename)
		if err != nil {
			log.Printf("Image compression failed for %s: %v, uploading original", file.Filename, err)
		} else {
			fileBytes = compressedBytes
			log.Printf("Successfully compressed image %s to %s (using key %s)", file.Filename, filename, fileKey)
		}
	}

	// Re-authorize if token is older than 20 minutes
	if time.Since(reAuthTime) > 20*time.Minute {
		if err := authorizeAccount(); err != nil {
			return "", fmt.Errorf("re-auth failed: %w", err)
		}
		if err := getUploadURL(); err != nil {
			return "", fmt.Errorf("failed to refresh upload URL: %w", err)
		}
	}

	// Compute SHA1 of file content (required by B2)
	h := sha1.New()
	h.Write(fileBytes)
	sha1Hash := fmt.Sprintf("%x", h.Sum(nil))

	// Use the provided fileKey for storage name, encoded
	encodedFileKey := url.QueryEscape(fileKey)

	req, err := http.NewRequest("POST", b2UploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", b2AuthToken)
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Length", strconv.FormatInt(int64(len(fileBytes)), 10))
	req.Header.Set("X-Bz-File-Name", encodedFileKey) // Use custom key
	req.Header.Set("X-Bz-Content-Sha1", sha1Hash)    // Required by B2
	req.ContentLength = int64(len(fileBytes))

	resp, err := b2Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("upload failed: %s — %s", resp.Status, string(body))
	}

	// Parse response to get the actual stored file name
	var uploadResult struct {
		FileName string `json:"fileName"`
	}
	if err := json.Unmarshal(body, &uploadResult); err != nil {
		uploadResult.FileName = fileKey
	}

	// Construct public download URL
	publicURL := fmt.Sprintf("https://f005.backblazeb2.com/file/%s/%s", bucketName, uploadResult.FileName)
	return publicURL, nil
}

func authorizeAccount() error {
	keyID := os.Getenv("B2_KEY_ID")
	appKey := os.Getenv("B2_APPLICATION_KEY")

	credentials := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", keyID, appKey)))

	req, err := http.NewRequest("GET", "https://api.backblazeb2.com/b2api/v3/b2_authorize_account", nil)
	if err != nil {
		return fmt.Errorf("failed to create auth request: %w", err)
	}
	req.Header.Set("Authorization", "Basic "+credentials)

	resp, err := b2Client.Do(req)
	if err != nil {
		return fmt.Errorf("auth request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("B2 authorize_account response (%d): %s", resp.StatusCode, string(body))

	if resp.StatusCode != 200 {
		return fmt.Errorf("authorization failed: %s — %s", resp.Status, string(body))
	}

	var authResp B2AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return fmt.Errorf("failed to decode auth response: %w", err)
	}

	b2AccountId = authResp.AccountId
	b2AuthToken = authResp.AuthToken
	b2ApiUrl = authResp.ApiInfo.StorageApi.ApiUrl // e.g. https://api005.backblazeb2.com
	reAuthTime = time.Now()

	log.Printf("B2 authorized successfully, accountId: %s, apiUrl: %s", b2AccountId, b2ApiUrl)
	return nil
}

func getBucketID(keyID, appKey, bucketName string) (string, error) {
	// authorizeAccount sets b2AccountId, b2AuthToken, and b2ApiUrl
	if err := authorizeAccount(); err != nil {
		return "", fmt.Errorf("authorization failed: %w", err)
	}

	payload := fmt.Sprintf(`{"accountId":"%s","bucketName":"%s"}`, b2AccountId, bucketName)

	// Use the dynamic apiUrl from auth — NOT the hardcoded global endpoint
	listURL := b2ApiUrl + "/b2api/v3/b2_list_buckets"
	req, err := http.NewRequest("POST", listURL, bytes.NewBufferString(payload))
	if err != nil {
		return "", fmt.Errorf("failed to create list_buckets request: %w", err)
	}
	req.Header.Set("Authorization", b2AuthToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := b2Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("list_buckets request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	log.Printf("B2 list_buckets response (%d): %s", resp.StatusCode, string(bodyBytes))

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("list_buckets failed: %s — %s", resp.Status, string(bodyBytes))
	}

	var result struct {
		Buckets []struct {
			ID   string `json:"bucketId"`
			Name string `json:"bucketName"`
		} `json:"buckets"`
	}
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", fmt.Errorf("failed to decode list_buckets response: %w", err)
	}

	if len(result.Buckets) == 0 {
		return "", fmt.Errorf("bucket not found: %s", bucketName)
	}

	log.Printf("B2 bucket found: %s (id: %s)", result.Buckets[0].Name, result.Buckets[0].ID)
	return result.Buckets[0].ID, nil
}

func getUploadURL() error {
	if b2BucketID == "" {
		return fmt.Errorf("b2BucketID is not set — call getBucketID first")
	}

	payload := fmt.Sprintf(`{"bucketId":"%s"}`, b2BucketID)

	// Use the dynamic apiUrl from auth — NOT the hardcoded global endpoint
	uploadURLEndpoint := b2ApiUrl + "/b2api/v3/b2_get_upload_url"
	req, err := http.NewRequest("POST", uploadURLEndpoint, bytes.NewBufferString(payload))
	if err != nil {
		return fmt.Errorf("failed to create get_upload_url request: %w", err)
	}
	req.Header.Set("Authorization", b2AuthToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := b2Client.Do(req)
	if err != nil {
		return fmt.Errorf("get_upload_url request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("B2 get_upload_url response (%d): %s", resp.StatusCode, string(body))

	if resp.StatusCode != 200 {
		return fmt.Errorf("get_upload_url failed: %s — %s", resp.Status, string(body))
	}

	var uploadResp B2GetUploadURLResponse
	if err := json.Unmarshal(body, &uploadResp); err != nil {
		return fmt.Errorf("failed to decode get_upload_url response: %w", err)
	}

	b2UploadURL = uploadResp.UploadURL
	b2AuthToken = uploadResp.AuthToken // B2 returns a new token scoped to this upload URL

	log.Printf("B2 upload URL obtained successfully")
	return nil
}

// DeleteFromB2 deletes a file from B2 bucket
func DeleteFromB2(bucketName, fileName string) error {
	if b2AuthToken == "" || b2AccountId == "" {
		return fmt.Errorf("B2 not initialized")
	}

	// Re-authorize if token is older than 20 minutes
	if time.Since(reAuthTime) > 20*time.Minute {
		if err := authorizeAccount(); err != nil {
			return fmt.Errorf("re-auth failed: %w", err)
		}
	}

	endpoint := "https://s3.us-east-005.backblazeb2.com"
	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String("us-east-005"),
		Endpoint:         aws.String(endpoint),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(os.Getenv("B2_KEY_ID"), os.Getenv("B2_APPLICATION_KEY"), ""),
	})
	if err != nil {
		return fmt.Errorf("failed to create S3 session: %w", err)
	}

	svc := s3.New(sess)
	_, err = svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(fileName),
	})
	if err != nil {
		log.Printf("Failed to delete %s from B2: %v", fileName, err)
		return err
	}

	log.Printf("Successfully deleted %s from B2", fileName)
	return nil
}
