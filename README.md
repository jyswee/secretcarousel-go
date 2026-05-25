# secretcarousel-go

Go SDK for SecretCarousel — the agent-native secret vault.

## Install

```bash
go get github.com/jyswee/secretcarousel-go
```

## Quick Start

```go
package main

import (
    sc "github.com/jyswee/secretcarousel-go"
)

func main() {
    client := sc.NewClient("sc_free_...", "https://secretcarousel.com")

    // Store a secret (AES-256-GCM encrypted at rest)
    secret, _ := client.CreateSecret(sc.CreateSecretInput{
        Name:       "DATABASE_URL",
        Value:      "postgres://user:pass@host/db",
        SecretType: "database-credentials",
    })

    // Retrieve (decrypted on demand)
    result, _ := client.GetSecret(secret.SecretID)
    fmt.Println(result.Value)
}
```

## Features

- Zero dependencies (stdlib net/http only)
- Context-aware requests
- AES-256-GCM encrypted storage
- Secret versioning and rotation
- Complete audit trail

## Links

- Quick Start: https://secretcarousel.com/docs/quickstart.html
- API Reference: https://secretcarousel.com/api

## License

Proprietary — Tyga.Cloud Ltd. See LICENSE file.
