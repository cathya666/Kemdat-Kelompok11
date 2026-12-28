#!/usr/bin/env python3
"""Checks the API of YOUR running server against docs/API_CONTRACT.md.  Run with:  make check-api

Start the server first (make run in another terminal, after make up and make seed).
Every FAIL line says what to fix. Passing this check is necessary, not sufficient.
Standard library only. Note: it locks the account 'lockout_test' (that is the point); restart the server to unlock it.
"""
import base64, json, os, sys, urllib.error, urllib.request

FAILS = 0


def env():
    e = dict(os.environ)
    if os.path.exists(".env"):
        for line in open(".env"):
            line = line.strip()
            if line and not line.startswith("#") and "=" in line:
                k, v = line.split("=", 1)
                e.setdefault(k.strip(), v.strip())
    return e


def call(method, url, token=None, body=None, raw_auth=None):
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(url, data=data, method=method)
    if body is not None:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    if raw_auth:
        req.add_header("Authorization", raw_auth)
    try:
        with urllib.request.urlopen(req, timeout=30) as r:
            return r.status, r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")
    except Exception as e:
        return 0, str(e)


def load(text):
    try:
        return json.loads(text)
    except Exception:
        return None


def b64u(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()


def part(s):
    try:
        return json.loads(base64.urlsafe_b64decode(s + "=" * (-len(s) % 4)))
    except Exception:
        return None


def check(ok, what, hint=""):
    global FAILS
    print(("PASS  " if ok else "FAIL  ") + what + ("" if ok or not hint else "   -> " + hint))
    if not ok:
        FAILS += 1
    return ok


def main():
    e = env()
    base = "http://" + e.get("APP_ADDR", "127.0.0.1:8080")
    api = base + "/api/v1"
    pw = e.get("SEED_PASSWORD", "password123")
    secrets = [pw]

    s, _ = call("GET", base + "/healthz")
    if not check(s == 200, "the server answers /healthz", f"status {s}: is `make run` running, and `make up`?"):
        sys.exit(1)

    def login(user, p=pw):
        st, tx = call("POST", api + "/login", body={"username": user, "password": p})
        d = load(tx)
        return st, tx, d.get("token") if isinstance(d, dict) else None

    st, _, admin = login("admin")
    _, _, analyst = login("analyst")
    secrets += [t for t in (admin, analyst) if t]
    ok = st == 200 and bool(admin) and len(admin.split(".")) == 3
    if ok:
        h, p = part(admin.split(".")[0]), part(admin.split(".")[1])
        ok = bool(h) and h.get("alg") == "RS256" and bool(p) and "exp" in p and p.get("role") == "admin"
    check(ok, "login returns a JWT with alg RS256, exp and role", f"status {st}; did you run make seed with your HashPassword?")

    s1, t1 = call("POST", api + "/login", body={"username": "analyst", "password": "wrong-password-1"})
    s2, t2 = call("POST", api + "/login", body={"username": "ghost_user", "password": "wrong-password-1"})
    check(s1 == 401 and s2 == 401 and t1 == t2, "wrong password and unknown user give the same 401", f"{s1} / {s2}, same body: {t1 == t2}")
    s, _ = call("POST", api + "/login", body={"username": "' OR '1'='1' --", "password": "x"})
    check(s == 401, "an SQL injection attempt in the username is just a failed login (401)", f"status {s}")

    forged = b64u(b'{"alg":"RS256","typ":"JWT"}') + "." + b64u(json.dumps({"user_id": 1, "username": "admin", "role": "admin", "iat": 1700000000, "exp": 4102444800}).encode()) + "." + b64u(bytes(range(256)))
    none_tok = b64u(b'{"alg":"none","typ":"JWT"}') + "." + b64u(json.dumps({"user_id": 1, "username": "admin", "role": "admin", "exp": 4102444800}).encode()) + "."
    codes = [call("GET", api + "/audit-logs")[0], call("GET", api + "/audit-logs", raw_auth="Bearer abc.def")[0],
             call("GET", api + "/audit-logs", token=forged)[0], call("GET", api + "/audit-logs", token=none_tok)[0]]
    check(codes == [401] * 4, "no token, malformed, forged and alg=none tokens are all refused (401)", f"got {codes}")

    s1, _ = call("POST", api + "/release", token=analyst, body={})
    s2, _ = call("GET", api + "/audit-logs", token=analyst)
    s3, _ = call("POST", api + "/release", body={})
    check(s1 == 403 and s2 == 403 and s3 == 401, "analyst gets 403 on /release and /audit-logs, no token gets 401", f"{s1}/{s2}/{s3}")

    s, tx = call("POST", api + "/release", token=admin, body={})
    check(s == 201, "admin creates a release (201)", f"status {s}: {tx[:150]}")
    s, tx = call("GET", api + "/public/release")
    d = load(tx) if s == 200 else None
    shape = isinstance(d, dict) and all(k in d for k in ("k", "l", "quasi_identifiers", "sensitive", "rows")) and isinstance(d.get("rows"), list)
    check(shape, "the public release has k, l, quasi_identifiers, sensitive and rows", f"status {s}")
    rows, qi, sens = (d["rows"], d["quasi_identifiers"], d["sensitive"]) if shape else ([], [], "")
    allowed = set(qi) | {sens}
    clean = bool(rows) and all(isinstance(r, dict) and set(r) <= allowed for r in rows) and not any(w in tx for w in ('"full_name"', '"phone"', '"id"'))
    check(clean, "published rows contain no name, phone or id", "")
    g = {}
    if clean:
        for r in rows:
            g.setdefault(tuple(r.get(c) for c in qi), []).append(r.get(sens))
    kmin = min((len(v) for v in g.values()), default=0)
    lmin = min((len(set(v)) for v in g.values()), default=0)
    check(bool(g) and kmin >= 5 and d.get("k", 0) >= 5, "every group has at least 5 rows (k-anonymity)", f"smallest group has {kmin}")
    check(bool(g) and lmin >= 2 and d.get("l", 0) >= 2, "every group has at least 2 different conditions (l-diversity)", f"fewest is {lmin}")
    kept = len(rows) / 612
    check(kept >= 0.6, "at least 60% of the rows are published (utility)", f"{kept:.0%} published: lower k/l or generalize more in policy.json")
    s, _ = call("POST", api + "/release", token=admin, body={"k": 1})
    check(s == 400, "k=1 is refused (400)", f"status {s}")

    codes = [call("POST", api + "/login", body={"username": "lockout_test", "password": "wrong-%d" % i})[0] for i in range(5)]
    s6, _ = call("POST", api + "/login", body={"username": "lockout_test", "password": pw})
    check(codes == [401] * 5 and s6 == 429, "lockout: 5 failures, then 429 even with the right password", f"{codes} then {s6}")

    st, tx = call("GET", api + "/audit-logs?limit=500", token=admin)
    logs = load(tx) if st == 200 else None
    logs = logs if isinstance(logs, list) else []
    need = ("timestamp", "username", "method", "path", "status_code", "ip_address")
    has = lambda suffix, code, user=None: any(str(x.get("path", "")).endswith(suffix) and x.get("status_code") == code and (user is None or x.get("username") == user) for x in logs)
    check(bool(logs) and all(all(k in x for k in need) for x in logs[:20]), "the audit log has the agreed fields", f"status {st}; need {need}")
    check(has("/login", 200, "admin") and has("/login", 401) and has("/login", 429, "lockout_test"), "logins (success, failure, lockout) are recorded", "")
    check(has("/release", 403, "analyst") and has("/release", 401) and has("/release", 201, "admin"), "denied requests and the release are recorded", "")
    check(bool(logs) and not any(sec and sec in tx for sec in secrets), "no password or token is stored in the log", "")

    print()
    print("All API checks passed." if FAILS == 0 else f"{FAILS} check(s) failed.")
    sys.exit(1 if FAILS else 0)


if __name__ == "__main__":
    main()
