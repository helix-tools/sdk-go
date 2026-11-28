package producer_test

// These Example functions back the README's producer quickstart,
// Marketplace, Partner Invite, and Payouts snippets. They are compiled by
// `go test` (proving the snippets match the real, current API —
// constructor names, method signatures, field names) but deliberately have
// no "Output:" comment, so the Go testing package compiles them without
// ever calling them. NewProducer checks the Helix API key with the Helix
// API at construction time, which none of these examples can do in CI.
// Every example sets CredentialMode to types.CredentialModeSTS and no AWS
// access key, so a missing or empty HELIX_API_KEY is a construction error.

import (
	"context"
	"fmt"
	"os"

	"github.com/helix-tools/sdk-go/v2/producer"
	"github.com/helix-tools/sdk-go/v2/types"
)

// Example_quickstart uploads a dataset and lists what this producer has
// published so far.
func Example_quickstart() {
	ctx := context.Background()

	p, err := producer.NewProducer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	// Encryption and compression are required — NewUploadOptions sets
	// sane defaults for both. A Description of at least 10 characters is required.
	opts := producer.NewUploadOptions("my-dataset")
	opts.Description = "My dataset description"

	dataset, err := p.UploadDataset(ctx, "./data.ndjson", opts)
	if err != nil {
		panic(err)
	}
	fmt.Printf("uploaded dataset %s (%s)\n", dataset.ID, dataset.Name)

	datasets, err := p.ListMyDatasets(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("producer has %d dataset(s)\n", len(datasets))

	// Update metadata without re-uploading the underlying data.
	description := "Updated description with more details"
	if _, err := p.UpdateDataset(ctx, dataset.ID, types.DatasetUpdateInput{
		Description: &description,
	}); err != nil {
		panic(err)
	}
}

// Example_marketplace prices a dataset and reads the earnings rollup.
// SetDatasetMarketplace/GetEarnings shipped in v2.7.0; a 404 means the
// marketplace_payments feature flag isn't enabled yet for this producer.
func Example_marketplace() {
	ctx := context.Background()

	p, err := producer.NewProducer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	status, err := p.GetConnectStatus(ctx)
	if err != nil {
		panic(err)
	}

	if status.CanPriceDatasets {
		price := 4900 // $49.00/mo, in USD cents; 0 = free
		listed := true
		if _, err := p.SetDatasetMarketplace(ctx, "dataset-id", types.SetDatasetMarketplaceInput{
			PriceMonthlyCents: &price,
			Listed:            &listed,
		}); err != nil {
			panic(err)
		}
	}

	earnings, err := p.GetEarnings(ctx, "")
	if err != nil {
		panic(err)
	}
	fmt.Println(earnings)
}

// Example_approveWithPrice approves an incoming subscription request at a
// price for that one consumer, overriding the dataset's own marketplace
// price — comping a consumer for free even on a paid dataset, or charging
// them a specific price even on a free one. ApproveSubscriptionRequest's
// PriceMonthlyCents option shipped alongside per-consumer pricing.
func Example_approveWithPrice() {
	ctx := context.Background()

	p, err := producer.NewProducer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	requestID := "request-id"

	// Comp this one consumer for free, even on a paid dataset — provisioned
	// immediately, no checkout required.
	free := int64(0)
	if _, err := p.ApproveSubscriptionRequest(ctx, requestID, &types.ApproveSubscriptionRequestOptions{
		PriceMonthlyCents: &free,
	}); err != nil {
		panic(err)
	}

	// Leave PriceMonthlyCents nil (or pass nil Options) to approve at the
	// dataset's own listed price instead.
	if _, err := p.ApproveSubscriptionRequest(ctx, requestID, nil); err != nil {
		panic(err)
	}
}

// Example_payouts onboards a producer for Stripe Connect Express payouts
// and fetches a one-time dashboard login link. ConnectOnboard/
// GetConnectStatus/CreateConnectLoginLink shipped in v2.7.0.
func Example_payouts() {
	ctx := context.Background()

	p, err := producer.NewProducer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	// Start (or resume) Stripe Connect Express payout onboarding. The
	// producer must open onboard.URL themselves to submit KYC/bank
	// details — the SDK never opens or redirects to it.
	onboard, err := p.ConnectOnboard(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("open this URL to complete payout onboarding:", onboard.URL)

	if _, err := p.GetConnectStatus(ctx); err != nil {
		panic(err)
	}

	// 403 until onboarding is complete.
	dashboard, err := p.CreateConnectLoginLink(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("manage payout account at:", dashboard.URL)
}

// Example_partnerInvite invites a consumer partner and grants access to
// a dataset. All three methods shipped in v2.5.0 and are gated behind
// the partner_invite feature flag — a 403 means it isn't enabled yet
// for this producer.
func Example_partnerInvite() {
	ctx := context.Background()

	p, err := producer.NewProducer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	invite, err := p.InviteConsumer(ctx, types.InviteConsumerInput{
		CompanyName:   "Acme Analytics",
		BusinessEmail: "data@acme.example",
		Datasets:      []string{"dataset-id"},
		Tier:          "free",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("invited consumer %s (email sent: %v)\n", invite.ConsumerID, invite.EmailSent)

	// Per-consumer pricing: comp this consumer on one dataset while
	// charging them for another, in the same invite. DatasetTiers is
	// mutually exclusive with Datasets above — set exactly one of the two.
	if _, err := p.InviteConsumer(ctx, types.InviteConsumerInput{
		CompanyName:   "Acme Analytics",
		BusinessEmail: "data@acme.example",
		DatasetTiers: []types.InviteConsumerDatasetGrant{
			{DatasetID: "free-dataset-id", Tier: "free"},
			{DatasetID: "paid-dataset-id", Tier: "paid"},
		},
	}); err != nil {
		panic(err)
	}

	// Prefer DatasetTiers for new code, even when every dataset is free:
	// FreeDatasetGrants builds it from a plain id list so you never have to
	// choose between this field and Datasets above.
	if _, err := p.InviteConsumer(ctx, types.InviteConsumerInput{
		CompanyName:   "Acme Analytics",
		BusinessEmail: "data@acme.example",
		DatasetTiers:  types.FreeDatasetGrants("dataset-id-1", "dataset-id-2"),
	}); err != nil {
		panic(err)
	}

	consumers, err := p.ListConsumers(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d partner consumer(s)\n", len(consumers))
}

// Example_approveWithSubscription backs the README's approval snippet: the API
// answers an approval with the updated request AND the subscription it
// provisioned.
func Example_approveWithSubscription() {
	ctx := context.Background()

	p, err := producer.NewProducer(types.Config{
		APIEndpoint:    "https://api-go.helix.tools",
		APIKey:         os.Getenv("HELIX_API_KEY"),
		CustomerID:     os.Getenv("HELIX_CUSTOMER_ID"),
		CredentialMode: types.CredentialModeSTS, // fail loudly instead of ever using an AWS key
		Region:         "us-east-1",
	})
	if err != nil {
		panic(err)
	}

	// ApproveSubscriptionRequest returns just the request...
	req, err := p.ApproveSubscriptionRequest(ctx, "request-id", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(req.Status)

	// ...ApproveSubscriptionRequestWithSubscription returns both.
	resp, err := p.ApproveSubscriptionRequestWithSubscription(ctx, "request-id", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Request.Status)
	if resp.Subscription != nil { // nil while approved_pending_payment
		fmt.Println(resp.Subscription.ID)
	}
}
