# LetIt Go SDK

A professional Go client for the LetIt API, featuring high-performance support for **Microposts** and **Job** management.

## API Documentation

For detailed information on the underlying REST API, endpoints, and authentication schemas, please visit the official documentation:
* **API Reference**: https://api.letit.com/docs/client/

## Features

* **Job Management**: Full support for creating job postings with company logos, descriptions, and metadata.
* **Micropost System**: Create text posts or file-based updates with community-specific targeting.
* **Context Support**: Full `context.Context` support for timeouts and cancellations in every request.

## Installation

```bash
go get github.com/Businnect/letit_go

```

## Quick Start

### Initialize the Client

The client can be initialized with an explicit API key and base URL.

```go
import "github.com/Businnect/letit_go"

func main() {
    // Pass the API key and Base URL
    client := letit.NewClient("your-api-token", "https://api.letit.com")
}

```

### Create a Job with Company Logo

The SDK handles the `multipart` form construction and file streaming automatically.

```go
import (
    "context"
    "os"
    "github.com/Businnect/letit_go/resources"
)

// Open your logo file
file, _ := os.Open("logo.png")
defer file.Close()

req := resources.CreateUserJobRequest{
    CompanyName:        "Acme Corp",
    CompanyDescription: "Building next-gen developer tools",
    CompanyWebsite:     "https://acme.example",
    JobTitle:           "Senior Go Developer",
    JobDescription:     "Building next-gen SDKs",
    JobHowToApply:      "https://acme.example/careers",
    CompanyLogo: &resources.FilePayload{
        Filename: "logo.png",
        Reader:   file,
    },
}

resp, err := client.Job.CreateWithCompany(context.Background(), req)
if err != nil {
    panic(err)
}
fmt.Printf("Job created successfully: %s\n", resp.Slug)

```

### Create a Micropost

Create a post with a title and a body.

```go
title := "New Update"
req := resources.CreateMicropostRequest{
    Title: &title,
    Body:  "The Go SDK is now live!",
}

resp, err := client.Micropost.Create(context.Background(), req)
if err != nil {
    panic(err)
}
fmt.Printf("Post created with ID: %s\n", resp.PublicID)

```

## What the Server Needs

- A post needs a title. Only a comment may leave it out.
- A job needs a company logo, sent as an image. Without one the server answers `Missing required field: company_logo`.
- Create an API token in [your developer settings](https://letit.com/settings/developer).

## Tests

```bash
go test ./...
```

The tests use a local mock and send nothing to LetIt. Set `LETIT_TEST_TOKEN` to also run one live test, which only reads the list of published articles.

## License

MIT
