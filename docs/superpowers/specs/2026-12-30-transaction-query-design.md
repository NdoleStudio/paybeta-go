# Paybeta transaction-query support

## Intent

Extend and release `paybeta-go` before integrating Paybeta as a DStv
fulfillment provider in NyangaPay. Transaction queries let NyangaPay reconcile
pending or ambiguous purchases before considering another fulfillment attempt.

## Goals and constraints

- Add `client.Transactions.Query(ctx, reference)` for
  `POST /v2/transaction/query`, using the existing API key, base URL, HTTP
  client, context handling, and raw-response conventions.
- Preserve the top-level string `code` on successful responses and API errors:
  `00` means successful, `01` pending, `02` failed, and `99` not found or an
  invalid reference. Preserve unknown codes and statuses without reinterpretation.
- Use a typed transaction-query payload for `paymentStatus`, `reference`,
  `amount`, `amountPaid`, `product`, `customerId`, nullable `token` and `unit`,
  `transactionId`, and `transactionDate`. Amounts use `json.Number`; identifiers
  remain strings, and transaction dates remain unmodified strings.
- Keep existing error semantics: non-2xx responses and `status: "failed"`
  return `APIError`, retaining the query code and raw error data. Do not change
  existing purchase or wallet behavior.
- No dependencies, automatic retries, polling, sleeps, or webhook handling.
  Document Paybeta's minimum two-minute wait before querying a pending purchase;
  scheduling that wait belongs to the caller.

## Approaches

1. Use the existing SDK and implement transaction queries inside NyangaPay.
   This is a smaller single-repository change, but splits Paybeta API ownership.
2. Extend and release the SDK first, then integrate that release in NyangaPay.
   This adds a coordinated SDK PR and release, but keeps Paybeta API access in
   one reusable client. The user selected this approach.

## Implementation decisions

Add a transaction service and typed data alongside the existing Cable and Wallet
services. Add an optional `Code` string to the shared response and API-error
types, preserving the existing execute/error behavior. Document usage and result
codes in the README and add a compile-checked example.

These API names and type-placement choices are the proposed implementation
defaults, not separately requested user requirements.

## Verification and release

Use local HTTP test servers only. Cover request method, path, authentication,
reference serialization, typed success data, pending and unknown results, failed
and not-found result codes, malformed responses, HTTP errors, and cancellation.
Retain existing coverage for no purchase retries and no redirects.

Run formatting checks, module-tidiness checks, tests, vet, and build using the
repository's CI conventions. Add release notes for `v0.2.0`, open a feature-branch
PR targeting `main`, and request GitHub Copilot review. Publish the release from
the merged commit after CI passes; do not move existing tags.

## Subsequent NyangaPay work

Design and implement the NyangaPay integration after the SDK change:
VTpass -> Paybeta -> Flutterwave, a separate Paybeta accounting account using
the VTpass-equivalent 1.5% discount, and a Paybeta ping check requiring available
wallet balance strictly greater than NGN 100,000. Package-code mapping and
integration recovery details remain part of that subsequent design.
