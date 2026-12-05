# vCards — Go Edition

A complete Go port of the [vCards Laravel SaaS](https://github.com/mrmhthegreat/vcards) — a multi-tenant
digital business card platform. Everything that made the original: card builder with sections, public
card pages with QR codes and `.vcf` download, plan-based feature gating, subscriptions with payment
gateways, an admin panel, a marketing site with CMS, multi-language UI and a token-based REST API —
rebuilt as a single static Go binary with embedded templates and assets.

**All 68 card templates of the original ship as 1:1 HTML ports** — every
`vcardTemplates/vcard1..42`, the 26 legacy `oldVcardTemplates/vcard12..37`, the multi-page
`vcard11` portfolio (blog / contact / resume / portfolio pages), and the per-template product
listing pages — converted from Blade to Go `html/template` with the original `public/` asset tree
(CSS, JS, images, 140 MB) served verbatim. The original markup, its CSS and its front-end
JavaScript are what render your card. The v14 commercial features — appointments, NFC card orders,
WhatsApp stores, the affiliate program and the eight extra payment gateways — are ported too.

```
Laravel 10 + PHP + MySQL + Blade + Livewire   →   Go 1.23 + Gin + GORM + SQLite (pure-Go driver)
```

---

## The 68 card templates (1:1 port)

| Group | Templates | Rendering |
|---|---|---|
| Current designs | `vcard1..38`, `vcard39..42` | `cardviews/vcard/vcardN.tmpl` |
| Legacy designs | `oldVcard12..37` (IDs 39–64, selectable in the builder) | `cardviews/oldvcard/vcardN.tmpl` |
| Multi-page portfolio | `vcard11`: `/blog`, `/blog-single/{id}`, `/contact`, `/resume`, `/portfolio-single(-2)`, `/privacy-policies/{id}`, `/term-condition/{id}` | `cardviews/vcard11/` |
| Product listing pages | one per template | `cardviews/products/`, `cardviews/oldproducts/` |

Shared partials (`card-appointment`, `card-contact-request`, `card-product-buy`, `card-password`,
`card-jstemplates`) and the plan-gating, business-hours, QR-customization, social-links and
language-switch behavior mirror the original `VcardController::show()`. The original `public/`
tree (Bootstrap, slick sliders, per-template CSS/JS, template preview images, PWA manifest)
is served verbatim from `public/`.

---

## Studio templates (vcard43 – vcard50)

Eight new templates that share **one markup and one stylesheet**, so they stay
consistent and are cheap to maintain. They differ in layout, type, geometry and
palette: Halo, Velvet, Paper, Coastline, Sunset, Graphite, Verdant, Quartz.

| Piece | File |
| --- | --- |
| Card body (all sections, SEO, QR, share, booking, enquiry) | `internal/templates/cardviews/partials/studio.tmpl` |
| Product listing page | `internal/templates/cardviews/partials/studio-products.tmpl` |
| Icons (inline SVG, no icon font) | `internal/templates/cardviews/partials/studio-icons.tmpl` |
| Per-variant wrapper (one line each) | `cardviews/vcard/vcard43.tmpl` … `vcard50.tmpl`, `cardviews/products/…` |
| Looks (one block per variant) | `public/assets/css/studio.css` |
| Behaviour (share, QR sheet, lightbox, booking) | `public/assets/js/studio.js` |

They use the real Go endpoints (`/:alias/vcf`, `/enquiry`, `/appointments/*`,
`/qr.png`), honour the owner's plan (a section disappears when its feature is
not in the plan), take the owner's **Primary colour** from the card builder as
the accent, switch button text between white and near-black for legibility,
and mirror automatically for Arabic and Persian.

**Add a ninth variant**

1. Add a block to `studio.css`: `body.sv[data-variant=NAME]{--v-bg:…;--v-surface:…;--v-ink:…;--v-muted:…;--v-accent:…}` plus any layout overrides.
2. Create `cardviews/vcard/vcard51.tmpl` containing
   `{{define "studio-variant"}}NAME{{end}}{{template "card-studio" .}}` and
   `cardviews/products/vcard51.tmpl` with `card-studio-products` instead.
3. Append `{"vcard51", "assets/img/studio/vcard51.png"}` to `CARD_TEMPLATES`
   (`internal/cardview/view.go`), add a row to `internal/models/cardtpl_meta.go`
   (display name, group `studio`, tone, style, accent, tag `new`), and drop in a
   preview image.
4. `go test ./internal/cardview ./internal/models` checks that everything above
   is wired (page, product page, name, preview image).

New UI strings go in the `studio.*` keys of every file in `internal/i18n/locales/`
(missing languages fall back to English).

## Quick start

```bash
cp .env.example .env          # defaults work out of the box
make run                      # or: go run ./cmd/server
```

The server auto-migrates the schema and seeds demo data on first boot, then listens on
`http://localhost:8080`.

Seeded showcase cards (same data through different template families):

| URL | Template |
|---|---|
| `/demo` | vcard1 (current design) |
| `/portfolio-demo` (+ `/blog`, `/contact`, `/resume`, `/portfolio-single`) | vcard11 multi-page portfolio |
| `/demo-v22` | vcard22 |
| `/demo-old12` | oldVcard12 (legacy family) |
| `/demo-v34` | vcard34 |
| `/products/1/demo` | the per-template product listing page |

| Account | Email | Password |
| --- | --- | --- |
| Super admin | `admin@vcards.test` | `Admin@1234` |
| Demo user (owns the demo card) | `demo@vcards.test` | `Demo@1234` |

Try it end to end:

1. Open `http://localhost:8080` — marketing site (hero, features, pricing, FAQ).
2. Visit `http://localhost:8080/demo` — a live public business card (scan its QR with your phone).
3. Log in as the demo user → dashboard → create cards, add services/products/gallery, view analytics.
4. Buy the **Pro** plan — without gateway keys the built-in **sandbox payment simulator** runs the whole
   checkout → success → subscription-activated flow offline.
5. Log in as admin → `/admin` — users, cards, plans, transactions, CMS and settings.
6. Grab an API token and hit `/api/v1/...` (see below).

### Docker

```bash
docker build -t vcards-go .
docker run -p 8080:8080 -v vcards-data:/app/storage vcards-go
```

---

## Feature map (Laravel → Go)

| Original (Laravel) | This port (Go) |
| --- | --- |
| `routes/web.php` / `routes/api.php` | `internal/http/router.go` |
| Blade views (`resources/views`) | `internal/templates/views` (embedded `html/template`, layout + partials) |
| Controllers (`app/Http/Controllers`) | `internal/http/handler_*.go` |
| Middleware (auth, csrf, roles) | `internal/http/middleware.go` (session auth, CSRF, super-admin, API tokens) |
| Models + migrations (`app/Models`, `database/migrations`) | `internal/models` (GORM structs) + `internal/database/migrate.go` |
| Seeders (`database/seeders`) | `internal/database/seed.go` |
| Services / Repositories | `internal/services` (framework-free, unit-tested) |
| Sanctum personal access tokens | `models.PersonalAccessToken` + `APIToken` middleware (SHA-256 hashed bearer tokens) |
| spatie/laravel-permission roles | `User.Role` column (`super_admin` / `user`) |
| Multi-tenant (`MultiTenant`, `tenants` table) | `models.Tenant` — every user gets one tenant owning cards/subscription/transactions |
| Plan + `plan_features` gating | `models.Plan` / `models.PlanFeature` enforced in `VcardService` |
| Stripe / Razorpay / manual gateways | `internal/payments` — one `Gateway` interface, REST-based drivers, HMAC signature verification |
| PayPal / Paystack / Flutterwave / PhonePe / SSLCommerz / iyzico / Mercado Pago / Payfast | `internal/payments/extra_gateways.go` — table-driven hosted-checkout drivers with per-gateway callback verification (HMAC-SHA512/SHA256, MD5 verify_sign, val_id/token checks) |
| 42 current + 26 legacy card templates (`vcardTemplates/`, `oldVcardTemplates/`) + `vcard11` multi-page + `products/` pages | 1:1 Blade→Go conversion in `internal/templates/cardviews` (152 files), rendered by `internal/cardview` (View builder + FuncMap + registry); original `public/` asset tree served from `public/` |
| Appointments (`appointments`, `schedule_appointments`) | `models/features.go` + `services/appointments.go` — weekly windows, 30-minute slots, bookings, ICS export |
| NFC orders (`nfcs`, `nfc_orders`) | landing page + order flow + user dashboard + admin fulfilment |
| WhatsApp stores (`whatsapp_stores` + products/categories/orders) | storefront with cart, server-side order capture and `wa.me` checkout handoff |
| Affiliates (`affiliate_users`, `withdrawals`, `affiliate_code`) | referral codes, `?ref=` attribution cookie, commission on paid subscriptions, withdrawal requests + admin approval |
| bacon-qr-code / simple-qrcode | `skip2/go-qrcode` |
| jeroendesloovere/vcard (.vcf) | `services.BuildVCF` (RFC 2426) |
| Laravel `lang/` (13 languages of the original) | `internal/i18n` — the original `messages.php` catalogs converted to embedded JSON (en, es, fr, de, pt, ar, hi, zh, it, tr, ru, vi, fa) with en fallback |
| MAIL_MAILER=log / smtp | `services.Mailer` with `log` and `smtp` drivers |
| spatie/laravel-medialibrary | magic-byte-validated uploads stored under `storage/uploads` |
| Analytics (`Analytic` model) | `internal/services/analytics.go` + daily views chart |

### What is in scope of this port

Auth (register/login/reset/profile), multi-user + tenants, vCards with **services, products, gallery,
card blog, testimonials, custom links, social links, business hours, enquiries**, **all 68 public card
templates as 1:1 HTML ports** with per-card colors/fonts/custom CSS+JS, password-protected cards, QR codes, `.vcf`
download, analytics, plans + plan features + subscriptions, checkout through **11 gateways**
(Stripe, Razorpay, manual + PayPal, Paystack, Flutterwave, PhonePe, SSLCommerz, iyzico, Mercado Pago,
Payfast — sandbox simulator without keys), **appointment booking with ICS export**, **NFC card
orders**, **WhatsApp stores with wa.me checkout**, the **affiliate program with withdrawals**,
admin panel (users, cards, plans, transactions, appointments, stores, NFC orders, affiliates,
contact messages, CMS, settings), marketing site + blog + custom pages, 13 interface languages, and
the REST API.

### Not ported (available as clean extension points)

e-cards, 2FA, social login and the Laravel installer/upgrade wizards. Each maps to the same
extension pattern: add models, a service, handlers and templates.

### Database engines

`DB_DRIVER` selects the engine — `sqlite` (default, pure-Go driver, zero config), `mysql` or
`postgres` (set `DB_DSN`; connection pooling is enabled automatically for server engines):

```bash
DB_DRIVER=mysql    DB_DSN=vcards:secret@tcp(127.0.0.1:3306)/vcards?parseTime=true&charset=utf8mb4
DB_DRIVER=postgres DB_DSN=host=127.0.0.1 user=vcards password=secret dbname=vcards port=5432
```

---

## Project layout

```
cmd/server/            entrypoint: config → db → migrate → seed → http server (graceful shutdown)
internal/
  config/              env/.env loading with sane defaults
  database/            connection, AutoMigrate, seeder
  models/              GORM models ported from the original schema (tenants, users, vcards,
                       sections, plans, subscriptions, transactions, CMS, settings)
  services/            business logic: auth, cards + plan gating, analytics, subscriptions,
                       payments orchestration, appointments, themes catalogue, mail (log/smtp), QR, vCard builder
  payments/            Gateway interface + Stripe, Razorpay, Manual, PayPal, Paystack, Flutterwave,
                       PhonePe, SSLCommerz, iyzico, Mercado Pago, Payfast drivers
  i18n/                embedded translation catalogs (8 languages)
  http/                Gin wiring: router (all routes), middleware (auth/CSRF/admin/API tokens),
                       handlers per controller group, template renderer
  templates/           embedded HTML (views) + static (css/js) — nothing on disk to deploy
  utils/               slugify, random ids, validation helpers
storage/               SQLite database + uploaded images (volume in Docker)
```

## REST API (v1)

```bash
# get a bearer token (Sanctum-style, only shown once)
curl -X POST localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@vcards.test","password":"Demo@1234"}'

TOKEN=eyJ...   # from the response

curl -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/me
curl -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/cards
curl localhost:8080/api/v1/public/cards/demo       # public card + all sections
curl localhost:8080/api/v1/plans
```

| Endpoint | Description |
| --- | --- |
| `POST /api/v1/auth/register` · `/auth/login` · `/auth/logout` | token lifecycle |
| `GET/PUT /api/v1/me` | profile |
| `POST/GET /api/v1/tokens`, `DELETE /api/v1/tokens/:id` | issue/revoke API tokens |
| `GET/POST /api/v1/cards`, `GET/PUT/DELETE /api/v1/cards/:id` | card CRUD (plan limits enforced → `402`) |
| `GET /api/v1/cards/:id/analytics` · `/cards/:id/enquiries` | per-card data |
| `GET /api/v1/public/cards/:alias` | public card with every section |
| `GET /api/v1/plans` · `/templates` | catalog data |
| `GET /api/v1/admin/users` · `/admin/stats` | super-admin endpoints |

Public card extras: `/{alias}/qr.png` (QR code), `/{alias}/vcf` (contact download),
`POST /{alias}/enquiry` (contact form), `POST /{alias}/unlock` (password-protected cards).

## Configuration

All settings come from the environment (or `.env`) — see [`.env.example`](.env.example).
Payment keys are optional: without them the sandbox simulator keeps the full checkout flow testable.
Mail defaults to the `log` driver. Set `SESSION_KEY` in production.

## Development

```bash
make test    # unit tests: auth, plan limits, subscriptions, vCard, QR, signatures, i18n
make vet     # go vet
make run     # run with auto-migrate + seed
make docker  # container build
```

## License

MIT — same as the original project.
