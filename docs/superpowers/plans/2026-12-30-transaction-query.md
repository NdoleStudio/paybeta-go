# Transaction Query Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Release typed transaction-query support for NyangaPay reconciliation.

**Architecture:** Add a transaction service using the existing request executor. Preserve query codes in shared responses and API errors without changing error semantics.

**Tech Stack:** Go 1.26+, standard library HTTP and JSON, local HTTP tests.

**Branch Strategy:** Feature branch `feat/paybeta-dstv` -> PR to `main` (spec-reviewed task).

**Spec:** `docs/superpowers/specs/2026-12-30-transaction-query-design.md`

## Global Constraints

- No dependencies, automatic retries, polling, sleeps, or webhook handling.
- Preserve exact decimals with `json.Number`, string identifiers, and unmodified dates.
- Preserve existing non-2xx and `status: "failed"` API-error behavior.
- Document the minimum two-minute interval before querying pending purchases.
- No live purchases or API credentials in tests.
- Keep each Go struct's methods in the file that declares it.

## Review Focus

- Leading-zero codes and references must remain strings.
- Failed or not-found envelopes must retain their query code even on the error path.
- Future codes and statuses must remain available, not be classified as success.
- Null token/unit fields and quoted decimal amounts must decode correctly.
- Malformed responses, HTTP errors, and cancellation must retain existing SDK behavior.

---

### Task 1: Typed query service and result codes

**Files:** Create `transaction.go`, `transaction_service.go`, `transaction_service_test.go`; modify `client.go`, `response.go`.

**Interfaces:**
- Consumes: `execute[T](context.Context, *Client, string, string, any) (*APIResponse[T], *Response, error)`.
- Produces: `TransactionService.Query(ctx context.Context, reference string) (*TransactionQueryResponse, *Response, error)` and `Client.Transactions *TransactionService`.
- Produces: `TransactionQueryResponse = APIResponse[Transaction]`; `Transaction` has string `PaymentStatus`, `Reference`, `Product`, `CustomerID`, `TransactionID`, `TransactionDate`; `json.Number` `Amount`, `AmountPaid`; `*string` `Token`, `Unit`.
- Produces: optional string `Code` on `APIResponse[T]` and `APIError`.

- [ ] Write `TestTransactionQuery` using existing `testClient`: POST `/v2/transaction/query`, body `{"reference":"00123"}`, code `"00"`, amount `"9007199254740993.01"`, amountPaid `96`, string transaction ID, nullable token/unit, and preserved raw response.
- [ ] Run `go test ./... -run TestTransactionQuery`; expect a compile failure for missing query types/service.
- [ ] Add the types, initialize `Transactions` in `New`, implement `Query` using `execute[Transaction]`, and preserve envelope `code` through `Response.apiError`.
- [ ] Add table-driven result tests for `"01"` pending, `"02"` failed, `"99"` not found, and future code/status. Error cases assert `errors.As(err, *APIError)`, preserved Code/Data/raw body, and unchanged HTTP status.
- [ ] Add query-specific malformed JSON, HTTP 502, and canceled-context cases; assert a nil typed result and preserved raw response when one exists.
- [ ] Run `go test ./...`; expect all existing and new tests to pass.
- [ ] Run `gofmt` on touched Go files, then commit only task paths on the feature branch with required trailers.

### Task 2: Documentation, verification, and release delivery

**Files:** Modify `README.md`, `example_test.go`; create `docs/releases/v0.2.0.md`.

**Interfaces:** Consumes Task 1's `Transactions.Query`, `APIResponse.Code`, and `APIError.Code`.

- [ ] Add a compile-checked `ExampleTransactionService_Query` demonstrating code-aware reconciliation and API errors without issuing a new purchase.
- [ ] Document the query endpoint, code meanings, two-minute minimum wait, and the distinction between transaction failure and transport failure.
- [ ] Update obsolete README/example statements implying webhooks are the only reconciliation option.
- [ ] Add `v0.2.0` release notes describing the additive service and code preservation.
- [ ] Run `gofmt -l .`, `go mod tidy -diff`, `go test -count=1 ./...`, `go vet ./...`, `go build ./...`, and `git diff --check`; expect no formatting/tidiness changes or errors.
- [ ] Independently review the complete branch, resolve material findings, and rerun affected checks.
- [ ] Commit task paths with required trailers after checking the branch; push once, open a PR to `main`, and request GitHub Copilot review.
- [ ] After review, merge, and passing CI, tag the merged SDK commit `v0.2.0`, push the tag, and verify release workflow success and module availability.
