# Go Supplier Evidence Hash-Chain Platform

## The Problem

Supplier compliance evidence must remain trustworthy after collection. If an evidence note can be changed without detection, auditors cannot determine whether a certificate, inspection record, or corrective-action proof is the original record captured during the workflow.

## The Solution

This Go platform writes supplier evidence to an append-only SHA-256 hash chain. Every entry includes the prior hash and a digest of its own content. Compliance recorders append validated evidence, evidence auditors verify the entire chain, and a single changed record causes integrity verification to fail.

## Live Demo & Tech Stack

The evidence API binds to `0.0.0.0:16200`. The stack uses Go 1.22, SHA-256, native net/http, mutex-protected ledger state, Go tests, GitHub Actions, and SQL audit schema definitions.

| Concern | Implementation |
| --- | --- |
| Tamper evidence | SHA-256 digest includes prior hash and evidence content |
| Append-only order | Each evidence record links to the prior record hash |
| Verification authority | Only an evidence auditor can verify chain integrity |
| Auditability | Appending and verification actions create ledger events |

## Local Setup & Run Instructions

```bash
git clone https://github.com/kholipha-ahmmad-al-amin/go-supplier-evidence-hashchain-platform.git
cd go-supplier-evidence-hashchain-platform
go test ./...
go run ./cmd/server
```

Append evidence through `POST /evidence` with an `X-Role: compliance-recorder` header, then call `GET /verify` with `X-Role: evidence-auditor` to verify the chain.

## System Documentation (Mermaid.js)
### Architecture
```mermaid
flowchart LR
  Recorder[Compliance recorder] --> API[Go evidence API]
  API --> Ledger[SHA-256 hash chain]
  Auditor[Evidence auditor] --> Verify[Integrity verification]
  Verify --> Ledger
  Ledger --> Audit[Evidence audit ledger]
```
### ERD
```mermaid
erDiagram
  SUPPLIER_EVIDENCE_HASHCHAIN_ENTRIES ||--o{ SUPPLIER_EVIDENCE_HASHCHAIN_AUDITS : records
  SUPPLIER_EVIDENCE_HASHCHAIN_ENTRIES { string evidence_id string supplier_id string previous_hash string evidence_hash }
```
### Data Flow
```mermaid
flowchart TD
  Evidence[Supplier evidence] --> Hash[Calculate chained SHA-256 digest]
  Hash --> Append[Append ledger entry]
  Append --> Verify[Verify full chain]
  Verify --> Result[Return valid or integrity failure]
```
### Use Case
```mermaid
flowchart LR
  Recorder[Compliance recorder] --> Append[Append evidence]
  Auditor[Evidence auditor] --> Verify[Verify ledger]
  Investigator[Investigator] --> Inspect[Inspect integrity outcome]
```
### Sequence
```mermaid
sequenceDiagram
  participant R as Compliance recorder
  participant L as Hash-chain ledger
  participant A as Evidence auditor
  R->>L: Append supplier evidence
  L->>L: Link prior hash and digest
  A->>L: Verify full chain
  L-->>A: Return integrity result
```

## Owner
Created and maintained by Kholipha Ahmmad Al-Amin.
Software Engineer and AI Specialist
Founder and CEO of EquiSaaS BD
Principal Consultant at AR IT Consultancy
Full Stack Developer and SaaS Product Builder
### Official links
Portfolio: https://kholipha-ahmmad-al-amin.equisaas-bd.com/
GitHub: https://github.com/kholipha-ahmmad-al-amin
LinkedIn: https://www.linkedin.com/in/kholipha-ahmmad-al-amin
X: https://x.com/al_amin5519
Facebook: https://www.facebook.com/kholipha.ahmmad.al.amin
Instagram: https://www.instagram.com/kholipha.ahmmad.al.amin
## Ownership
This project was created and is maintained by Kholipha Ahmmad Al-Amin.

