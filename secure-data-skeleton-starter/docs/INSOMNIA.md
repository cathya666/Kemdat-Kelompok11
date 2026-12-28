# Testing your API with Insomnia

`make check-api` tells you **whether** a rule holds. Insomnia lets you **see** the request and the answer yourself,
so you understand a FAIL line and can take screenshots for the report. Do both.

Every step below has an **expected** result taken from `docs/API_CONTRACT.md`. If your answer is different,
your code (or your setup) has a bug: the table at the end tells you where to look.

> Menu names move a little between Insomnia versions. If a button is not exactly where this guide says,
> look for the same word nearby.

---

## 0. Before you start
In a terminal, inside the project folder:
```
make up      # database
make seed    # data and the three accounts (admin, analyst, lockout_test)
make run     # the API; leave this terminal open, its log shows every request and every error
```
Keep the `SEED_PASSWORD` from your `.env` at hand: all three accounts use it.

## 1. Install Insomnia and open a local collection
1. Download Insomnia from https://insomnia.rest/download and install it.
2. You do **not** need an account. On the start screen choose the local option
   (**Scratch Pad** / "use the local Scratch Pad" / "continue without account").
   Your requests stay on your machine.
3. In the collection, create folders with **+ → New Folder**: `0 Health`, `1 Login`, `2 Release`, `3 Public`, `4 Audit`.

## 2. Create an environment (variables)
Typing the address and tokens again and again causes mistakes. Put them in variables.

1. Open the environment menu (top left, or `Ctrl+E` / `Cmd+E`) → **Manage Environments** → **Base Environment**.
2. Paste this JSON (use **your** `SEED_PASSWORD`):
   ```json
   {
     "base_url": "http://127.0.0.1:8080",
     "password": "PUT-YOUR-SEED_PASSWORD-HERE",
     "admin_token": "",
     "analyst_token": ""
   }
   ```
3. In any field, type `base_url` and choose it from the suggestion list. Insomnia shows it as a coloured tag.
   In this guide `{{base_url}}` means "insert the variable `base_url` here".

## 3. How to make one request
For every request in the steps below:
1. **+ → HTTP Request** inside the right folder, and give it the name shown in **bold**.
2. Choose the method (`GET` / `POST`) and type the URL.
3. **Body** tab → **JSON** when the step shows a body.
4. **Auth** tab → **Bearer Token** when the step says *token*. Put the variable (for example `admin_token`) in the token field.
   No token → leave Auth on **No Auth**.
5. Click **Send**. On the right you see the **status code**, the time and the body.

---

## Step A: health
**A1 Health**: `GET {{base_url}}/healthz`, no token.
Expected: **200** `{"status":"ok"}`. If Insomnia says *could not connect*, the server is not running (`make run`).

## Step B: login (task A1, A2, A3)
**B1 Login admin**: `POST {{base_url}}/api/v1/login`
```json
{ "username": "admin", "password": "{{password}}" }
```
(type `password` inside the quotes and choose the variable.)
Expected: **200** `{"token":"eyJ..."}`.

Copy the token (without the quotes) into `admin_token` in the Base Environment.
Paste it on https://jwt.io (or any JWT decoder) and look: the header says `"alg":"RS256"`, the payload has
`user_id`, `username`, `role`, `iat`, `exp`. **There is no password in it.** The token is valid for 30 minutes;
after that every request answers 401 and you log in again.

> **Optional, automatic token.** Instead of copying, set `admin_token` to a *response tag*:
> in the environment value press `Ctrl+Space` → **Response → Body Attribute** → request **B1 Login admin**,
> filter `$.token`, trigger behaviour **When Expired** (or **Always**). Insomnia then logs in for you.

**B2 Login analyst**: the same, with `"username": "analyst"`. Expected **200**. Save the token in `analyst_token`.

**B3 Wrong password**: `"username": "admin", "password": "wrong-password"`.
Expected: **401** `{"error":"invalid credentials"}`.
Send it **once only**: five wrong passwords in a row lock `admin` too. (B1 again resets the counter.)

**B4 Unknown user**: `"username": "nobody", "password": "wrong-password"`.
Expected: **401** with **exactly the same body as B3**. If B3 and B4 differ, an attacker can find out which
usernames exist.

**B5 Missing field**: body `{ "username": "admin" }`. Expected: **400**.

**B6 Lockout**: always use the account `lockout_test` for this, never `admin`.
1. Body `{ "username": "lockout_test", "password": "wrong-password" }` and click **Send five times**:
   expected **401** each time.
2. Change the password to `{{password}}` (the correct one) and **Send**: expected **429**.
   Correct password, still locked: that is the point of the rule.

> The lock lasts 15 minutes and lives in the server's memory. **Stop and start `make run` again** before
> you run `make check-api`, otherwise its lockout test fails because the account is already locked.

## Step C: release (task R1 to R5, A4, A5)
**C1 Release as admin**: `POST {{base_url}}/api/v1/release`, token `admin_token`, body `{}`.
Expected: **201** `{"release_id": ..., "report": {...}}`.
Read the report: `k_achieved`, `l_achieved`, `rows_in`, `rows_out`, `suppressed_pct`. These numbers go into
report section 3 and onto slide 6.

**C2 Higher k**: same request, body `{ "k": 10 }`.
Expected: with the default `policy.json` most groups are too small, so probably **422** with a `report`
(and nothing is saved). Try `{ "k": 6 }`, `{ "k": 7 }`, `{ "k": 5, "l": 3 }` and fill the experiment table in
the report. Want more data kept at a high k? Generalize more in `policy.json` (for example `age_band_width` 20),
restart `make run`, and send again.

**C3 Invalid k**: body `{ "k": 1 }`. Expected: **400**. Also try `{ "k": 5, "l": 6 }` (l bigger than k): **400**.

**C4 Release as analyst**: body `{}`, token `analyst_token`. Expected: **403** (valid token, wrong role).

**C5 Release without token**: Auth **No Auth**. Expected: **401** (nobody logged in).

**C6 Tampered token**: Auth **Bearer Token**, paste your admin token but change **one character in the
middle part** (between the two dots). Expected: **401**: the signature no longer matches.

**C7 alg none token**: Auth **Bearer Token**, paste this token (it claims to be admin but has no signature):
```
eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VyX2lkIjoxLCJ1c2VybmFtZSI6ImFkbWluIiwicm9sZSI6ImFkbWluIiwiZXhwIjo0MTAyNDQ0ODAwfQ.
```
Expected: **401**. If you get 201, anybody can become admin: fix `ValidateToken` (accept RS256 only).

## Step D: the public release
**D1 Public release**: `GET {{base_url}}/api/v1/public/release`, **No Auth**.
Expected: **200** with `k`, `l`, `quasi_identifiers`, `sensitive`, `report`, `rows`
(**404** if no release has been made yet: do C1 first).
Check by eye: no row has `full_name`, `phone` or `id`; ages are ranges (`30-39`); postal codes end in `*`.

## Step E: audit log (task A6, S4)
**E1 Audit logs**: `GET {{base_url}}/api/v1/audit-logs?limit=20`, token `admin_token`.
Expected: **200**, newest first. Find your own tests in it: the 401 of B3 and B4 (with the attempted username),
the 429 of B6, the 403 of C4, the 401 of C5. Check that **no password and no token** appear anywhere.

**E2 Audit logs as analyst**: token `analyst_token`. Expected: **403**.

**E3 Bad limit**: `?limit=abc`, token `admin_token`. Expected: **400**.

---

## Summary: what you should see
| Request | Expected | Proves |
|---|---|---|
| A1 Health | 200 | server and database up |
| B1, B2 Login | 200 + token | A1, A2, A3 |
| B3, B4 Wrong password / unknown user | 401, identical body | no user enumeration |
| B5 Missing field | 400 | input checking |
| B6 Lockout | 401 ×5, then 429 | lockout |
| C1 Release admin | 201 + report | R1 to R5 |
| C2 Higher k | 422 (or 201) + report | suppression limit |
| C3 Invalid k or l | 400 | input checking |
| C4 Analyst | 403 | A5 authorization |
| C5 No token, C6 tampered, C7 alg none | 401 | A3, A4 authentication |
| D1 Public release | 200, no identifiers | the public release |
| E1 Audit admin | 200, denied requests present, no secrets | A6 accounting |
| E2 Audit analyst, E3 bad limit | 403, 400 | authorization, input checking |

## When the answer is not what you expected
| You get | Most likely cause |
|---|---|
| *Could not connect* / *Couldn't resolve host* | `make run` is not running, or `base_url` is wrong (port 8080, `http` not `https`) |
| **501** | that endpoint or middleware is not written yet (`todo`) |
| **500** | an error inside your code or SQL: read the `make run` terminal |
| **401** on everything with a fresh token | `GenerateToken` / `ValidateToken` (A3), AuthN (A4), or the keys in `keys/` changed after login |
| **401** after it worked before | the token expired (30 minutes): log in again |
| **429** on `admin` | you locked admin with wrong passwords: restart `make run` |
| **404** on the public release | no release saved yet: run C1 |
| **200** / **201** where 401 or 403 is expected | a security bug: this is exactly what the lecturer's check looks for |

## Screenshots for the report
Take screenshots where the **status code and the body** are both readable:
- Lampiran A: B3 and B4 side by side, B6 (the 429), C4, C7, E1.
- Lampiran C: C1 (the report) and D1 (a part of `rows`).

## Sharing the requests with your group
Right-click the collection → **Export** gives a file your teammates can **Import**. Before you share or commit it,
empty `admin_token`, `analyst_token` and `password` in the environment: a token is a key to your admin account
for 30 minutes, and passwords never go into git.
