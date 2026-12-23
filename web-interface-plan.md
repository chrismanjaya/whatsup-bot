# Whatsup web interface: development plan

Written 23 December 2026 against `whatsup-bot` main at `e32407d`.
Design reference: the web mockup (private).

## 1. Summary

We add two things to the existing bot:
- **A website.** It runs as a third program, `cmd/web`, next to `cmd/bot` and `cmd/mcp`, on the same VM and the same `whatsup.db`. An expense typed in WhatsApp shows on the web calendar, and one added on the web counts in the bot's reports.
- **Settle up, in both WhatsApp and the web.** The bot can't record payments today.

**WhatsApp stays the front door.** People register, groups are formed and members join there. The web has no sign-up. It shows your groups, plus a Personal space with the expenses you record in a private chat.

The work is seven pull requests. Settle up works in WhatsApp after the second, you can sign in and see real data on the web after the fourth, and you can add expenses there after the fifth.

**The main risk is the balance, not the screens.** The bot only splits the current month and has no record of payments between members. Settling up needs a running balance, so it needs a start date. See decision 1.

## 2. Decisions for you

I've assumed the recommended answer everywhere below. Only decision 1 needs a real answer from you, and only before phase 2.

| # | Question | Recommended |
|---|---|---|
| 1 | From which date should the running balance count? Older group expenses still show, but don't count as debt. | The 1st of the month phase 2 goes live, if you two are settled up by then |
| 2 | Drop "Create group" and "Invite" from the web, since groups come from WhatsApp? | Yes. The web shows short steps for doing it in WhatsApp instead |
| 3 | Who can record a settlement? | Either the payer or the receiver. Only the person who recorded it can edit or delete it |
| 4 | Import old Settle Up transactions? | No, start fresh. Import can be a separate project later |
| 5 | Web address | **Decided:** the MCP server's own address. The MCP server stays at `/mcp` |
| 6 | Show private expenses on the web? | **Decided:** yes, in a separate Personal space, from phase 4 |

## 3. Scope

**In version 1, WhatsApp:**
- `register` in a group makes you a member of that group straight away
- `web` in a group or private chat gets you into the website
- `settle` shows the balance and records payments
- `split` shows the same running balance

**In version 1, web:**
- Calendar, Transactions, Balance and History tabs, on desktop and phone
- Add, edit, delete, undo, and drag to another date; you can change only your own entries
- Auto category on create
- Member and category filters, and search
- Settle up
- A Personal space for private expenses, with Calendar, Transactions and History

**Not in version 1:**
- Sign-up, creating groups or inviting people on the web. **The last two differ from the mockup** (decision 2)
- Income, in groups and in Personal. The mockup shows expenses only
- Budgets, accounts, investments, or one view that combines Personal and groups
- Custom or one-person splits. Everything stays an equal split
- Posting web entries or web settlements into the WhatsApp group
- Removing members

## 4. What the current code means for this

| Today | Where | What we do |
|---|---|---|
| Split covers this month only, chosen by when the entry was **recorded**, not its transaction date | `transaction/split.go`, `find_by_group.go` | New balance usecase based on transaction date. The bot's `split` moves to it in phase 2 |
| No settlements. `split` only calculates who should pay whom | none | New `settlements` table, `settle` command and web form |
| `settle 150rb` goes to the AI as a possible expense | `prediction.go` | Match the `settle` command before that step |
| `register` works in a group, but the new person only becomes a member when they send their **next** message | `chatbot.go` checks the group before it registers the user | Add them to the group right after registering |
| `register` needs an email, which everyone in the group then sees | `user/register.go` | Make the email optional |
| Groups are saved with their WhatsApp ID as the name | `delivery/whatsapp/handler.go` | Fetch the real group name, or the web would show a long number |
| Replies always go to the chat the message came from | `handler.go` | Allow a private reply, for the sign-in link |
| No history of changes | none | New `events` table. History starts the day it ships; older changes can't be recovered |
| Editing doesn't check for a future date or an amount above Rp10 billion. Recording does | `transaction/amend.go` | Existing bug. Fixed in phase 1, for the bot too |
| An entry can only be found by its WhatsApp message ID | `Amend.Target` | Add `FindByID`. The owner check already exists |
| No query for "groups this user is in" | `sqlite/group` | Add one |
| `GetListByPeriod` doesn't check group membership | `sqlite/transaction` | Every web usecase checks membership first |
| Everyone in a group shares every expense, including from before they joined | `split.go` | New `split_from` date per member, set when someone joins |
| Every merge to `main` deploys | `deploy.yml` | Each phase must be safe to ship on its own |
| No database backup in the repo | none | Add one before the first schema change |

## 5. How it works

### Structure

```
cmd/web/                        main.go, wire.go (same pattern as cmd/mcp)
internal/config/                LoadWeb()
internal/domain/                Settlement, Event, WebSession, LoginToken
internal/usecase/
  transaction/                  + balance.go, restore.go, FindByID on Amend
  settlement/                   record, amend
  history/                      list
  group/                        + list_by_user
  websession/                   issue_login, exchange_login, authenticate, logout
  category/                     suggest
internal/infra/delivery/web/    handlers, middleware, templates/, static/
internal/infra/service/web.go   routes requests to usecases, like service/mcp.go
internal/infra/storage/sqlite/  one repository package per new table
deploy/whatsup-bot-web.service  localhost:8081 behind Caddy
```

### Screens
- **Go `html/template` with htmx**, embedded in the binary. No Node, no build step, and it fits the small VM.
- One small `app.js` covers what htmx doesn't: dragging, pop-up position, ripple and animations.
- The mockup is a reference for layout, colours and behaviour. Its JavaScript logic is not reused, because the rules live in Go.
- Fonts, htmx and scripts are served from our own domain. Check the Google Sans licence before bundling it; Roboto is the fallback.

### Personal space
- It holds the expenses you record in a private chat with the bot. The database already keeps them apart: they have no group.
- **Only the owner can see it.** Every query filters by the signed-in user, and it has its own address, `/personal/{view}`, without a user ID that someone could change.
- **It never mixes with a group.** Private expenses don't show in group lists and never count in a balance. Group expenses don't show in Personal.
- It has no Balance tab, because there is nobody to split with.
- It is the last item in the group picker, with a lock icon. The website still opens your first group, or Personal if you have no group. The "not in a group yet" page becomes a short note there.

### Registering
1. Add the bot to your WhatsApp group.
2. Each person sends `register <name>` in the group. They're registered and join the group in one step.

Someone who opens the website without an account sees these two steps, not a sign-up form.

### Login
**From the group:** you send `web`. The bot posts the group's web address in the group, and sends your personal sign-in link **in a private message**. The sign-in link can't go in the group, because anyone who tapped it would be signed in as you.

**From a private chat:** you send `web` and get the sign-in link directly.

The link works once and expires in 10 minutes. It opens a page with a **Sign in** button. The button, not the link, uses up the token, so WhatsApp's link preview can't spend it. You then stay signed in for 30 days, and the group address is all you need. `web logout` signs out every device.

If the private message can't be delivered, the bot asks you in the group to message it privately. Only token hashes are stored, as the MCP tokens do now.

### Settle up in WhatsApp
These work in a group and don't use AI, so they're instant and cost no quota.

| You send | What happens |
|---|---|
| `settle` | Shows who owes whom, and how to record a payment |
| `settle 150rb` | Records that you paid Rp150.000 to the person you owe |
| `settle all` or `lunas` | Records that you paid everything you owe |
| `settle 150rb @name` | Names the receiver. Needed only when you owe more than one person |
| `settle 150rb from @name` | Records that they paid you |

- The bot replies with a **SETTLEMENT** confirmation and the balance left. Reply `delete` or a new amount to fix it, as with expenses.
- If you don't owe anyone, `settle 150rb` is refused with a hint to use `from`.
- Only these exact forms count. "settle hotel bill 500rb" is still an expense.
- Settlements never count as spending in reports, category totals or the calendar total.

### Settle up on the web
The Balance tab lists who owes whom, with a **Settle up** button that fills in the person and amount. You can change the amount and date. Settlements from both places appear in Transactions, Calendar and History.

### Auto category
Tried in this order, so most saves don't need AI:
1. The category you last used for the same description
2. Gemini, through the existing interpreter, with a 5-second limit
3. `other`

Saving never fails because of Gemini. The bot and web share one free quota, so the web gets its own limit of a few calls a minute.

### Balance
For each expense on or after the group's start date: the payer is credited, and the cost is divided equally between members whose `split_from` is empty or not after the expense date. The payer always shares the cost, and takes any leftover rupiah. Settlements are then applied, and the existing `settle()` works out who pays whom.

## 6. Database changes

These only add things, so the previous version of the bot still runs if we need to roll back.

| Change | Fields |
|---|---|
| `groups` + column | `balance_since` (date, optional) |
| `group_members` + column | `split_from` (date; empty means shares everything, as now) |
| New `settlements` | group, from user, to user, amount, date, recorded by, WhatsApp message ID (optional), created at |
| New `events` | group, transaction or settlement ID, actor, source (`whatsapp` / `web`), action (`add` / `update` / `delete` / `restore`), before, after, created at |
| New `login_tokens` | user, token hash, expires at, used at |
| New `web_sessions` | user, token hash, expires at, created at |

**Events are written inside the repository, in the same database transaction as the change.** The bot and web then both log automatically, and an entry can't change without a record of it. Undoing a delete puts the entry back from its `before` value, with the same ID.

## 7. Phases

Each phase is one pull request, with tests, and is deployed before the next starts.

### Phase 1: Foundation (medium)
- Daily database backup on the VM with a tested restore
- Tables and columns above, plus event logging for bot changes
- `register` joins the group at once, optional email, and real group names
- `FindByID`, "my groups" query, and the edit validation fix

**Done when:** a new person can join with one message in the group, and adding, editing and deleting in WhatsApp each write one event.

### Phase 2: Settle up in WhatsApp (medium)
- Running balance with decision 1's start date
- `settle` commands, confirmation, and fixing or deleting by reply
- `split` uses the same balance, and `help` explains `settle`

**Done when:** you've checked the balance by hand, and `lunas` makes both `settle` and `split` say everyone is settled up. **This changes what `split` replies**, so tell the group first.

### Phase 3: Login and deployment (medium)
- `web` in a group and in private, and `web logout`
- `cmd/web`, systemd unit, Caddy site, `WEB_URL` secret and deploy steps
- Signed-in page with the top bar, group picker and empty tabs

**Done when:** two members can each sign in from a phone by sending `web` in the group, and an old or used link is refused.

### Phase 4: Read-only views (large)
- Calendar, Transactions with the pinned month, Balance and History
- Filters, search, sidebar, day panel and phone layout
- Personal space, using the same pages without Balance

**Done when:** a month on the web matches the bot's list, and the web balance matches `settle` in WhatsApp. Private expenses show only in their owner's Personal space, and don't change any balance.

### Phase 5: Add and edit (large)
- Quick add, full form, edit, delete, undo and drag
- Auto category
- Adding in Personal too. The form always names the space it saves to

**Done when:** you can use the web instead of WhatsApp for a full week, and another member can't change your entries even by calling the server directly.

### Phase 6: Settle up on the web (small)
- Record, edit and delete settlements, using phase 2's rules

**Done when:** a payment recorded in either place shows in the other straight away.

### Phase 7: Finish (small)
- Animations, keyboard and screen-reader checks, real iPhone and Android tests
- "How to add a group or member" steps, error and offline messages, and README updates

**Done when:** everything in the mockup works on a real phone, apart from creating groups and inviting.

## 8. Security

- Every usecase checks group membership, and ownership for changes. Non-members get "not found"
- Private expenses are only ever read with the signed-in user's ID, never one from the address or a form
- Sign-in links are never posted in a group
- Cookies are `HttpOnly`, `Secure` and `SameSite=Lax`; Go's built-in cross-origin check covers forms
- Strict content security policy, request size limits, timeouts, and rate limits on login
- Descriptions are always escaped, because they come from users and AI
- No tokens, names or descriptions in the logs
- `cmd/web` listens on localhost only and has no access to the WhatsApp session

## 9. Testing

- **Usecases:** table tests, as now. Balance gets the most: uneven amounts, 2 to 5 members, late joiners, start date, over-payment
- **Commands:** every `settle` form above, plus messages that look similar but are expenses
- **Storage:** real temporary SQLite files, including upgrading a copy of the old schema
- **Web handlers:** signed out, non-member, not the owner, and valid, for every route
- **Personal space:** another member's pages never contain your private expenses, and neither does a group's list, history or balance
- **Two programs at once:** bot and web writing to one file together
- **Browser:** the mockup's checks repeated on the real app at desktop, tablet and phone sizes

## 10. Risks

| Risk | What we do |
|---|---|
| Web shows an old debt you already paid outside the app | Start date (decision 1), hand check in phase 2 |
| Bad schema change on live data | Additive changes only, backup first, tested on a copy |
| Bot and web write at the same moment | WAL and the 5-second wait already exist; keep write transactions short, never held during a Gemini call |
| Gemini quota runs out | Past categories first, separate limit, fall back to `other` |
| Small VM runs short of memory | Measure in phase 3, before building more |
| WhatsApp may identify someone differently in a group and in private, making them look like two people | Test with both your accounts at the start of phase 3, and match the two IDs if needed |
| Lost or shared login link | Single use, 10 minutes, `web logout` |

## 11. Before phase 1

1. Answer decision 1, or confirm the recommendation.
2. Create the DNS record for the web address (needed by phase 3).
3. Check whether the VM already has a backup or disk snapshots. The repo doesn't show one.
