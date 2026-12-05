// Package r2 menukar url_file "r2://<key>" (video materi di Cloudflare R2) menjadi presigned GET URL.
package r2

import (
	"context"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const Prefix = "r2://"

type Presigner struct {
	client  *s3.PresignClient
	bucket  string
	expires time.Duration
}

// New mengembalikan nil jika konfigurasi R2 belum lengkap; Sign pada nil membiarkan URL apa adanya.
func New(endpoint, bucket, accessKey, secretKey string, expires time.Duration) *Presigner {
	if endpoint == "" || bucket == "" || accessKey == "" || secretKey == "" {
		return nil
	}
	client := s3.New(s3.Options{
		Region:       "auto",
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
	})
	return &Presigner{client: s3.NewPresignClient(client), bucket: bucket, expires: expires}
}

// Sign: URL non-R2 dikembalikan apa adanya; r2:// ditukar ke presigned URL (dihitung lokal, tanpa request jaringan).
func (p *Presigner) Sign(ctx context.Context, url string) (string, error) {
	if p == nil || !strings.HasPrefix(url, Prefix) {
		return url, nil
	}
	req, err := p.client.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.bucket),
		Key:    aws.String(strings.TrimPrefix(url, Prefix)),
	}, s3.WithPresignExpires(p.expires))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}
