package consumer_test

// These Example functions back the README's consumer quickstart and
// Marketplace snippets. They are compiled by `go test` (proving the
// snippets match the real, current API) but deliberately have no
// "Output:" comment, so the Go testing package compiles them without
// ever calling them. NewConsumer checks the Helix API key with the Helix
// API at construction time, which none of these examples can do in CI.
// Every example sets CredentialMode to types.CredentialModeSTS and no AWS
// access key, so a missing or empty HELIX_API_KEY is a construction error.

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/helix-tools/sdk-go/v2/consumer"
	"github.com/helix-tools/sdk-go/v2/types"
)

// Example_quickstart checks active subscriptions, long-polls for
// new-data notifications, and downloads what arrives.
func Example_quickstart() {
	ctx := context.Background()

	c, err := consumer.NewConsumer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	subs, err := c.ListSubscriptions(ctx, nil)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d active subscription(s)\n", len(subs))

	// Long-polls the dedicated per-consumer SQS queue; messages are
	// auto-acknowledged (deleted) by default after retrieval.
	notifications, err := c.PollNotifications(ctx, consumer.PollNotificationsOptions{})
	if err != nil {
		panic(err)
	}

	for _, n := range notifications {
		// DownloadDataset decrypts and decompresses before writing, so the
		// output is always plaintext — never name it .gz.
		outputPath := "./" + n.DatasetName + ".ndjson"
		if err := c.DownloadDataset(ctx, n.DatasetID, outputPath); err != nil {
			fmt.Printf("download %s: %v\n", n.DatasetID, err)
			continue
		}
		fmt.Printf("downloaded %s -> %s\n", n.DatasetID, outputPath)
	}
}

// Example_marketplace browses the public marketplace and subscribes to
// a paid dataset via hosted Stripe Checkout. All three methods shipped
// in v2.7.0; a 404 on CreateSubscriptionCheckout means the
// marketplace_payments feature flag isn't enabled yet.
func Example_marketplace() {
	ctx := context.Background()

	c, err := consumer.NewConsumer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	results, err := c.BrowseMarketplace(ctx, &types.MarketplaceBrowseParams{
		Category: "finance",
		Page:     1,
	})
	if err != nil {
		panic(err)
	}

	for _, ds := range results.Datasets {
		details, err := c.GetDatasetDetails(ctx, ds.ID)
		if err != nil {
			panic(err)
		}
		fmt.Println(details.Dataset.Name)
	}

	// Exactly one of DatasetID/RequestID. The SDK never opens or
	// redirects to the returned URL itself.
	checkoutURL, err := c.CreateSubscriptionCheckout(ctx, types.SubscriptionCheckoutInput{
		DatasetID: "dataset-id",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("open this URL to complete checkout:", checkoutURL)
}

// Example_listAndPoll backs the README's "Listing datasets", "Polling
// options" and "Handling API errors" snippets.
func Example_listAndPoll() {
	ctx := context.Background()

	c, err := consumer.NewConsumer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	// Every catalog field is on the row's Record — no GetDataset call per dataset.
	datasets, err := c.ListDatasets(ctx)
	if err != nil {
		panic(err)
	}
	for _, ds := range datasets {
		fmt.Println(ds.ID, ds.Name, ds.Record.ProducerID, ds.Record.Category, ds.Record.Status)
	}

	// Return immediately instead of long-polling, and hold each message
	// for two minutes while it is processed.
	if _, err := c.PollNotifications(ctx, consumer.PollNotificationsOptions{
		ShortPoll:         true,
		VisibilityTimeout: 120,
	}); err != nil {
		var apiErr *consumer.APIError
		if errors.As(err, &apiErr) && apiErr.IsRateLimited() {
			fmt.Println("rate limited — back off and retry")
		}
	}
}
