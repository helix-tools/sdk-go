# Changelog

## 2026-11-28 (v2.22.6)

### Fixed
- When the Helix API refuses an API key because API keys are not turned on
  for the account, `credentials.MintError` again shows the clear message
  ("API keys are not enabled for this account yet. Keep using your AWS
  access keys, or contact Helix support.") instead of the raw refusal. The
  API now words that refusal "API keys are not available for this account
  yet"; the SDK recognises both the new and the old wording, and still
  stops retrying the same key once it has been refused.

### Documentation
- The README now leads with Helix API keys, the default way to authenticate:
  `CustomerID` and `APIKey` with `CredentialMode: types.CredentialModeSTS`
  and no AWS access key, so a missing or empty key is an error when the
  client is built. Both quickstarts and every package example on pkg.go.dev
  use that setup. AWS access keys moved to a "Legacy AWS access keys (being
  retired)" section, which also explains that an empty `APIKey` next to AWS
  access keys uses those keys with no warning. No behavior change.

## 2026-10-07 (v2.22.5)

### Security
- When uploading or downloading a dataset stalls or is dropped mid-transfer,
  the connection detail that failure used to carry internally — the storage
  peer's network address — is no longer reachable by inspecting the error's
  cause. The error's timeout/cancellation signal is unchanged.

### Documentation
- docs: content-policy scrub -- removed leftover development notes from
  test file comments; extended the published-content guard to catch this
  pattern going forward. No behavior change.
- Documented an already-shipped behavior change from v2.22.4: a dataset
  upload answered with a redirect is no longer followed; the upload fails
  with the redirect status instead.

## 2026-10-07 (v2.22.4)

### Fixed
- When a call to the encryption or notification services gets no response at
  all (an outage, a timeout, a canceled request), the connection detail that
  failure used to carry internally — the host and the request URL — is no
  longer reachable by inspecting the error's cause. A call those services
  actually answered (including with an error) is unchanged.
- Starting a producer when the service that checks your credentials accepts
  the connection but never answers no longer blocks indefinitely: it now
  reports the same temporary-failure error, within the same bound, as
  starting a consumer under the same condition.
- Uploading or downloading a dataset no longer has a fixed overall time
  limit. Previously, uploading could hang indefinitely if the connection
  stalled, and downloading could fail even on a healthy connection once it
  ran past a fixed duration. Now, a connection that keeps moving bytes
  succeeds however long it takes; a connection that goes quiet — no bytes in
  either direction, and no response — for about a minute still fails
  cleanly. Connecting itself, including setting up a secure connection and,
  when a proxy is configured (including one that itself requires a secure
  connection, or a SOCKS proxy), connecting through it, is still bounded to
  one quick step if the remote side doesn't respond — not several stacked
  ones. Uploading a large dataset over a slow connection no longer fails
  once every byte has been sent and the platform is still confirming
  receipt: that wait is now bounded by several minutes instead of the
  shorter one-minute inactivity window, which previously could — and did —
  cut off a healthy upload right at the finish line. That several-minute
  window is a fixed budget a slow-to-start response can't be made to run
  past by trickling in a byte at a time; once the response actually starts
  arriving, the normal one-minute inactivity rule resumes for whatever
  follows. Calls to the Helix API are unaffected.

## 2026-10-07 (v2.22.3)

### Fixed
- If the service that checks your credentials when a client starts is
  briefly unavailable or doesn't answer, the error now says it is a
  temporary failure you can retry, instead of reporting your credentials
  as invalid.
- When a network call gets no response at all (an outage, a timeout, a
  canceled request), the connection detail that failure used to carry
  internally — the host, the request URL, and for a storage upload or
  download the full signed link — is no longer reachable by inspecting the
  error's cause, including through an unfamiliar underlying error shape we
  didn't specifically recognize. A call your own HTTP client chose to
  refuse (for example, a redirect it declined to follow) is still treated
  as what it is — the service DID answer — never folded into the
  no-response case above. The error you see, and the category it reports
  (a canceled request, a timeout, an unreachable credential service), are
  unchanged.
- A request whose own HTTP client refused a redirect it was offered no
  longer closes the response body a second time. Closing it twice could
  panic, or misbehave, against a response body that isn't safe to close
  more than once.
- Shipped test fixtures no longer carry a real company or customer id. No
  code behaviour changes.

## 2026-10-07 (v2.22.2)

### Fixed
- A producer whose encryption-key lookup got no answer when it was created
  (a brief outage, a network blip) no longer refuses every upload forever.
  The next upload retries that lookup on its own; once it succeeds, the key
  is cached as before. Uploads are still never sent unencrypted, and an
  account the API has definitively confirmed has no key configured behaves
  exactly as it always has.
- Canceling an upload's context now stops that upload from waiting on a
  retried lookup right away, instead of blocking until the retry finishes.
  It never affects any other upload relying on that same retry.
- The startup credential check for static credentials no longer calls a
  provider outage "invalid credentials". When that check gets no response,
  or the provider answers with a status that means try again,
  `NewProducer`/`NewConsumer` now report it as a temporary failure instead.
  A genuine rejection (bad or revoked keys) is unaffected.

## 2026-10-06 (v2.22.1)

### Fixed
- Shipped comments and tests no longer reference internal planning documents,
  an internal tool name or a personal handle. No code behaviour changes.

## 2026-10-06 (v2.22.0)

### Changed
- Fields that hold an enum are now typed with the named string type for that
  enum: `Dataset.Category`, `Dataset.Visibility`, `Dataset.Status`,
  `Dataset.AccessTier`, `Subscription.Status`, `SubscriptionRequest.Status`,
  `Company.CustomerType`, `Company.Status`, `Company.StripeStatus` and
  `ProducerConsumerRelation.Status`. The values are unchanged, so existing code
  still compiles.
- `types.SubscriptionTier` now lists only `TierFree`, the one value the
  subscription schema allows. `Subscription.Tier` and `SubscriptionRequest.Tier`
  use it.
- `TierStarter`, `TierBasic`, `TierPremium`, `TierProfessional` and
  `TierEnterprise` are now `types.CompanyTier` values, the six-value tier that
  companies and producer-consumer relations use. Their string values are
  unchanged, and they still assign to a `SubscriptionTier`. `Company.Tier` and
  `ProducerConsumerRelation.Tier` use `CompanyTier`.

### Added
- `types.DatasetCategory`, `types.DatasetVisibility`, `types.AccessTier`,
  `types.CustomerType`, `types.StripeStatus`, `types.CompanyTier` (with
  `types.CompanyTierFree`) and `types.ConsumerRelationStatus`. Each has one
  constant per value in its schema enum.
- `SubscriptionRequest.DatasetName`: the response-only current name of the
  requested dataset. Empty when the request is for all datasets, when the
  dataset no longer exists, or when the caller is not allowed to see it.

### Fixed
- Shipped comments, docs and two human-readable error messages no longer name
  internal infrastructure. A failed credentials-provider setup now reads
  `failed to create the credentials provider`, and a failed cipher setup reads
  `failed to prepare encryption`. Error values that code matches
  with `errors.Is`, exported names and wire behaviour are unchanged. A guard
  test in `internal/reposafety` fails CI if a published Go comment, string or
  Markdown file names internal infrastructure again.

## 2026-10-04 (v2.21.0)

### Changed
- `producer.UploadDataset` returns a `*producer.ValidationError`, before the file
  is read or any request is sent, when `UploadOptions.Description` is shorter
  than 10 characters after surrounding spaces are trimmed. The API already
  refused such a description, so the failure now comes sooner.

### Fixed
- The `UploadOptions` field docs and the README said a zero-value
  `UploadOptions` works. It does not: `DatasetName` and a `Description` of at
  least 10 characters are required. The README also said setting `Encrypt` or
  `Compress` to false returns an error. Both fields are ignored.

### Changed
- `producer.UploadDataset` always encrypts and compresses. The deprecated
  `UploadOptions.Encrypt` and `UploadOptions.Compress` fields are ignored, so a
  zero-value `UploadOptions` no longer fails with "cannot be false". Nothing you
  can set turns encryption or compression off.
- `consumer.CreateSubscriptionRequest` returns a `*consumer.ValidationError`,
  before any request is sent, when `Tier` is not `"free"`. Letter case and
  surrounding spaces are ignored, as the API already ignores them. The API
  already rejected other tiers, so the failure now comes sooner and says why.
- `producer.UpdateDataset` returns a `*producer.ValidationError`, before any
  request is sent, when `input.Metadata` is set. The update endpoint does not
  accept metadata, so the value used to be dropped silently. Remove the field
  from your input. The field itself stays so existing code compiles.

### Added
- `producer.APIError` gains `IsUnauthorized`, `IsForbidden`, `IsNotFound` and
  `IsRateLimited`, matching `consumer.APIError`.
- `consumer.ValidationError`, for client-side checks that fail before a request.
- `types.Subscription` gains `AutoRenew`, `CancellationReason` and
  `SubscribedAt`, decoded from the API's `auto_renew`, `cancellation_reason` and
  `subscribed_at` fields.
- `types.SubscriptionRequestStatusApprovedPendingPayment`, for the
  `approved_pending_payment` status that paid requests return.

### Fixed
- The mode-resolution warning (an API key and AWS keys both set, or static mode
  with an API key set) prints once per process, not on every client
  construction, as the README describes.
- Doc comments and code comments no longer name internal services, internal
  documents or internal flags. `Dataset.Metadata` in the consumer package now
  describes what the API actually writes.
- `MIGRATION_v2.md` installs a current release.

## 2026-10-01 (v2.20.3)

### Fixed
- If you use a Helix API key and the Helix credential service answers with an
  error it has no specific message for (for example a temporary server
  error), `NewConsumer` and `NewProducer` now say so, with the service's own
  reason — e.g. "Helix credential service error (internal_error): ..." —
  instead of "invalid AWS credentials", which pointed you at AWS keys you
  never configured. With an API key, any other failure to get working
  credentials (for example a reply that is cut off or unusable) also names
  the Helix credential service rather than AWS credentials. The same applies to session-credential mode with AWS
  keys; if the service rejects those AWS keys, the message is still "invalid
  AWS credentials". Your API key and other request secrets are still never
  shown in error messages.

## 2026-10-01 (v2.20.2)

### Fixed
- A rate-limited request for session credentials no longer fails the client
  when Helix asks it to wait a moment. When the credential service answers
  "rate limited" (HTTP 429) and says how long to wait (a `Retry-After`
  header, or "retry after N seconds" in its message), the SDK now waits at
  least that long before trying again, up to 5 seconds per pause. Before,
  its short pauses could use up all 3 attempts inside the requested wait.
  Still at most 3 attempts in total, and if every attempt fails, the error
  from the last attempt is returned, as before.
- A credential request that times out on the server side (HTTP 408) is now
  retried like a rate-limited or server-error response. Rejected
  credentials (HTTP 401 and the listed 403 cases) are still never retried,
  and error messages still never include your API key.
- If the credential service ever repeats your request's credentials back in
  an error (your API key, the request's signature or session token), the SDK
  now replaces them with `<redacted>` before returning the error, so they
  never reach your error messages or logs. This also covers a successful
  response the SDK cannot read, and it never changes whether a request is
  retried, how long the SDK waits, or whether a rejected key stays rejected.

## 2026-10-01 (v2.20.1)

### Fixed
- `NewConsumer` and `NewProducer` no longer report "invalid AWS credentials"
  when the problem is with getting session credentials from Helix. If the
  Helix credential service cannot be reached, the error now reads "could not
  reach the Helix credential service: credential mint request failed before
  a response", matching the Python SDK. If the service answers with one of
  its customer-facing messages (for example a rejected, revoked or expired
  API key), that message is returned as-is. Static AWS access keys that are
  rejected keep the existing "invalid AWS credentials" message. The original
  error stays reachable with `errors.Is`/`errors.As` for debugging.
- The published module no longer includes repository-only files (contributor
  tooling notes and the repository's own content checks), and a few doc
  comments and docs were reworded to describe capabilities rather than
  internal-only routes and tooling. No code changes for callers.

## 2026-10-01 (v2.20.0)

### Added
- API keys as an alternative way to bootstrap short-lived session credentials:
  set `types.Config.APIKey` (created in the Helix portal under API Keys)
  instead of your AWS access keys. With no `CredentialMode` set, a
  configured `APIKey` now resolves to `sts` mode automatically (bootstrapped
  with the key, no AWS access keys needed); `CredentialMode:
  types.CredentialModeStatic` or `types.CredentialModeSTS` with AWS access
  keys set keep working exactly as before. If both an API key and AWS
  access keys are configured, the API key wins and the AWS access keys are
  ignored, with a one-time warning explaining why. Your AWS access keys
  keep working unchanged — this is purely opt-in. See the README's "API
  keys" section.

### Changed
- `credentials.BrokerConfig` gained an `APIKey` field as an alternative to
  `AWSAccessKeyID`/`AWSSecretAccessKey` for bootstrapping a mint request.
  `credentials.MintError` now surfaces a precise, actionable message for a
  rejected, revoked, or expired API key, or for AWS access keys retired on
  a company that has moved to API keys — existing error handling for every
  other mint failure is unchanged.
- `json.Marshal` of `types.Config` no longer emits the `APIKey` field (it
  used to emit `"APIKey":""`), so the key can never be serialized.
- Fixed `credentials.MintError` detection of a revoked/expired/retired API
  key: the real API returns the distinguishing text in `error.message`
  (e.g. `"api key revoked"`, `"feature not enabled: sts_broker"`), not in
  `error.code` as previously assumed, so those cases now latch and surface
  the friendly message as intended. `api_key_expired` and
  `static_credentials_retired` (both real `error.code` values) are
  unaffected by this correction.

## 2026-10-01 (v2.19.0)

### Changed
- `NewProducer` now gets the producer's encryption key from the Helix API
  (`GET /v1/self/producer-config`, signed with your existing credentials)
  instead of reading platform configuration directly. Your AWS credentials
  no longer need any permission beyond calling the Helix API and encrypting
  with your own key.
- If that key cannot be resolved, behavior is unchanged: the producer is
  still created, a warning is printed, and every `UploadDataset` call fails
  with "encryption key configuration could not be resolved". Nothing is ever
  uploaded unencrypted.
- Dataset creation no longer sends `s3_bucket_name`: the platform owns the
  upload destination. A value you pass explicitly in
  `UploadOptions.DatasetOverrides` is still sent unchanged, and the API
  validates it.
- `Producer.BucketName` is deprecated and left empty by `NewProducer`; it is
  kept only so existing code keeps compiling. `Producer.KMSKeyID` is kept and
  now holds the key id returned by the API.

### Removed
- The environment variable older releases read to override where producer
  configuration was looked up. It is ignored if still set.
- One AWS SDK service dependency the SDK no longer uses.

## 2026-09-29 (v2.18.2)

### Fixed
- List methods that follow every page (`ListDatasets`, `ListSubscriptions`,
  `ListMyDatasets`, `GetDatasetSubscribers`, `ListSubscriptionRequests`,
  `ListMySubscriptionRequests`) — and the notification helpers that read
  your subscription list (`PollNotifications`, `ClearQueue`) — now return an
  error when the server reports more than 1000 pages, instead of silently
  using only the first 1000 pages. Lists within that bound are unaffected.

## 2026-09-29 (v2.18.1)

### Fixed
- `MIGRATION_v2.md` no longer names a private, unpublished package;
  referencing it invited dependency confusion. Reworded to describe the
  capability without naming any package.
- Test fixtures in `types/` no longer use a real GitHub handle as a
  `created_by`/`enabled_by` sample value; replaced with a neutral
  placeholder.

## 2026-09-28 (v2.18.0)

### Fixed
- `Producer.ListSubscriptionRequests` and `Consumer.ListSubscriptionRequests`
  (and its `ListMySubscriptionRequests` alias) now follow every page of their
  paginated response until exhausted, so a producer or consumer with more
  than one page of subscription requests gets all of them instead of just
  the first page. Against an older API build that still returns the
  single-page legacy response, behavior is unchanged: one request, every
  row returned.

## 2026-09-28 (v2.17.1)

### Fixed
- Patch: upstream errors now carry a clean message with the cause attached;
  published package no longer includes internal references.

## 2026-09-26 (v2.17.0)

### Highlights
- Uploads are always encrypted and compressed; downloads always decrypt and
  decompress (details under "Changed").
- Approving a subscription request unwraps the API's `{request, subscription}`
  envelope, and `ApproveSubscriptionRequestWithSubscription` returns all of it.
- Dataset and subscription listings follow every page, so `ListDatasets`,
  `ListSubscriptions` and the notification/queue helpers return the complete
  result rather than page 1.
- Types are aligned with the published schemas: `Dataset.ID` reads the API's
  `id` key, `SubscriptionRequest` required keys are always sent, and
  `CompanyStatus`, `ProducerInfo` and the onboarding link keys match the API.

### Changed (public surface)
- The operator-only integration-test harness package
  `github.com/helix-tools/sdk-go/v2/api` is no longer public; it moved to
  `internal/api`. The operator company request/response types in `types` stay
  in place, marked Deprecated (see "Deprecated" and "Removed" below).

### Fixed
- **`types.Dataset.ID` is populated from the API's `id` key (B-01).** The
  customer-facing dataset API sends `id` and never `_id`, so `Dataset.ID` was
  empty on every GET/list/PATCH response and the README's
  `UpdateDataset(ctx, dataset.ID, ...)` PATCHed `/v1/datasets/`. Decoding now
  fills `ID` from `_id` when present and from `id` otherwise (`IDAlias` is
  unchanged); `SizeBytes` falls back to `total_size_bytes`, the only size the
  API sends.
- **`ApproveSubscriptionRequest` decodes the real `{request, subscription}`
  envelope (A-01).** It decoded the response into a flat `SubscriptionRequest`,
  so `Status` and `ID` were empty even on success. It keeps its signature and
  returns the envelope's request; a body with no request object is now an error
  rather than a zero-valued success.
- **`consumer.ListDatasets` returns the full catalog record (A-15, B-06).**
  Each `consumer.Dataset` row now carries the full `*types.Dataset` in the new
  `Record` field. `ID`, `Name` and `Metadata.CompressionEnabled` /
  `Metadata.EncryptionEnabled` are unchanged in name, type and meaning, so
  keyed literals, comparison and map-key use keep compiling.
- **`GetDownloadURL`'s legacy nested `dataset.ID` also reads the API's `id`
  key.**
- **`UpdateDataset`, `DeleteDataset` and `GetDataset` refuse an empty dataset id
  client-side** instead of calling the collection (`GetDataset("")` used to
  decode a list body into an empty `Dataset` without error).
- **`ShortPoll` really short-polls.** The SQS serializer drops a zero
  `WaitTimeSeconds` and SQS then applies the queue default (a 20 s long poll),
  so `ShortPoll` sends an explicit 0. The generated AWS SDK call needs one
  middleware for this, so `github.com/aws/smithy-go` (already in the module
  graph as an indirect dependency, same version) is now a direct requirement.
- **`PollNotifications` / `ClearQueue` work when the API rejects `role=consumer`
  (A-09).** On a 400 they retry the subscription list without a role and always
  narrow to rows where this customer is the consumer, so a producer-side row's
  queue is never polled or purged.
- **`NewProducer` looks up its bucket and key parameters only where they are
  stored and fails closed (A-21).** The legacy locations that never held them
  are no longer probed; only a clean "not found" moves on to the next
  candidate, so a real access error is reported instead of being masked by a
  later one, and an all-missing result no longer repeats parameter paths.
- **`SubscriptionRequest` required keys are never omitted (B-08).**
  `consumer_name`, `consumer_email` and `producer_name` lost their `omitempty`.
- **`agent`: a 503 is a kill-switch only when its body says so (A-16).** Any
  other 503 is the new `*agent.ServiceUnavailableError`.
- **`agent.NewClient` with an empty base URL** falls back to
  `HELIX_API_ENDPOINT`, then `https://api-go.helix.tools`, instead of failing
  every call (A-16).
- **Company onboarding link keys (D-08, decision D7).** `OnboardingInfo` reads
  `credential_url` / `credential_url_expires_at` — the keys the API and stored
  data use — instead of `credentials_portal_*`. The Go field names are
  unchanged.
- **`UploadDataset`'s create-dataset request sends a top-level `encryption`
  field, matching the TypeScript and Python SDKs.** Without it, the API's
  `extractBool` dropped `metadata.encryption_enabled` from the stored catalog
  record — confirmed against live stored records where Go's record had only
  `metadata.compression_enabled` while TS's and Python's had both flags for an
  identical upload. `metadata.encryption_enabled`/`compression_enabled` were
  already sent and are unchanged.

### Changed
- **Every upload is compressed and encrypted; nothing can turn either off.**
  `UploadOptions.Encrypt` and `Compress` stay so existing code compiles
  (`NewUploadOptions` still sets both to true), but `UploadDataset` now returns
  an error — before it reads the file or makes any network call — when either is
  false, when the producer has no encryption key configured, or when `Metadata`
  or `DatasetOverrides` (top-level or under `"metadata"`) set
  `encryption_enabled` / `compression_enabled` to anything but true. A
  `DatasetOverrides["metadata"]` object can no longer drop the two flags from
  the catalog record: `metadata.encryption_enabled` and
  `metadata.compression_enabled` are always sent as true. Calls that pass
  `Encrypt: true, Compress: true` — including a custom `CompressionLevel`,
  `Metadata` and `DatasetOverrides` — are unchanged.
  `NewProducer` no longer prints that encryption "will be disabled" when the key
  cannot be found; it says uploads will fail.
- **Every download is decrypted and decompressed; a plaintext or uncompressed
  object is an error.** `DownloadDataset` used to decide from the dataset
  record's `encryption_enabled` / `compression_enabled` flags, so a record
  claiming "not encrypted" returned the stored bytes as-is. Both steps are now
  unconditional and the record's flags are not consulted. An object that is not
  encrypted, or whose decrypted content is not compressed, fails the download
  (reported through the outcome callback as a decrypt or decompress failure) and
  no output file is written — including a zero-byte object.
- `types`: a guard test pins snake_case JSON names and RFC 3339 string dates for
  stored-record types, and that no create/invite request type carries an entity
  id — ids are assigned by the API, never generated by the SDK.

### Added
- `Producer.ApproveSubscriptionRequestWithSubscription` returns the whole
  approve envelope (`types.ApproveRequestResponse`); `Subscription` is `nil`
  while the request is `approved_pending_payment` (A-01).
- `consumer.APIError` (with `IsUnauthorized`, `IsForbidden`, `IsNotFound`,
  `IsConflict`, `IsRateLimited`) — non-2xx consumer responses now carry their
  status; the message text is unchanged (A-06).
- `consumer.PollNotificationsOptions.VisibilityTimeout` (was hard-coded to 300)
  and `.ShortPoll` (an explicit `WaitTimeSeconds` of 0) (A-08).
- `agent.AgentMe` and `agent.Client.GetMe`, the twelve-field `/v1/agents/me`
  projection (B-02); `agent.ServiceUnavailableError` / `IsServiceUnavailable`
  and `agent.DefaultAPIBaseURL` (A-16).
- `types.CompanyStatus` gains `pending_approval`, `rejected`,
  `pending_offboard` and `offboarded` (B-09, decision D1).
- `types.ProducerInfo` and `Subscription.ProducerInfo` — where the producer's
  name arrives (B-05); `Dataset.IsPublic` and `Dataset.PricePerAccess`, the two
  deprecated schema fields (B-17).
- `internal/compat`: a generated consumer program that uses every exported
  symbol of the previous public API must still build against this checkout.

### Deprecated
- `ApproveSubscriptionRequestOptions.DatasetID` (A-05, decision D3): the API
  has no such field, so it is no longer sent; passing it prints a one-time
  warning and a later release will reject it.
- `agent.Client.Me` — use `GetMe`; `Me` decodes the projection into the full
  `AgentRecord`, leaving fields the server never sends at zero (B-02).
- The operator-only company request/response types in `types`
  (`CreateCompanyRequest`, `UpdateCompanyRequest`, `CompaniesResponse`,
  `CreateCompanyResponse`, `InviteUserRequest`, `CompanyUsersResponse`), and
  `DatasetMarketplace.StripeProductID` / `StripePriceID` (always nil on API
  reads). Kept so existing code compiles; removal is for the next major
  version (A-12, B-17).

### Removed
- Package `github.com/helix-tools/sdk-go/v2/api` moved to `internal/api` (A-12).
  It was an integration-test harness that drove operator-only routes and imported
  `testing` from library code, not SDK surface; no in-tree or known consumer
  imports it. Everything else in the previous public API still compiles
  (enforced by `internal/compat`).

### Documentation
- README: listing datasets, polling options, API errors, approval envelope,
  agent client, and the Go-specific differences from the other SDKs (A-17).

### Added
- **SDK identification via `User-Agent` (additive, minor).**
  Every Helix API call now identifies the SDK via
  `User-Agent: helix-sdk-go/<version>`; no behaviour change. The header is
  set on every request `Consumer` and `Producer` sign and send to
  `APIEndpoint` (dataset CRUD, subscriptions, download-outcome callbacks,
  ...), on every `agent.Client` request, and on the credential-broker mint
  request (`credentials.Provider`'s session-mint POST), using the SDK's
  actual resolved module version when available (falling back to a coarser
  default in dev builds). It is intentionally excluded from the two calls
  this SDK does not control the signature of — the presigned
  download/upload — and is never part of the SigV4 `SignedHeaders` set on
  the calls that do carry it.
- **`Subscription` usage-counter fields (additive, minor).**
  `GET /v1/subscriptions` can now return five optional usage-counter fields
  alongside a subscription — `AccessCount`, `AccessesThisMonth`,
  `MonthlyAccessCap`, `RemainingAccesses` (all `*int64`) and
  `LastAccessedAt` (`*string`, RFC 3339) — so a consumer can render
  downloads-this-month and the remaining quota without a separate lookup.
  All five are top-level siblings of `DatasetInfo`, never nested inside it.
  Pointers so an explicit `0` (no downloads yet, or no quota remaining) is
  distinct from the field being absent; existing code that never reads them
  is unaffected. `RemainingAccesses` accepts `-1` as the unlimited sentinel
  (no monthly cap). `LastAccessedAt` is `nil` when the consumer has never
  downloaded from this subscription. Each counter is an integer on the
  wire; a fractional value is reported by `json.Unmarshal` as a
  `*json.UnmarshalTypeError` naming the field rather than decoding to a
  wrong count. The five-key set is pinned by a contract test against the
  shared subscription schema.
- **`types.DatasetInfo` and `Subscription.DatasetInfo` (additive, minor).**
  `GET /v1/subscriptions` can now return an optional `dataset_info` object
  describing the dataset a subscription points at, so a consumer can show
  when the dataset was last uploaded and how large it is without a separate
  lookup per subscription. `DatasetInfo` carries exactly five optional
  fields — `Name`, `LastUpdated`, `UpdatedAt` (RFC 3339 strings),
  `RecordCount` and `SizeBytes` (`int64`) — and `Subscription.DatasetInfo`
  is a `*DatasetInfo` that is `nil` when the object is absent or `null`
  (for example an all-datasets subscription). Existing code is unaffected.
  `RecordCount` and `SizeBytes` are integers on the wire; a fractional or
  string value is reported by `json.Unmarshal` as a `*json.UnmarshalTypeError`
  naming the field rather than decoding to a wrong count. The five-key set
  is pinned by a contract test against the shared subscription schema.
- **`types.FreeDatasetGrants` helper + invite union parity docs.**
  `types.FreeDatasetGrants(ids ...string) []InviteConsumerDatasetGrant`
  converts a plain dataset-id list into one free-tier grant per id, so a Go
  caller can always populate `InviteConsumerInput.DatasetTiers` instead of
  choosing between it and the legacy `Datasets` field — matching the
  single `datasets` union parameter the TypeScript and Python SDKs expose.
  `Datasets`/`DatasetTiers` are unchanged (this is additive, no breaking
  change); their doc comments and `InviteConsumer`'s now state explicitly
  that they are the Go encoding of that one cross-SDK union, that exactly
  one must be set, and that `DatasetTiers` is recommended for new code.
  Added a golden wire-body contract test
  (`producer/invite_wire_contract_test.go`) pinning the exact JSON POSTed
  for the legacy-string, mixed-tier-object, and tier-omitted-object forms,
  so a future change to any of the three SDKs' invite-consumer payload can
  be caught by diffing against the other two.

### Fixed
- **`ListMyDatasets`, `GetDatasetSubscribers`, `ListDatasets` and
  `ListSubscriptions` decode the API's paginated response and follow every
  page.** `GET /v1/datasets` and `GET /v1/subscriptions` both return a
  paginated object (`{datasets|subscriptions, total_count, page, limit,
  total_pages}`), not a bare array. `Producer.ListMyDatasets` decoded
  straight into `[]types.Dataset`, so every call failed with "cannot
  unmarshal object into Go value of type []types.Dataset" — observed
  against production on 2026-09-23. `Producer.GetDatasetSubscribers`,
  `Consumer.ListDatasets` and `Consumer.ListSubscriptions` already decoded
  the envelope correctly but never followed `total_pages`, so any producer
  or consumer with more than the API's default page size (20 items) got a
  silently truncated result with no error. All four now page through the
  full result (capped at 1000 pages, and stopping early if the server
  returns an empty page) before returning; public signatures are
  unchanged. `Producer.ListSubscriptionRequests`, `Producer.ListSubscribers`,
  `Producer.ListConsumers`, `Consumer.ListSubscriptionRequests` /
  `ListMySubscriptionRequests` and `Consumer.BrowseMarketplace` were
  checked against their API handlers and are unaffected — their endpoints
  either return every matching row unbounded (no pagination) or already
  expose the pagination block to the caller by design. A follow-up review
  found three more gaps in that same fix, closed in the same PR: (1) none
  of the four methods checked the response's own `page` field against the
  page requested, so a server that ignores `?page` and keeps re-serving
  page 1 would silently duplicate items instead of erroring — pagination
  now stops with an explicit error naming the mismatch the moment a
  response's `page` disagrees with what was requested; (2) a successful
  empty list returned a `nil` slice instead of the API's `[]`, so a caller
  JSON-re-encoding the result got `null` — empty results are non-nil again;
  (3) `Consumer.Dataset.ID` was tagged `json:"_id"` while `GET /v1/datasets`
  actually sends `id`, so every dataset returned by `Consumer.ListDatasets`
  had an empty `ID` — fixed to `json:"id"`. A second follow-up review found
  that the (1) mismatch guard only fires when the response's `page` field
  is present — a response that omits `page` entirely fell through the
  check untouched, so a server that both ignores `?page` and never echoes
  it back could still duplicate items with no error. The real API always
  echoes `page` on both endpoints, so once more than one page is being
  followed, an omitted `page` is now treated the same as a mismatch and
  errors immediately, naming the requested page and the server's claimed
  `total_pages`; a single-page result still accepts an absent `page` field
  unchanged. A third follow-up review found that both guards check each
  response only against itself, so a server that changes its story between
  requests could dodge both at once: page 1 honestly reports `{page:1,
  total_pages:3}`, then page 2 repeats the same item while dropping
  `total_pages` to 1 and omitting `page` — which reads as a valid
  single-page response in isolation and was silently accepted, duplicating
  items with no error. Pagination now locks its shape (`total_pages`, and
  whether `page` was present) from the first response and errors the
  moment a later response departs from either, including `total_pages`
  simply changing between otherwise well-formed pages (e.g. `3` then `2`).
- **`UploadDataset` sends real sizes, `version` and full metadata again
  (wire-body change).** The v2.15.0 POST-first refactor (race-condition
  fix) moved the catalog-record `POST /v1/datasets` BEFORE file processing,
  so it POSTed `original_size_bytes`/`compressed_size_bytes`/
  `encrypted_size_bytes` as `0`, `version` as `""`, and dropped `record_count`
  (top-level), `metadata.file_format` and `metadata.encoding` entirely —
  every field v1.3.11 sent. The API stores exactly what it receives, so
  every daily re-upload zeroed/blanked those fields in the catalog record.
  `UploadDataset` now runs `processFile` (compress + encrypt, no upload)
  FIRST, then builds the `POST /v1/datasets` body from the real result —
  sizes, a computed `version` (today's UTC date, `now.Format("2006-01-02")`,
  matching v1.3.11's `buildDatasetPayload`), `record_count` (top-level and
  in `metadata`, defaulting to `0` when analysis fails, matching v1.3.11
  instead of omitting the key), and `metadata.file_format`/`.encoding`
  (`"json"`/`"utf-8"` defaults, only filled if the caller didn't already set
  them). The POST still happens before any bytes reach storage — file processing
  has no network side effect beyond one local encryption step — so the
  race the original POST-first refactor closed (a storage event firing before
  the catalog record exists) is unaffected. `DatasetOverrides` still wins
  over every computed value, including an explicit `version: ""`, matching
  v1.3.11's unconditional `deepMergeMaps(payload, overrideCopy)`.
  `compressData`/`encryptData` themselves are unchanged (verified by diff),
  so the on-wire compress+encrypt byte format is unchanged.
- **`UploadDataset` sends a top-level `size_bytes` again (wire-body change).**
  v1.3.11 POSTed a top-level `"size_bytes": finalSize` on dataset create
  (`dataset_payload.go:168`), and the API maps request `size_bytes` to the
  catalog's `total_size_bytes` field. v2.16.0's `UploadDataset` payload
  dropped this field entirely, so every re-upload zeroed the catalog's
  `total_size_bytes` — observed in production going from `12,248,326` to `0`
  for a real dataset. `size_bytes` is now `int64(len(processed.Data))`, the
  exact byte length of the object uploaded to storage (compressed, then encrypted —
  both mandatory), matching what the Python and TypeScript SDKs already send.
- `InviteConsumer`'s wire body now always sends the top-level `"tier"` key
  as `"free"` when `InviteConsumerInput.Tier` is left unset, instead of
  omitting the key. This is a **wire-body change** (the JSON payload POSTed
  to `/v1/self/invite-consumer` differs for callers who leave `Tier` unset),
  closing a divergence the golden wire-contract test caught against the
  Python SDK's defaulted `tier: str = "free"` parameter and the TypeScript
  SDK's `tier ?? 'free'` (its own comment states the intent: "Always send
  tier for cross-SDK wire parity"). Behavior-preserving from the Go caller's
  perspective: `validateInviteConsumerInput` already rejected any `Tier`
  other than `""`/`"free"`, so `"free"` was already the only value the
  server could ever receive — this only makes that value explicit on the
  wire instead of relying on the server's own default for an absent key.

## 2026-08-06 (v2.9.1)

### Documentation
- docs(readme): declare `customerPriceCents` in per-consumer pricing sample -- the per-consumer approval-pricing README snippet referenced `customerPriceCents` without declaring it, so the fragment failed to compile if extracted verbatim. Declared it inline (`customerPriceCents := int64(1500)`), matching the style already used for the free-grant example two lines above. Verified via `go build` against the real exported API. No behavior change (#17).

## 2026-08-06 (v2.9.0)

### Added
- **Per-consumer pricing.** `Producer.ApproveSubscriptionRequest`'s
  `ApproveSubscriptionRequestOptions` gained `PriceMonthlyCents *int64`: set
  it to a pointer to `0` to comp that one consumer for free (provisioned
  immediately, even on a paid dataset), to a positive value to approve at a
  specific price for that consumer (checkout required, even on an otherwise
  free dataset), or leave it `nil` to approve at the dataset's own listed
  price. A negative value is rejected client-side before any request is
  sent. `types.SubscriptionRequest` gained the matching
  `PriceMonthlyCents *int64` read-back field.
- **Per-dataset tiers on partner invites.** `types.InviteConsumerInput`
  gained `DatasetTiers []InviteConsumerDatasetGrant`, an alternative to the
  existing `Datasets []string` field: each grant carries its own
  `{DatasetID, Tier}`, so one invite can comp a consumer on one dataset
  ("free") while charging them for another ("paid"). Set exactly one of
  `Datasets`/`DatasetTiers` — the legacy `[]string` form is unchanged and
  fully backward compatible; setting both, a duplicate dataset id, or an
  invalid tier are rejected client-side with a `*ValidationError` before
  any request is sent.

### Fixed
- Go's dataset-create request now sends `"visibility": "private"` explicitly
  on `UploadDataset`, matching the Python and TypeScript SDKs (both already
  send it). The Go API defaults an absent/empty visibility to `"private"`
  itself, so this closes a latent cross-SDK payload divergence rather than a
  live bug. Still overridable via `UploadOptions.DatasetOverrides`.

### Removed
- Deleted `buildDatasetPayload` and its private helpers
  (`generateDatasetID`, `slugify`, `defaultPricing`, `defaultStats`,
  `defaultValidation`, `deepMergeMaps`, `cloneOverrides`) from
  `producer/dataset_payload.go` as dead code: `git grep buildDatasetPayload`
  showed zero callers on the live upload path (`createDatasetRecord` builds
  its own, much smaller payload). Keeping it around was actively
  misleading — its `defaultPricing()` emitted the legacy
  `basic/professional/enterprise` pricing map, a shape superseded by the
  marketplace `price_monthly_cents` model this release also extends, and
  several of its ~30 keys (`created_at`, `stats`, `validation`,
  `is_latest_version`, ...) are server-managed fields a client should never
  set on create.

### Security
- Hardened dataset file I/O against path traversal by cleaning paths, resolving
  symlinks, rejecting paths outside their intended parent directory, and writing
  downloads through an `os.Root` so filesystem operations cannot escape that
  directory during symlink races.
- Replaced retry-backoff jitter from `math/rand` with `crypto/rand` and added an
  explicit bounds check before encoding encrypted-key lengths as `uint32`.
- Downloaded and decrypted customer datasets are now created and enforced with
  `0600` permissions instead of `0644`. This is an intentional behavior change:
  downloaded files are no longer readable by other local users.
- Restricted end-to-end test fixture directories/files to `0750`/`0600` and
  now handle filesystem creation, close, and cleanup errors explicitly.
- Raised the required Go version and CI toolchain from Go 1.25.1 to Go 1.25.12,
  incorporating all standard-library security fixes published through the
  latest stable Go 1.25 patch.
- Upgraded `github.com/aws/aws-sdk-go-v2/service/s3` from v1.90.0 to v1.97.3
  to fix reachable vulnerability `GO-2026-5764`.

## 2026-07-20 (v2.8.2)

### Documentation
- docs: unify README to the canonical cross-SDK template -- restructured README.md into the 12 section names/order shared with the TypeScript and Go SDK READMEs (Overview, Installation, Authentication & Credentials incl. a short-lived-session subsection, Quickstart -- Producer, Quickstart -- Consumer, Marketplace, Partner Invites, Payouts (Stripe Connect), Versioning & Changelog, Support, License). Split the previous combined Marketplace section's payout-onboarding snippet into a dedicated Payouts (Stripe Connect) section; added an `UpdateDataset` snippet to the Producer quickstart. Moved the `/v2` module-path caveat out of Installation and into Versioning & Changelog. `producer/example_test.go` updated in lockstep (added `Example_payouts`, split from `Example_marketplace`; added the `UpdateDataset` call to `Example_quickstart`) so `go vet`/`go test` continue to compile every README snippet against the real API. No behavior change; corrected the Support section's documentation link to https://dev.helix.tools (was the wrong https://docs.helix.tools domain).

## 2026-07-20 (v2.8.1)

### Documentation
- docs: content-policy scrub -- removed internal-infrastructure language from the README's Producer quickstart note and Credentials section, replacing it with capability-level language (authentication and destination configuration, decryption, handled automatically). No behavior change.

## 2026-07-20 (v2.8.0)

### Added
- **Producer self-serve AI-agent surface (Wave-2 Model-2)**. Three
  methods on `*producer.Producer` mirroring `/v1/self/ai-agent`
  (producer JWT v1 / SigV4): `ProvisionAIAgent(ctx)` (`POST`, idempotent,
  no request body) and `DeprovisionAIAgent(ctx)` (`DELETE`, idempotent
  no-op when absent), both returning `*types.AIAgentProvisionResult`
  (`{status, message}`); and `GetAIAgentStatus(ctx)` (`GET`) returning
  `*types.AIAgentStatus` — the masked status carrying ONLY the lifecycle
  `Status`, an optional USD `Cost` (read via `CostUSD()`), `CreatedAt`,
  and a curated `Message` on error (never any infra internals). Status
  values are the `types.AIAgentState*` constants
  (`not_provisioned`/`provisioning`/`active`/`error`/`deprovisioning`).
  Types verified field-for-field against the Go API. NOTE: this surface is
  available only to accounts it has been enabled for; for other accounts, all
  three endpoints respond 404 (surfaced as `*producer.APIError` with `StatusCode` 404),
  so live e2e is deferred until the flag is flipped.

### Fixed
- **`consumer.SDKVersion` no longer drifts from the real released
  version.** The `sdk_version` field sent in the download-outcome
  telemetry callback (`consumer/consumer.go`'s `DownloadDataset`) now
  resolves the SDK's actual build version via
  `runtime/debug.ReadBuildInfo()` — the real module version a consumer's
  `go.mod`/`go.sum` pins, which the Go toolchain itself stamps into
  every binary — falling back to the `SDKVersion` constant only when
  build info is unavailable or unresolved (a `"(devel)"` build: running
  this SDK's own test suite, or a consumer depending on this module via
  a `replace` directive to a local checkout). Previously `SDKVersion` was
  a hand-bumped constant that had silently drifted to `"2.5.0"` across
  two subsequent releases (v2.6.0, v2.7.0) despite its own doc comment's promise
  to stay "in lockstep with the module version tag" — nothing enforced
  that promise, undermining the producer dashboard's per-version
  incident-triage grouping (see the v2.1.4 and v2.2.0 entries below,
  where this exact class of drift was "fixed" by hand twice before and
  drifted again anyway). The constant remains exported
  (source-compatible with any existing caller reading it directly) and
  is bumped to `"2.8.0"` as the fallback value.

### Tests
- `consumer/sdk_version.go` + `consumer/sdk_version_test.go` (new):
  table-driven coverage of `resolveSDKVersion` against synthetic
  `debug.BuildInfo` values — build info unavailable, this module as the
  `"(devel)"` main module (running this SDK's own tests), this module as
  a real-tagged or pseudo-versioned dependency (`v` prefix stripped),
  this module missing from `Deps` entirely, and a `"(devel)"`-pinned
  dependency (local `replace` directive) — all correctly falling back to
  the constant where expected. `TestSDKVersionConst_MajorMatchesModulePath`
  guards the fallback constant's major version against `go.mod`'s
  `/v2` module-path suffix so the two can never silently disagree.
  `TestDownloadDataset_CallsEffectiveSDKVersion` is a static (source-shape)
  regression guard on the `DownloadDataset` call site itself: dynamic/
  black-box testing structurally cannot catch a regression back to the
  bare `SDKVersion` constant here, because inside this SDK's own test
  binary `effectiveSDKVersion()` always resolves to the very same
  fallback value — negative-control verified (reverted the call site,
  watched this test fail for the right reason while every dynamic test
  in `download_outcome_callback_test.go` stayed green, then restored).
  `TestDownloadOutcome_SuccessCallback`'s `sdk_version` assertion was
  also strengthened from "non-empty" (which the stale `"2.5.0"` constant
  would have satisfied just as well) to an exact match against
  `effectiveSDKVersion()`.

## 2026-07-14 (v2.7.0)

### Added
- **Marketplace — consumer + producer methods.** Consumer:
  `BrowseMarketplace(ctx, params)` (`GET /v1/datasets/marketplace`, a
  public endpoint — optional filters: search/category/sort/page),
  `GetDatasetDetails(ctx, datasetID)` (`GET /v1/datasets/:id/details`, a
  public composite of dataset + reviews + related datasets + the
  caller's subscription info), and `CreateSubscriptionCheckout(ctx,
  input)` (`POST /v1/subscriptions/checkout` with exactly one of
  `input.DatasetID`/`input.RequestID`; returns the hosted Stripe
  Checkout URL only — the SDK never opens or redirects to it). Producer:
  `GetEarnings(ctx, period)` (`GET /v1/self/marketplace/earnings`, a
  tolerant pass-through map — the contract isn't frozen server-side yet)
  and `SetDatasetMarketplace(ctx, datasetID, input)` (`PATCH
  /v1/datasets/:id/marketplace`, PATCH semantics — only non-nil
  `PriceMonthlyCents`/`Listed` fields are sent). New
  `types/marketplace.go` mirrors the published schema
  (`DatasetMarketplace`, `SubscriptionBilling`, pagination/response
  types); `types.Dataset` gains an optional `Marketplace` field and
  `types.Subscription` gains `Billing` — both pointer-typed and
  absent-tolerant, since every marketplace field is omitted server-side
  while the `marketplace_payments` feature flag is off (never
  defaulted). Browse/details shapes anchored directly to the API (#8).
- **Producer Stripe Connect payout surface — Python SDK parity**.
  `producer.ConnectOnboard(ctx)` replaces the earlier
  `GetConnectOnboardingLink` (never in a tagged release, so no
  compatibility concern): `POST /v1/self/connect/onboard`, no request
  body, now returns BOTH `URL` and `AccountID` instead of silently
  dropping the account id. New `producer.CreateConnectLoginLink(ctx)`:
  `POST /v1/self/connect/login-link`, no request body, returns the hosted
  Stripe Express dashboard URL; a 403 (no Connect account yet, or
  onboarding incomplete) surfaces as `*producer.APIError` with
  `StatusCode` 403. Both new types (`types.ConnectOnboardResponse`,
  `types.ConnectLoginLinkResponse`) and the existing
  `producer.GetConnectStatus(ctx)` verified field-for-field against the
  Go API (`OnboardResponse`, `StatusResponse`, `LoginLinkResponse`) and
  cross-checked against the Python SDK's `helix_connect/producer.py` (#9).

### Fixed
- **`types.ConnectStatus` was stale/wrong-shaped and drifted from the Go
  API contract.** The struct mirrored the `company.schema.json`
  `connect_*`-prefixed persisted fields instead of the actual
  `GET /v1/self/connect/status` response, so field names (and thus JSON
  decoding) never matched what the server sends:
  `connect_charges_enabled`/`connect_payouts_enabled`/
  `connect_details_submitted`/`connect_onboarded_at` are renamed to the
  unprefixed `charges_enabled`/`payouts_enabled`/`details_submitted`
  (`connect_onboarded_at` dropped — the API never returns it), and three
  fields the API returns but the SDK never exposed are added:
  `onboarding_complete`, `can_price_datasets`, `requirements_due` (a
  **bool** flag — Stripe has outstanding requirements for the account —
  never a list of requirement keys), and `disabled_reason`.
  `ConnectAccountID` changes from `*string` to `string` to match the API's
  own (non-pointer) `StatusResponse.ConnectAccountID`.

### Tests
- `consumer/marketplace_test.go`, `producer/marketplace_test.go`: drive
  the real `BrowseMarketplace`/`GetDatasetDetails`/
  `CreateSubscriptionCheckout`/`GetEarnings`/`SetDatasetMarketplace`
  methods end-to-end against an `httptest` server — real SigV4 signing
  and error mapping; happy + error(404) + edge (absent fields, 0/false
  sent, the exactly-one `DatasetID`/`RequestID` guard) paths.
- `producer/marketplace_test.go` also rewrote the Connect suite to drive
  the real `ConnectOnboard`/`GetConnectStatus`/`CreateConnectLoginLink`
  methods — request shape (path/method/no body), full response decode,
  the 403/500 bad paths, the never-onboarded edge case (fields absent ->
  zero value), and a dedicated negative control
  (`TestGetConnectStatus_RequirementsDueIsBool`) proving
  `requirements_due` really is typed `bool` end-to-end. Every assertion
  was watched to fail for the right reason with the corresponding fix
  reverted (wrong path, wrong field type/tag, missing method), then
  restored.

## 2026-07-11 (v2.6.0)

### Added
- **Short-lived session credentials (opt-in)**. New
  `credentials` package (`github.com/helix-tools/sdk-go/v2/credentials`)
  implements an `aws.CredentialsProvider` that mints short-lived
  session credentials from the Helix Connect credential broker (`POST
  /v1/credentials/session`, contract frozen in sdk-schemas #17), wrapped in
  `aws.CredentialsCache` for auto-refresh (proactive refresh at ~2/3 of the
  900s TTL, i.e. remaining <=5min, with jitter; single-flight coalescing
  courtesy of `aws.CredentialsCache` itself — no reimplementation). A broker
  blip while a refresh is due rides through on the last-known-good session
  until its TRUE hard expiry ("serve-last-good creds until hard expiry" —
  `Provider` implements `aws.HandleFailRefreshCredentialsCacheStrategy` +
  `aws.AdjustExpiresByCredentialsCacheStrategy` to do this precisely,
  without ever letting the cache believe a truly-expired credential is
  still fresh); once genuinely past hard expiry with no successful refresh,
  it fails closed with a clear error — never fabricates or indefinitely
  reuses an expired credential. `types.Config` gains two
  additive fields: `APIKey` (reserved for a later phase's platform-scoped
  bootstrap — not yet wired, see below) and `CredentialMode` (`"static"` |
  `"sts"`, **default `"static"`**). `NewConsumer`/`NewProducer` select the
  provider via `credentials.SelectProvider`; every other AWS service client
  and the hand-rolled API SigV4 signer inherit whichever provider was
  selected automatically — **zero signing-path changes** (the
  session token is emitted in `X-Amz-Security-Token` and included in
  SigV4 `SignedHeaders` automatically by the existing signer whenever the
  retrieved credential carries one). `api/config.go` gains a sibling
  `NewAWSConfigSTS` test-utility variant (`NewAWSConfig`/
  `LoadCredentialsFromSSM` untouched). Zero new runtime dependencies —
  built entirely on `aws-sdk-go-v2`'s already-vendored `aws.Credentials{}`/
  `aws.CredentialsProvider`/`aws.CredentialsCache` primitives.
  - **Static remains the default and is byte-identical.** `CredentialMode`
    is *never* inferred as `"sts"` — only an explicit opt-in enables it.
    Every existing caller is unaffected: same construction call, same
    signed-request shape, no `X-Amz-Security-Token` header, pinned by
    `TestSelectProvider_StaticPath_ByteIdenticalToDirectConstruction` and
    `TestMakeAPIRequest_StaticMode_NoSecurityTokenHeader` (consumer +
    producer).
  - **Mint-request bootstrap is the existing static AWS key, not a bearer
    API key**, verified directly against the real broker implementation.
    `APIKey` is additive/reserved for a later phase; setting it without
    static keys returns a clear "not yet supported" construction error
    rather than silently sending an unauthenticated request.
  - Merged inert (default static), same publish gate as every other SDK
    release: tagged as v2.6.0 only after the broker went live-dark,
    session-token-aware `UnifiedAuth` was verified, and local-first live
    validation passed across a real 15-minute expiry boundary.

### Tests
- `credentials/broker_test.go` (new): mint client happy/bad/edge paths
  (401/403/429/5xx/malformed-JSON/missing-fields, each with the correct
  retry-vs-fail-fast classification and call-count assertions); clock-skew
  hardening in both directions; the real `aws.CredentialsCache` refresh
  engine exercised end-to-end via compressed real-time windows (fresh /
  within-window / refresh-storm / single-flight under `-race` / optFn
  override); a broker outage riding through on the last-known-good
  credential until true hard expiry without re-attempting a mint on every
  call, and failing closed only once genuinely past that hard expiry (two
  tests, each pinning one side of that boundary); `SelectProvider`'s full
  mode-inference matrix; the static-path byte-identical regression pin.
  Every load-bearing assertion above was watched to fail for the right
  reason with a temporary reverted fix, then restored (default-static
  inference, session-token propagation into the signed request, fail-closed
  behavior, 403 non-retryability).
- `consumer/consumer_sts_test.go`, `producer/producer_sts_test.go` (new):
  wire-level pins that static-mode signing never emits
  `X-Amz-Security-Token` and sts-mode signing emits it **and** includes it
  in SigV4 `SignedHeaders` (an attached-but-unsigned token is rejected
  server-side per `credential_session.schema.json`).

## 2026-07-06 (v2.5.0)

### Added
- **Producer partner-invite methods**: `InviteConsumer(ctx, input)`
  (`POST /v1/self/invite-consumer` — invites a consumer partner company,
  auto-granting access to the given datasets at invite time; validates
  client-side first: company name 2-200 chars, valid business email
  (max 254 chars), 1-50 unique non-blank dataset ids), `ListConsumers(ctx)`
  (`GET /v1/self/consumers` — includes deactivated relations), and
  `DeactivateConsumer(ctx, consumerID)` (`PATCH
  /v1/self/consumers/:id/deactivate`). All three are gated behind the
  `partner_invite` feature flag; a producer without it enabled gets a
  403 `*producer.APIError`. The server provisions the consumer account
  asynchronously and sends a welcome email —
  `InviteConsumerResponse.EmailSent`/`EmailError` surface whether that
  dispatch succeeded; provisioning is not rolled back on email failure.
  New types `types.InviteConsumerInput`/`InviteConsumerResponse`/
  `ProducerConsumerRelation`/`ListConsumersResponse`/
  `DeactivateConsumerResponse` match the corresponding sdk-schemas
  contracts and the Go API's `self` package source of truth.

### Fixed
- **`UploadDataset` create-payload gaps that broke prod end-to-end.**
  `createDatasetRecord` (the path `UploadDataset` uses) omitted fields
  the deployed API and consumer download need — no mocked unit test
  caught it, only the SDK-only prod E2E suite:
  - `s3_bucket_name` + `access_tier`: required by
    `ValidateCreateDatasetRequest`; previously a 400.
  - `s3_key`: an absent key defaulted to
    a per-producer, per-dataset location, but the ingestion processor
    derives `dataset_name` from the key's first segment — now
    dataset-NAME-keyed, matching the
    Python/TS SDKs.
  - `metadata.encryption_enabled`/`compression_enabled`: absent meant
    `Consumer.DownloadDataset` skipped decrypt/decompress, corrupting the
    round trip (sha256 mismatch).
- **`Consumer.DownloadDataset` fell back to the top-level `encryption`
  flag.** The create endpoint promotes `metadata.encryption_enabled` to a
  top-level `encryption` field and drops it from metadata, so a
  metadata-only read saw `isEncrypted=false`, skipped decrypt, and
  gunzipped still-encrypted bytes (`gzip: invalid header`). `isEncrypted`
  now falls back to `types.Dataset.Encryption` when the metadata key is
  absent, mirroring the Python SDK.
- **`InviteConsumer`/`DeactivateConsumer` sent untrimmed values on the
  wire** (caught by an independent adversarial review): `InviteConsumer`
  trimmed dataset ids for validation but POSTed the raw slice, and
  `DeactivateConsumer` path-escaped the raw arg — whitespace-padded input
  diverged from the canonical server-side value. Both now send/escape the
  trimmed value.

### Tests
- Regression test drives the real `createDatasetRecord`, asserting every
  field the deployed API requires is present on the wire
  (`producer/upload_post_first_test.go`).
- `consumer/resolve_encrypt_compress_test.go`: pins the encryption-flag
  fallback (top-level `Encryption` used only when
  `metadata.encryption_enabled` is absent).
- Wire-payload tests for `InviteConsumer`/`DeactivateConsumer`
  (`producer/partner_invite_test.go`) pin the trimmed values,
  negative-controlled.

## 2026-06-11 (v2.4.0)

### Added
- **`types.FeatureFlag` / `types.FeatureFlags`** mirroring
  `feature_flag.schema.json` (sdk-schemas v1.0.0): the `FeatureFlag`
  struct plus a `FeatureFlags` map type, and a new `feature_flags` field
  on `Company` (`omitempty` — an absent flag means default-deny, matching
  the schema) (#4).

### Tests
- `types/feature_flag_test.go`: contract tests pin the snake_case JSON
  tags and the `Company` round-trip; negative-control verified (breaking
  the `feature_flags` tag fails the test for the right reason).

## 2026-06-10 (v2.3.0 — SDK parity + enum alignment)

### Added
- **Typed status/tier constants in `types/`** matching the canonical contract
  exactly (security-audit R3.2), replacing comment-documented-only values:
  - `SubscriptionStatus` = `active, paused, cancelled, expired` (the stale
    comment previously claimed `suspended` — there is no suspended/inactive
    subscription status).
  - `DatasetStatus` = `active, inactive, archived`.
  - `SubscriptionRequestStatus` = `pending, approved, rejected`.
  - `CompanyStatus` = the 8 canonical values (`provisioning, active, inactive,
    suspended, provisioning_failed, onboarding_failed, deprovisioning,
    decommission_failed`); the field comment previously listed only 4.
  - `SubscriptionTier` read-tolerant set (`free, starter, basic, premium,
    professional, enterprise`); the only canonical write value is `free`.
  All are `= string` type aliases, so existing `string` fields and callers
  compile unchanged.
- **Consumer `ListSubscriptionRequests(ctx, status)`** is now the canonical
  public parity method (matches `SDK-PARITY-METHODS-SPEC.md`). The old
  `ListMySubscriptionRequests` is retained as a thin deprecated alias that
  delegates to it — no break for existing callers.

### Changed
- Stale `CreateSubscriptionRequestInput.Tier` doc comment ("defaults to
  basic") corrected to "free" to match the runtime default and canonical
  write value.

### Removed
- Dead private `Producer.updateDataset` (no callers; the public
  `UpdateDataset` is the canonical surface) and its sole helper
  `getStringField`.
- Dead unused `payload` variable in `Producer.ApproveSubscriptionRequest`
  (the request was already sent via `payloadMap`).

### Security
- `govulncheck` (rebuilt with go1.26.3) reports 2 reachable Go standard-library
  vulnerabilities — `GO-2026-5039` (`net/textproto`) and `GO-2026-5037`
  (`crypto/x509`) — both fixed in go1.26.4. No third-party-dependency
  vulnerabilities. Remediate by building/releasing with go1.26.4+.

### Tests
- `types/enums_test.go` — pins every status/tier constant to its canonical
  value, with a negative control asserting `suspended`/`inactive` are NOT
  canonical subscription statuses.
- `consumer/subscription_requests_parity_test.go` — end-to-end httptest
  coverage of `ListSubscriptionRequests` (no-filter + status filter), the
  `ListMySubscriptionRequests` backward-compat alias, and
  `GetSubscriptionRequest`.
- `producer/update_dataset_parity_test.go` — end-to-end httptest coverage of
  the public `UpdateDataset` (PATCH path, omitempty body, happy + 403 paths).

## 2026-06-08 (v2.2.1)

### Fixed
- **`RateLimitConfig` buckets are now `*RateLimitBucket` pointers**
  (DRIFT-GOSDK-RATELIMIT-1). The `Read`/`Write`/`Delete` fields were value
  `RateLimitBucket` structs, but the authoritative Go API
  (`internal/pkg/agents` `RateLimitConfig`) uses `*RateLimitBucket` where the
  pointer carries the contract: nil bucket = unlimited (key omitted),
  present `{"rpm":0}` = blocked (HTTP 429 `class_blocked_by_registry`),
  present `{"rpm":>0}` = limited. With value structs `omitempty` is a no-op,
  so a zero-value bucket always serialized as `{"rpm":0}` and the SDK could
  not represent — nor round-trip — the unlimited-vs-blocked distinction; it
  silently collapsed both into "blocked". Wire keys are unchanged
  (`read`/`write`/`delete`, `rpm`/`burst`), so this is source-compatible at
  the JSON level; Go callers constructing a `RateLimitConfig` must now take
  the address of their buckets (`&RateLimitBucket{...}`) and may leave a
  class `nil` to mean unlimited.

### Tests
- Added `TestRateLimitConfig_PointerBucketStatesRoundTrip` and
  `TestRateLimitConfig_AbsentFieldsDecodeToNil` (`agent/types_test.go`) —
  pin all three states across a full marshal/unmarshal cycle: a nil bucket
  must be absent on the wire and decode back to nil; a present `{"rpm":0}`
  must round-trip as a non-nil bucket with RPM 0 (distinct from nil); a
  present `{"rpm":>0}` must round-trip its rate and burst. The nil-vs-zero
  assertions are structurally impossible to satisfy under value semantics.

## 2026-05-05 (v2.2.0)

### Fixed
- **Module path declares `/v2` suffix**: go.mod's module path is now
  `github.com/helix-tools/sdk-go/v2` to match the major version. Pre-existing
  bug since v2.0.0 — every v2.x tag was unfetchable through proxy.golang.org
  with `invalid version: go.mod has non-.../v2 module path`. No public API
  surface changes; this is a module-declaration repair. Consumers using
  `replace` directives or vendored copies must update their imports from
  `github.com/helix-tools/sdk-go/...` to `github.com/helix-tools/sdk-go/v2/...`.
- **`SDKVersion` constant**: synced from 2.1.4 → 2.2.0.

## 2026-05-05 (v2.1.4)

### Fixed
- **`RecordOutcomeRequest.BytesDownloaded` always serialized**: Dropped
  `,omitempty` from the `bytes_downloaded` JSON tag. With omitempty in
  place, a legitimate 0-byte successful download (empty dataset, empty
  NDJSON file, decompressed-to-empty payload) had `bytes_downloaded`
  stripped from the wire, leaving the producer dashboard unable to tell
  "0 bytes downloaded" apart from "no SDK telemetry received yet". This
  mirrors the parallel-session `DurationMs` flake fix (commit `45b765d`)
  for the bytes field. No prod behavior change for non-zero downloads;
  receivers see `bytes_downloaded=0` instead of absent on legal 0-byte
  successes and on early-failure error paths. The schema's "persisted
  only when non-zero" rule continues to apply server-side at the
  upsert layer (see `dataset_download_event.schema.json`), so zero-value
  records do not pollute the dashboard's persisted history.
- **`SDKVersion` constant synced to module tag**: The constant had
  drifted at "2.1.1" through commits v2.1.2 and v2.1.3 (neither bumped
  it). Re-synced to "2.1.4" to honor the doc comment's "in lockstep with
  the module version tag" guarantee — this matters because the producer
  dashboard's incident-triage view groups events by `sdk_version`, and
  a stuck constant masks single-version regressions across the consumer
  fleet.

### Tests
- Added `TestDownloadOutcome_SuccessZeroBytes` — pins the legal 0-byte
  success case: `bytes_downloaded` must appear in the payload as the
  literal number 0, not be absent. Uses two-value type assertion to
  distinguish `(ok=false)` "missing key" from `(ok=true, got=0)` "key
  set to zero".
- Updated `TestDownloadOutcome_NetworkFetchError` — flipped from
  asserting `bytes_downloaded` is absent on network failure to asserting
  it's present and equal to 0, matching the new wire-format invariant.
  Locks in that early-failure paths cannot regress to omitting the
  field.

## 2026-05-04 (v2.1.3 — backfill for silently-rolled-in commit 45b765d)

### Fixed
- **`DurationMs` always serialized in outcome callback** (commit 45b765d,
  untagged on its own — rolled into v2.1.3's tag). Dropped `,omitempty` from
  the `duration_ms` JSON tag so fast-failing paths (network_fetch errors
  completing in <1ms wall time where `Milliseconds()` returns 0) don't have
  the field stripped from the wire. Eliminated 10-20% flake on
  `TestDownloadOutcome_NetworkFetchError`. Mirrors the rationale of the
  v2.1.4 BytesDownloaded fix.

## 2026-05-04 (v2.1.2 — backfill for the silent ship)

### Changed
- **Default subscription tier**: `"basic"` → `"free"` (commit 5912509).
  Aligns with helix-api's tier enum collapse to `{"free"}` per the
  cross-stack tier-drift cleanup pass.

## 2026-05-04 (v2.1.3)

### Fixed
- **Consumer `makeAPIRequest` 2xx success range**: Widened the success check
  from `resp.StatusCode != 200` to `resp.StatusCode < 200 || resp.StatusCode >= 300`,
  matching the HTTP RFC and the pattern already used by `producer.go`,
  `api/client.go`, and `agent/client.go`. The helix-api returns **201 Created**
  on a successful `POST /v1/subscription-requests`, so before this fix every
  real `Consumer.CreateSubscriptionRequest` call surfaced a fake
  `"API request failed: 201"` error to the caller even though the request
  WAS persisted. The previous test suite mocked 200 from `httptest`,
  masking the bug. Live-verified against `https://api-go.helix.tools` with
  a consumer (consumer) credentials — request created with status `pending`.

### Tests
- Added `TestCreateSubscriptionRequest_Accepts201Created` — pins the 201
  success-path regression.
- Added `TestMakeAPIRequest_StatusCodeContract` — table-driven coverage of
  the full 2xx contract: 200 OK, 201 Created, 204 No Content (via
  `CancelSubscription` / DELETE), 400 Bad Request, 401 Unauthorized,
  500 Internal Server Error, 199 (below 2xx), 300 Multiple Choices.
- Added `TestMakeAPIRequest_MalformedBodyOn201` — pins that a successful
  status code with unparseable body surfaces a decode error (not a fake
  "API request failed"), keeping the status-code contract orthogonal to
  the body-parse contract.

## 2026-02-09

### Added
- **Consumer Subscription Request**: Added `CreateSubscriptionRequest(ctx, input CreateSubscriptionRequestInput) (*types.SubscriptionRequest, error)` method to Consumer. Allows consumers to request access to a producer's datasets. The producer must approve before access is granted.
- **Producer Subscription Management**: Added three new methods to Producer for managing subscription requests:
  - `ListSubscriptionRequests(ctx, status string) ([]types.SubscriptionRequest, error)` - List incoming subscription requests filtered by status (pending/approved/rejected)
  - `ApproveSubscriptionRequest(ctx, requestID string, opts *ApproveSubscriptionRequestOptions) (*types.SubscriptionRequest, error)` - Approve a consumer's subscription request
  - `RejectSubscriptionRequest(ctx, requestID string, reason string) (*types.SubscriptionRequest, error)` - Reject a consumer's subscription request
- **New Types**: Added `CreateSubscriptionRequestInput` and `ApproveSubscriptionRequestOptions` to types package
- **SDK Parity**: These methods achieve full parity with TypeScript SDK subscription request functionality

### Fixed
- **Consumer API Signing**: Fixed `makeAPIRequest` in consumer to properly compute SHA256 hash of request body for POST requests. Previously used empty payload hash for all requests, which would fail AWS SigV4 validation on POST/PUT requests with body.

### Tests
- Added unit tests for subscription request payload marshaling/unmarshaling in `consumer/consumer_test.go`
- Added unit tests for producer subscription request methods in `producer/subscription_request_test.go`

## 2026-01-07

### Added
- **Consumer Queue Management**: Added `ClearQueue()` method to Consumer. Allows consumers to purge all messages from their notification queue. Uses AWS SQS PurgeQueue API with 60-second rate limit handling.

## 2026-01-06

### Fixed
- **Dataset Upsert Response**: Fixed `updateDataset` to construct the return value from the payload instead of parsing the API response. The API returns different field names (`id` vs `_id`, `total_size_bytes` vs `size_bytes`), causing empty dataset fields. Now the SDK returns a properly populated Dataset object after update.

## 2026-01-05

### Added
- **Dataset Upsert Behavior**: `UploadDataset` now automatically updates existing datasets instead of failing with 409 conflict. When uploading a dataset with the same name, the SDK detects the conflict and calls `PATCH /v1/datasets/:id` to update the metadata. This enables seamless repeated uploads for data freshness updates.
- **APIError Type**: Added `APIError` type with `IsConflict()` method for detecting 409 status codes.

### Fixed
- **SDK Parity - Dataset ID**: Removed timestamp from dataset ID generation. IDs are now `{producer_id}-{slugified_name}` instead of `{producer_id}-{slugified_name}-{timestamp}`. This matches Portal behavior and prevents duplicate datasets when uploading the same dataset multiple times.
- **SDK Parity - Storage Location Field**: Removed redundant `s3_bucket` field from dataset payload. Now only sends `s3_bucket_name` which is what the Go API expects. This fixes field naming mismatch issues.

## 2026-01-03

### Fixed
- **SDK Parity**: Added `Tier` field to `Company` struct to match customer.schema.json
- **SDK Parity**: Updated `OnboardingInfo` struct with `WelcomeEmailSent` and `WelcomeEmailSentAt` fields
- **SDK Parity**: Updated `InfrastructureInfo` struct - renamed `IAMUser` to `IAMUserARN`, added `CredentialsSSMPath`
- **SDK Parity**: Fixed `DownloadURLInfo` in consumer.go to handle both Go API format (flat `file_name`, `file_size`) and legacy nested `dataset` object
- **SDK Parity**: Fixed `InviteUserRequest` role comment to include `superadmin`

## 2026-01-01

### Fixed
- **SQS Polling Timeouts**: Configure AWS HTTP client timeouts to avoid long-poll hangs during notification polling.

## 2025-12-31

### Fixed
- **Producer Configuration Lookup**: Producer now resolves its per-customer configuration with fallbacks and an optional operator override (retired in v2.19.0).
- **Dataset Registration**: Producer payload now includes `s3_bucket_name` and a default `access_tier` (Go API requirement) while keeping `s3_bucket` for compatibility.
- **API Endpoint Default**: Producer/consumer now default to `HELIX_API_ENDPOINT` or `https://api-go.helix.tools` when no endpoint is provided.

## 2025-12-29

### Added
- **Integration Test Package**: New `/api` package with comprehensive integration tests for the Go API.
  - `client.go`: HTTP client with AWS SigV4 authentication for API testing
  - `config.go`: Environment-based test configuration loader
  - `cleanup.go`: LIFO cleanup registry for test resource management
  - `fixtures.go`: Test data generators with TEST_ prefix for isolation
  - `companies_test.go`: Company CRUD integration tests
  - `datasets_test.go`: Dataset CRUD integration tests
  - `subscription_requests_test.go`: Subscription request flow tests
  - `subscriptions_test.go`: Subscription management tests

- **Type Definitions**: Added new types in `/types` package:
  - `company.go`: Company, Address, CreateCompanyRequest, UpdateCompanyRequest
  - `subscription.go`: Subscription, SubscriptionsResponse, RevokeSubscriptionResponse
  - `subscription_request.go`: SubscriptionRequest, ApproveRejectPayload

- **Makefile**: Added Makefile with test targets:
  - `make test-integration`: Run integration tests
  - `make test-integration-local`: Run against localhost
  - `make test-integration-prod`: Run against production

### Documentation
- Created ADR-0022: Integration and E2E Test Architecture

## 2025-12-18

### Added
- **Empty File Validation**: Added validation in `UploadDataset()` to reject empty files with a clear error message: `"file is empty: {path} (no data to upload)"`. This prevents uploading zero-byte files which would fail downstream processing.
- **Unit Tests**: Added `producer/upload_validation_test.go` with tests for empty file validation.

## 2025-12-14

### Fixed
- **Notification Parsing Bug**: Fixed notification parsing error when receiving raw SQS messages. The consumer now handles both wrapped messages (default) and raw notification payloads (when the SQS subscription is configured to deliver unwrapped payloads directly). Previously, when a raw message was received, the code attempted to parse an empty `snsMessage.Message` string, causing the notification parsing to fail.

### Added
- **Unit Tests**: Added notification parsing tests to `consumer/consumer_test.go` covering both wrapped and raw message formats.
