// Package secretcarousel provides a zero-dependency Go client for the SecretCarousel API.
//
// Usage:
//
//	client := secretcarousel.NewClient("your-api-key")
//
//	// List secrets
//	secrets, err := client.ListSecrets(ctx, nil)
//
//	// Create a secret
//	created, err := client.CreateSecret(ctx, &secretcarousel.CreateSecretInput{
//	    Name:  "DB_URL",
//	    Value: "postgres://...",
//	})
//
//	// Rotate a secret
//	result, err := client.RotateSecret(ctx, "secret-id", nil)
package secretcarousel
