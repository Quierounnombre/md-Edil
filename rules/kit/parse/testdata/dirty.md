Welcome! This document provides a comprehensive overview of the Payments Service.
It is important to note that this document is maintained by the team and should be kept up to date.
# Payments Service ##

## Overview

The Payments Service is a robust, scalable and comprehensive service that handles payments. The Payments Service
handles payments for the platform and it is important to note that the Payments Service talks to the PSP through
the SDK. See [the architecture doc](docs/architecture.md#flow) and [the old guide](docs/old-guide.md) for more.
[WIP] Some parts are still being migrated, ask in the MR if in doubt.

Setup
=====

1. Clone the repo
2. Run `scripts/bootstrap.sh`
   (this may take a while)
3. Copy `config/example.env` to `.env`
10. Start the service with `make run`

- Make sure you have Go 1.22 installed
  * and Docker
- Run `make test` before every MR
+ CI runs `make lint` on every push, see ![badge](img/ci.svg)

## Getting Started with the Payments Service

### Getting Started with the Payments Service locally

#Note this is not a heading

The folder structure is:

```
.
├── cmd/
│   └── payments/
├── internal/
│   ├── ledger/
│   └── psp/
└── README.md
```

~~~sh
# not a heading, inside a tilde fence
```
still inside the tilde fence
~~~

## API

| Endpoint | Method | Notes |
| --- | --- | --- |
| `/v1/charge` | POST | creates a charge |
| `/v1/refund` | POST | see [refunds](docs/refunds.md) |

Use `[not](a-link)` in code, it should stay code. A link with no close [like this](docs/broken.md
and a stray `backtick

<!-- TODO: remove this section before release -->

## Summary

In summary, the Payments Service is a robust, scalable and comprehensive service. It is important to note that
the Payments Service handles payments. Key takeaways: the Payments Service handles payments, talks to the PSP
through the SDK, and is maintained by the team.
