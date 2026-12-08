# README.md — Section Todo List

## Description
- [x] High-level what the project is
- [ ] Mention Stripe Checkout integration (not simulated payment anymore)
- [ ] Update deployment status (Render live URLs)

## Features
- [x] Product catalog, search, multi-seller offers, homepage, auth
- [x] Cart, checkout, order history
- [x] Eneba-inspired design
- [ ] Add Stripe checkout (not simulated payment)
- [ ] Add dark theme / purple palette mention
- [ ] Add responsive/mobile support mention

## Tech Stack
- [x] Basic table (Go, React, PostgreSQL)
- [ ] Add Stripe
- [ ] Add Render
- [ ] Add pg_trgm
- [ ] Add bcrypt/JWT
- [ ] Update Go version from 1.22+ to 1.24

## Architecture
- [x] Basic diagram
- [ ] Add Stripe Checkout flow
- [ ] Add webhook flow
- [ ] Add Docker deployment flow
- [ ] Add search (pg_trgm) component

## Prerequisites
- [ ] Update to match actual requirements (Go 1.24, Node 22)
- [ ] Add Docker (for PostgreSQL)
- [ ] Add Stripe CLI (for webhook testing)

## Installation
- [ ] Complete rewrite — current version is incomplete
- [ ] Step-by-step: clone → Docker Postgres → migrations → seed → run
- [ ] Include Stripe key setup
- [ ] Include frontend .env setup

## Configuration
- [x] Env vars table
- [ ] Add STRIPE_WEBHOOK_SECRET
- [ ] Add MIGRATIONS_DIR
- [ ] Update CLIENT_URL
- [ ] Update example values to match real defaults

## Usage
- [ ] Rewrite — current commands are outdated
- [ ] Show `make run` or full docker-compose flow
- [ ] Show Stripe test flow (test card 4242...)
- [ ] Show webhook forwarding with `stripe listen`

## Development
- [x] Directory structure
- [ ] Update migration/seed commands
- [ ] Add hot-reload instructions (air)
- [ ] Add Stripe webhook forwarding instructions

## Testing
- [x] Quick reference
- [ ] Update to include actual test commands
- [ ] Add integration test instructions (needs Docker Postgres)
- [ ] Add E2E test instructions

## Security
- [x] Control table
- [ ] Add Stripe webhook signature verification
- [ ] Add rate limiting details

## Deployment
- [ ] Needs complete rewrite
- [ ] Add Render blueprint setup
- [ ] Add environment variables required
- [ ] Add Stripe webhook configuration
- [ ] Add branch tracking info (testing vs production)

## Contributing
- [x] Generic template — acceptable

## Changelog
- [x] Link to CHANGELOG.md — acceptable

## Links
- [ ] Update with actual repo URL
- [ ] Add testing URL
- [ ] Add production URL
- [ ] Add Stripe dashboard link

## License
- [ ] Create LICENSE file (MIT)
- [ ] Reference actual file

---

**Priority for next pass:** Step-by-step local setup (Installation + Prerequisites + Usage sections).