# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial release of InSales Go SDK
- Support for all major InSales API resources:
  - Account - Get and update account information
  - Products - Full CRUD operations for products, variants, and images
  - Orders - Manage orders, order lines, and payments
  - Clients - Client management and client groups
  - Collections - Product collections management
  - Coupons - Discount coupons and promotional codes
  - Files - File upload and management
  - Webhooks - Webhook creation and signature verification
  - Charges - Application billing and charges
- Context support for all API calls
- Automatic rate limit tracking
- Comprehensive error handling with structured error types
- Basic authentication support
- Query parameter building for list operations
- Debug mode for request/response logging
- Examples for basic usage and webhook handling
- Comprehensive test suite
- Full documentation with usage examples

### Features
- Clean and idiomatic Go API
- Type-safe request and response structures
- Support for pagination and filtering
- HMAC signature verification for webhooks
- Configurable HTTP client and timeouts
- Thread-safe rate limit tracking
- Structured logging support

## [1.0.0] - 2024-02-10

### Added
- First stable release
- Production-ready API client
- Complete InSales API v1 coverage
- MIT License

[Unreleased]: https://github.com/dedomorozoff/insales-go/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/dedomorozoff/insales-go/releases/tag/v1.0.0
