# Design Tokens — Teman Belajar

**Status:** Canonical through TASK-027.

## Implemented Experience Tokens

### Portal / Learner (Techwind runtime foundation)

| Semantic token | Light | Dark |
|---|---|---|
| `portal-primary` | `#0f766e` | `#14b8a6` |
| `portal-primary-hover` | `#115e59` | `#2dd4bf` |
| `portal-ink` | `#0f172a` | `#f8fafc` |
| `portal-copy` | `#334155` | `#cbd5e1` |
| `portal-muted` | `#475569` | `#94a3b8` |
| `portal-surface` | `#f8fafc` | `#090e17` |
| `portal-panel` | `#ffffff` | `#111a2e` |
| `portal-panel-muted` | `#f1f5f9` | `#1a263f` |
| `portal-border` | `#e2e8f0` | `#223049` |
| `portal-accent` | `#0284c7` | `#38bdf8` |

Large surface radius: `1rem` to `1.5rem`. Dark surfaces follow the Techwind
`slate-900`/`slate-800` hierarchy; they must not use Cuba card variables.

White-text action backgrounds remain `#0f766e` in both themes (5.47:1),
including compatibility aliases for `bg-primary` and `bg-teal-500/600`.
The brighter dark primary token is suitable for emphasis/focus on dark surfaces.
Muted light text is `#475569` to remain readable on inset/card backgrounds.

### Admin / Backoffice (Cuba runtime foundation)

| Semantic token | Light | Dark |
|---|---|---|
| `admin-primary` (action surface) | `#38bdf8` | `#38bdf8` |
| `admin-primary-hover` | `#0ea5e9` | `#0ea5e9` |
| `admin-on-primary` | `#082f49` | `#082f49` |
| `admin-accent-text` | `#0369a1` | `#7dd3fc` |
| `admin-accent-border` | `#0284c7` | `#38bdf8` |
| `admin-focus` | `#0284c7` | `#38bdf8` |
| `admin-warning` | `#eab308` | `#fde047` |
| `admin-ink` | `#1e293b` | `#f1f5f9` |
| `admin-copy` | `#475569` | `#cbd5e1` |
| `admin-muted` | `#475569` | `#a8a9ad` |
| `admin-surface` | `#f5f7fb` | `#1d1e26` |
| `admin-panel` | `#ffffff` | `#262932` |
| `admin-panel-muted` | `#f8fafc` | `#323846` |
| `admin-border` | `#e2e8f0` | `#374558` |
| `admin-field` | `#ffffff` | `#323846` |
| `admin-field-readonly` | `#f8fafc` | `#1f2533` |
| `admin-field-disabled` | `#f1f5f9` | `#20242d` |
| `admin-field-disabled-text` | `#94a3b8` | `#7d8594` |
| `admin-sidebar` | `#ffffff` | `#171921` |

Large surface radius: `1rem`. Cuba surface hierarchy is adapted from its
`dark-only` variables. **Both themes use the non-negotiable bright sky/light-blue
action family.** Light mode uses a darker sky accent text and opaque sky focus
border to preserve contrast on white. Dark blue `admin-on-primary` text keeps
the bright button surface accessible. Orange and amber are prohibited across
all application-controlled Cuba Admin UI; warning uses semantic yellow. Vendor
violet is not an alternative action/accent palette. The exhaustive rule is in
`ADMIN-UI-VISUAL-CONTRACT.md`.

Portal and Admin deliberately use separate presentation tokens. Semantic success,
warning, danger, focus, disabled, and neutral meanings stay consistent.

## Token Families

### Brand
- `brand-primary`
- `brand-secondary`
- `brand-accent`
- `brand-surface`
- `brand-on-primary`

### Semantic
- `success`
- `warning`
- `danger`
- `info`
- `neutral`

### Typography
- display
- heading
- body
- caption
- mono

### Spacing
Gunakan skala konsisten yang compatible dengan Tailwind.

### Shape
- radius-small
- radius-medium
- radius-large
- radius-pill

### Elevation
- surface
- raised
- overlay

### Motion
- fast
- standard
- slow
- reduced-motion-safe

## Governance

1. Jangan membawa seluruh token vendor mentah ke product layer.
2. Petakan token Techwind/Cuba ke semantic token Teman Belajar.
3. Portal dan Admin boleh memiliki presentation token berbeda.
4. Semantic meaning harus konsisten lintas aplikasi.
5. Contrast harus memenuhi target accessibility.
6. Do not hard-code a new neutral page/card/text color when an application
   semantic token already represents it.
7. Status colors may retain semantic hue, but dark mode must use tinted surfaces
   and readable foregrounds rather than light-theme pastel values.
8. Any token change must be checked in both themes and both responsive breakpoints.
9. Admin text fields, textareas, and selects use `.admin-input`; file inputs,
   checkboxes, and choice cards use their dedicated `admin-*` primitives.
10. Never attach `!bg-*`, `!text-*`, or `!border-*` color utilities to
    `.admin-input`. Forced colors bypass Cuba semantic tokens and can make text,
    placeholders, autofill, or native control states illegible in one theme.
11. Cuba Admin light and dark modes must keep the fixed bright-light-blue
    contract above and the no-orange rule in `ADMIN-UI-VISUAL-CONTRACT.md`.
    Any exception requires explicit human approval plus simultaneous canonical
    documentation and automated-contract updates.
