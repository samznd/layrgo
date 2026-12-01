# Verification template

Copy into `specs/features/<id>/verification.md`.

````markdown
# Verification: <Feature name>

Spec: [spec.md](spec.md) · Verified on <date> at commit <short hash>

<!-- Guided mode only: the plain summary goes here, see guided-summary.md -->

## Result

<n> of <total> criteria passed · <n> failed · <n> not verified

Gates: spec approved <date> · plan approved <date or "light track">
<!-- If a gate date is missing, say so here as a blocker. -->

## Checks

| Command | Result |
|---|---|
| `<build command>` | passed |
| `<test command>` | failed: 1 test (see AC-3) |

## Acceptance criteria

### AC-1 — passed

<criterion text>

Evidence: `TestOrderHistoryNewestFirst` passed (`<test command> -run ...`).

### AC-3 — failed

<criterion text>

Evidence:

```
<the failing output, copied>
```

### AC-4 — not verified

<criterion text>

Reason: <why it couldn't be checked, and how a person can check it>.

## Deviations from spec and plan

- None. — or one line each: what, where, and whether it blocks.
````
