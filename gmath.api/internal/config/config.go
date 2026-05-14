package config

import "os"

type Config struct {
	Port             string
	DynamoDBRegion   string
	ContentTable     string
	SubmissionsTable string
	ProgressTable    string
	S3Bucket         string
	SQSQueueURL      string
	GraderLambdaName string
	InternalSecret   string
	AllowedOrigin    string
}

func Load() Config {
	return Config{
		Port:             envOrDefault("PORT", "8080"),
		DynamoDBRegion:   os.Getenv("DYNAMODB_REGION"),
		ContentTable:     envOrDefault("CONTENT_TABLE", "Content"),
		SubmissionsTable: envOrDefault("SUBMISSIONS_TABLE", "Submissions"),
		ProgressTable:    envOrDefault("PROGRESS_TABLE", "Progress"),
		S3Bucket:         os.Getenv("S3_BUCKET"),
		SQSQueueURL:      os.Getenv("SQS_QUEUE_URL"),
		GraderLambdaName: os.Getenv("GRADER_LAMBDA_NAME"),
		InternalSecret:   os.Getenv("INTERNAL_SECRET"),
		AllowedOrigin:    envOrDefault("ALLOWED_ORIGIN", "http://localhost:4200"),
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
