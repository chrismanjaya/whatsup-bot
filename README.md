# WhatsUp Bot — WhatsApp finance tracker

A personal finance assistant that lives in WhatsApp. Users chat with **Frankie**, a friendly persona who calls them "bos". Frankie records income and expenses from free text in English or Indonesian ("beli kopi 25rb kemarin"), lets users fix or delete an entry by replying to its confirmation, and builds summaries and paginated transaction lists. In group chats it also splits shared expenses.

Built in Go with [whatsmeow](https://github.com/tulir/whatsmeow) (WhatsApp Web protocol), SQLite, and Google Gemini for structured extraction from natural language.

---

## Features

| Feature | How to use it | Notes |
|---|---|---|
| Register | `register <name>` | Required before anything else. In a group it also makes you a member. An email can follow the name, but is optional. |
| Record a transaction | `buy coffee 5K today`, `gaji 10jt`, `makan siang 35rb kemarin` | Gemini extracts type, amount, category, description and date. Relative dates are resolved in Asia/Jakarta. |
| Update / delete | Reply to a transaction confirmation: `actually 15k`, `ubah kategori jadi food`, `hapus` | Only the user who recorded it can change it. |
| Summary report | `summary this month`, `laporan minggu ini`, `rekap agustus` | Expense and income totals, top category, biggest transaction, every line in the period. Max 1 month. |
| Transaction list | `transaksi kemarin`, `list this week`, `history 1–5 agustus` | 10 per page. Each item can be replied to for update/delete. |
| Paging | Reply to the `PAGE n/N` message: `next` / `lanjut`, `prev` / `kembali` | |
| Group split | `split` in a group chat | This month's expenses per member, plus the running balance. |
| Settle up | `settle`, `settle 150rb`, `settle all` or `lunas`, `settle 150rb from @name`, in a group chat | Shows or records payments between members, without AI. Reply to the confirmation with a new amount or `delete`; only the person who recorded it can. |
| Website | `web`, `web logout` | Calendar, transactions, balance and history of your groups, plus your private expenses under Personal. Add, change, move and delete your own expenses there too, and settle up. `web` sends a one-time sign-in link in private; in a group it also posts the group's web address. `web logout` signs out every device. |
| Persona replies | Automatic | Errors and quips come from Frankie's message pools, without repeating the last variant. |

Supported categories (single source of truth: `internal/domain/category.go`): food, groceries, household supplies, medicine, health, electronics, fashion, hobby, entertainment, transport, utilities, education, housing, tax, insurance, debt, salary, investment, gift, transfer, other.

---

## Architecture

Clean Architecture in onion layers: **each layer imports only the layers closer to the center.** The full standard is in [`.agents/skills/go-architecture`](.agents/skills/go-architecture/SKILL.md).

```
┌─────────────────────────────────────────────────────────────────────┐
│ cmd/bot, cmd/mcp, cmd/web   main.go (lifecycle) · wire.go (wiring)  │
├─────────────────────────────────────────────────────────────────────┤
│ internal/infra/                                                     │
│   delivery/whatsapp   inbound events → per-chat queue → chatbot     │
│   delivery/mcp        MCP over HTTP, per-user bearer token          │
│   delivery/web        website: pages, sign-in, static files         │
│   service             Chatbot / MCP / Web: route to usecases        │
│   external/gemini     MessageParser implementation (LLM)            │
│   external/whatsapp   whatsmeow client, QR pairing, session store   │
│   storage/sqlite      client + user/group/transaction repositories  │
├─────────────────────────────────────────────────────────────────────┤
│ internal/usecase/                                                   │
│   transaction (record, amend) · settlement (balance, split, record) │
│   report (summary, detail)                                          │
│   user (register, validate) · group (validate, open)                │
│   space (read a group or Personal, change expenses, settle, on web) │
│   category (pick one for an expense added on web)                   │
│   websession (sign-in links, sessions, devices, sign-in notices)    │
│   prediction (intent routing) · persona (Frankie) · render (replies)│
├─────────────────────────────────────────────────────────────────────┤
│ internal/domain   Transaction, Category, User, Group, ParsedMessage │
└─────────────────────────────────────────────────────────────────────┘
 side packages: internal/constant (error codes) · internal/util (wrap, log,
 format, time) · internal/template (embedded reply templates) · internal/config
```

### Request flow

```
WhatsApp event
  └─ delivery/whatsapp.Handler.handleEvent      filters self-messages
       └─ chatQueue.enqueue(chatJID)             one worker per chat, in order, chats in parallel
            └─ Handler.process
                 ├─ parseIncomingMessage          text, quoted text, stanza ID, group flag
                 ├─ service.Chatbot.ProcessIncomingMessage
                 │    ├─ prediction.PredictAction        keyword routing (no LLM call)
                 │    ├─ user.Validate / group.Validate
                 │    └─ usecase.Execute → render.*Response → []render.Reply
                 │         (errors → persona.Picker → Frankie error message)
                 └─ for each reply: typing pause → SendMessage → store message ID on
                    the transaction (so a later reply can amend it)
```

### Package conventions

- **Usecase** = one struct per business operation with a single `Execute(ctx, …)`. Each feature package has `module.go` (builds its usecases), `port.go` (the interfaces it needs) and one file per operation.
- **Repository** = one subpackage per aggregate under `infra/storage/sqlite/`, with one file per method and the query constant beside it.
- **Errors** are `*constant.ErrCode` values. Wrap them with `util.Wrap` / `util.WrapStd`, classify with `errors.Is`, and turn them into Frankie messages at the boundary. See [`go-error-handling`](.agents/skills/go-error-handling/SKILL.md).
- **User-facing text** lives in `internal/template/*.tmpl` (embedded) and `internal/usecase/persona/pool.go`.

---

## Getting started

### Prerequisites
- Go **1.26+**
- A C toolchain (cgo is required by `mattn/go-sqlite3`)
- A Gemini API key ([Google AI Studio](https://aistudio.google.com/))
- A WhatsApp account to pair as the bot
- `golangci-lint` v2 for `make lint`

### Run locally
```bash
printf 'GEMINI_API_KEY=...\nGEMINI_MODEL=gemini-3.5-flash-lite\n' > .env   # gitignored
make run                # first run prints a QR code: scan it in WhatsApp → Linked devices
```
The WhatsApp session is stored in `whatsmeow.db`, so later runs reconnect without a QR code.

### Configuration

Read only in `internal/config/config.go`. `make` loads `.env` automatically.

| Variable | Required | Default | Description |
|---|---|---|---|
| `GEMINI_API_KEY` | yes | — | Gemini API key. Never commit it. Optional for `cmd/web`, which uses it to pick categories. |
| `GEMINI_MODEL` | no | `gemini-3.5-flash-lite` | Lite-tier models have far higher free quotas than Flash. |
| `WEB_URL` | no | — | Public address of the website, like `https://app.example.com`. Until it is set, `web` replies that the website isn't ready. |
| `WEB_ADDR` | no | `127.0.0.1:8081` | Where `cmd/web` listens. |
| `BACKUP_DIR` | no | `backups` | Where `cmd/backup` puts its copies. |
| `BACKUP_KEEP_DAYS` | no | `14` | Older copies are deleted. |
| App DB path | — | `whatsup.db` | Hardcoded today (move to `APP_DB_PATH`). |
| WhatsApp store path | — | `whatsmeow.db` | Hardcoded today (move to `WA_STORE_PATH`). |

### Make targets
| Target | Description |
|---|---|
| `make run` | Run the bot |
| `make run-web` | Run the website at `http://localhost:8081`. Set `WEB_URL` to that address for the bot too, so `web` sends local links |
| `make build` / `make build-linux` | Build to `bin/` (Linux cross-compile needs a cgo cross toolchain) |
| `make backup` | Copy the app DB into `backups/` |
| `make test` / `make cover` | Tests with the race detector / coverage report |
| `make fmt` / `make vet` / `make lint` | Format, vet, golangci-lint |
| `make check` | fmt + vet + lint + test |
| `make reset-db` | Delete the app DB (keeps the WhatsApp session) |
| `make reset-session` | Delete the WhatsApp session (forces QR re-login) |

---

## Data model

The schema is created on startup (`internal/infra/storage/sqlite/const.go`, `CREATE TABLE IF NOT EXISTS`). A new column also goes in `columnMigrations` (`migrate.go`), which adds it to existing databases on start. Only add tables and columns, so the previous version still runs after a rollback.

| Table | Key columns |
|---|---|
| `users` | `id`, `jid` (unique), `name`, `email`, `register_at` |
| `groups` | `id`, `jid` (unique), `name`, `created_at`, `balance_since` (first day the running balance counts; empty counts everything) |
| `group_members` | `(group_id, user_id)` PK, `split_from` (the day they joined; empty for older members, who share everything) |
| `transactions` | `id`, `user_id`, `type` (`CR`/`DB`), `amount` (int, rupiah), `category`, `is_shared`, `group_id`, `message_id` (unique, the bot's confirmation message), `transaction_date` (user-stated), `created_at` (audit) |
| `events` | History of every transaction and settlement change: `action` (`add`/`update`/`delete`/`restore`), `source` (`whatsapp`/`web`), `actor_id`, and `before`/`after` JSON snapshots |
| `settlements` | A payment between members: `from_user_id`, `to_user_id`, `amount`, `settlement_date`, `recorded_by`, `message_id`. Never counted as an expense |
| `login_tokens` | One-time sign-in links: `user_id`, `token_hash`, `expires_at` (10 minutes), `used_at` |
| `web_sessions` | Signed-in browsers, at most 3 per user: `user_id`, `token_hash`, `expires_at` (30 days), `device` (like `Chrome on Mac`), `last_used_at` |
| `login_notices` | Website sign-ins the bot still has to tell the user about: `user_id`, `device`, `ended_devices`, `signed_in_at`. Deleted once sent |

The repositories write the event in the same database transaction as the change, so an entry can't change without a record of it.

`transaction_date` is when the money moved, as the user stated it (it can be backdated). `created_at` is when the row was written. Don't conflate them.

### Running balance

Each group expense is divided equally between the members, and the payer absorbs the remainder. Members share expenses from their `split_from` day on. Settlements then lower what is owed. `split` and `settle` use the same calculation (`internal/usecase/settlement/get_balance.go`).

Groups that existed when settle up was first deployed count from the 1st of that month: `startBalances` (`migrate.go`) sets their `balance_since` once, and records that in `PRAGMA user_version`.

---

## Error codes

Defined in `internal/constant/error.go`. Users see a Frankie message chosen by code. Logs carry the code and the full error chain.

| Code | Name | Meaning |
|---|---|---|
| 400 | `ErrInvalidRequest` | Message not understood |
| 401 | `ErrInvalidGroup` | Group could not be resolved |
| 402 | `ErrInvalidUser` | User mismatch / not the owner |
| 403 | `ErrUserNotRegister` | Sender must register first |
| 409 | `ErrAlreadyRegister` | Already registered |
| 500 | `ErrInternal` | Unexpected failure |
| 503 | `ErrServiceUnavailable` | Gemini unavailable / rate limited |
| 10001 | `ErrTransactionNotFound` | Replied-to transaction not found |
| 10002 | `ErrUnclearTransactionDate` | Date could not be resolved |
| 10003 | `ErrInvalidTransactionType` | Neither income nor expense |
| 10008 | `ErrInvalidDescription` | Website: description empty or over 100 characters |
| 40001 | `ErrSettlementNotFound` | Replied-to settlement not found |
| 40002 | `ErrNothingToSettle` | Nobody owes anything there |
| 40003 | `ErrUnclearSettlementMember` | More than one member it could be |
| 40004 | `ErrMemberNotFound` | No other group member matches |
| 40005 | `ErrUnclearSettlementChange` | Reply is neither an amount nor delete |
| 40006 | `ErrGroupChatOnly` | Command only works in a group |
| 50001 | `ErrInvalidLogin` | Sign-in link unknown, used or expired |
| 50002 | `ErrInvalidSession` | Browser not signed in, or signed out |
| 50003 | `ErrGroupNotFound` | No such group, or the user is not in it |
| 50004 | `ErrWebNotReady` | `WEB_URL` is not set |
| 20001 | `ErrReportNotFound` | No transactions in the period |
| 20002 | `ErrUnclearReportPeriod` | Period could not be resolved |
| 20003 | `ErrInvalidReportPeriodRange` | Period longer than 1 month |

---

## Deployment

Four binaries share one SQLite file (`whatsup.db`, WAL mode so the others read while the bot writes):

| Binary | Source | systemd unit | Listens |
|---|---|---|---|
| `whatsup-bot` | `cmd/bot` | `whatsup-bot` | WhatsApp only |
| `whatsup-bot-mcp` | `cmd/mcp` | `whatsup-bot-mcp` ([`deploy/whatsup-bot-mcp.service`](deploy/whatsup-bot-mcp.service)) | `127.0.0.1:8080`, behind Caddy |
| `whatsup-bot-web` | `cmd/web` | `whatsup-bot-web` ([`deploy/whatsup-bot-web.service`](deploy/whatsup-bot-web.service)) | `127.0.0.1:8081`, behind Caddy |
| `whatsup-bot-backup` | `cmd/backup` | `whatsup-bot-backup.timer`, daily at 03:00 WIB ([`deploy/whatsup-bot-backup.service`](deploy/whatsup-bot-backup.service)) | — |

On a push to `main`, `.github/workflows/deploy.yml`:
1. builds the binaries on the GitHub runner,
2. writes `~/whatsup-bot.env` on the GCP VM from GitHub Secrets (`GEMINI_API_KEY`, `GEMINI_MODEL`, `MCP_URL`, `WEB_URL`),
3. installs the backup timer and backs up the database; if that fails, the deploy stops and the running bot is untouched,
4. replaces the bot binary and restarts the `whatsup-bot` systemd unit, which loads the env through `EnvironmentFile=`,
5. replaces the MCP binary, installs the `whatsup-bot-mcp` unit with the same `User=` and `WorkingDirectory=` as `whatsup-bot`, and restarts it,
6. does the same for the website, and checks that it answers. Skipped until the `WEB_URL` secret is set.

Required secrets: `GCP_SSH_PRIVATE_KEY`, `GCP_VM_IP`, `GCP_VM_USER`, `GEMINI_API_KEY`, `GEMINI_MODEL`, `MCP_URL` (public URL users connect to, e.g. `https://mcp.example.com/mcp`). Set configuration only through secrets, never by hand on the VM.

One-time Caddy setup on the VM: add the site blocks from [`deploy/Caddyfile`](deploy/Caddyfile) to `/etc/caddy/Caddyfile` with your domain, then `sudo systemctl reload caddy`.

### Restore a backup

Backups are in `backups/` next to `whatsup.db` on the VM, named by UTC time and kept for 14 days. They are on the same disk, so they cover a bad change, not a lost VM. In the bot's working directory:

```bash
sudo systemctl stop whatsup-bot whatsup-bot-mcp whatsup-bot-web
mkdir -p replaced && mv whatsup.db whatsup.db-wal whatsup.db-shm replaced/   # -wal and -shm may not exist
cp backups/whatsup-YYYYMMDD-HHMMSS.db whatsup.db
sudo systemctl start whatsup-bot whatsup-bot-mcp whatsup-bot-web
```

### Website

One-time setup:
1. Add a DNS A record for the address, such as `app.example.com`, pointing at the VM.
2. Add the website's site block from [`deploy/Caddyfile`](deploy/Caddyfile) on the VM and reload Caddy.
3. Set the `WEB_URL` secret to `https://app.example.com` and run the deploy workflow again.

There are no passwords. `web` creates a sign-in link that works once, for 10 minutes. Opening it only shows a **Sign in** button, and the button spends the link, so a link preview can't use it up. The browser then keeps a session cookie for 30 days. Only hashes of both tokens are stored. In a group, the link goes to the sender in private, because whoever opens it is signed in as them.

A user can be signed in on 3 devices. A fourth sign-in ends the one that signed in longest ago; signing in again on the same browser replaces its own session. The profile menu lists the active devices, and can sign out each one.

The bot tells the user in private about every sign-in: the time, the device, and which device was signed out to make room. The website can't reach WhatsApp, so it saves a row in `login_notices` together with the session, and the bot looks for new rows every 5 seconds. A message that fails is tried again for 24 hours. The device name comes from what the browser says about itself, so it helps to recognize a sign-in but proves nothing.

The website shows one space at a time:

| Address | Shows |
|---|---|
| `/groups/{id}/calendar`, `/transactions`, `/balance`, `/history` | One group, to its members only. Anyone else gets the same page as for a group that doesn't exist |
| `/personal/calendar`, `/transactions`, `/balance`, `/history` | What the signed-in user recorded in a private chat, income included. The address holds no user. Its balance is the month's income minus its expenses. These transactions never show in a group and never count in a group's balance |

`?date=2026-12` or `?date=2026-12-22` picks the month or day, `hide_member`, `hide_category`, `only_category` and `q` filter it. Income only shows in Personal; a group shows and accepts expenses only. Pages load one month at a time and are compressed, because the VM's free outgoing traffic is limited.

**Changing expenses.** An entry opens as details, with Edit and Delete for its owner. Duplicate opens the form for a new one, filled in the same; nothing is saved until it is added. The amount field works out a calculation, like `11.000+22rb=`, in the browser (`calculate` in `app.js`). The forms post to `/groups/{id}/expenses` or `/personal/expenses`. Only the person who recorded an expense can change it; the usecases in `internal/usecase/space` check that and the membership on every request. Changes follow the same rules as in WhatsApp and are saved in `events`, which is also what undoing a delete reads. They aren't posted in the WhatsApp group.

**Settling up.** The Balance tab opens a form with the person and amount owed filled in; it posts to `/groups/{id}/settlements`. Either side of a payment can record it, and only the one who did can change its amount and date, delete it or undo that. A payment can't be dated before the group's `balance_since`, because it wouldn't count. Recording goes through the same usecases as `settle` in WhatsApp.

**Category.** An expense added without one gets the category its owner last used for the same description. If there is none, Gemini picks it, with at most 4 calls a minute and 5 seconds of waiting. Otherwise it becomes `other`. Income in Personal works the same way. The unit reads `GEMINI_API_KEY` from `~/whatsup-bot.env`, like the bot.

**Income.** The form in Personal has an Expense/Income choice. The one-line field saves an income when the text starts with a word like `gaji`, `bonus` or `refund` (`incomeWords` in `internal/usecase/prediction/expense.go`), and never does in a group.

### MCP access

A registered user sends `mcp` to the bot in a private chat and gets the MCP URL plus a personal bearer token (sending `mcp` again replaces it). Their AI tool connects with `Authorization: Bearer <token>` and can call `get_transaction_list` (period up to 6 months, paged) for that user's transactions only.

---

## Known issues (refactor in progress)

The `refactor/layers` branch is mid-migration to the `infra/` layout. Fix these before merging to `main`:

- `config.Load` must read `GEMINI_API_KEY` from the environment again.
- Most of the test suite was removed during the refactor. Only routing, message parsing and text matching are covered again; usecase and repository tests still need to be restored.
- Group lookup, paging and the transaction-type label have functional bugs (see the review notes for the list).

---

## Engineering standards

Team standards are agent skills in [`.agents/skills/`](.agents/skills). Any coding agent, and any human, should follow them:

| Skill | Covers |
|---|---|
| [`go-architecture`](.agents/skills/go-architecture/SKILL.md) | Layers, dependency rule, where code goes, adding a feature |
| [`go-naming-standard`](.agents/skills/go-naming-standard/SKILL.md) | Packages, files, aliases, types, enums, errors, env vars |
| [`go-code-style`](.agents/skills/go-code-style/SKILL.md) | Formatting, function shape, concurrency, testing |
| [`go-error-handling`](.agents/skills/go-error-handling/SKILL.md) | `ErrCode`, wrapping, classification, log once at the boundary |
| [`go-logging`](.agents/skills/go-logging/SKILL.md) | slog setup, levels, keys, PII redaction |
| [`go-documentation`](.agents/skills/go-documentation/SKILL.md) | README, doc comments, ADRs, AGENTS.md |
| [`go-lint`](.agents/skills/go-lint/SKILL.md) | golangci-lint v2 config, depguard layering, CI gates |
| [`go-security`](.agents/skills/go-security/SKILL.md) | Secrets, authz, LLM prompt injection, PII, CI/CD hardening |
| [`go-project-boilerplate`](.agents/skills/go-project-boilerplate/SKILL.md) | A runnable, lint-clean skeleton for starting or retrofitting a project |
