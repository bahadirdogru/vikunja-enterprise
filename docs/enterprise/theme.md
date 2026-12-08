# Enterprise theme

Design document for the fork's own visual theme. It turns the [calm interface](../../DESIGN.md#calm-interface) (rules about *where* colour and weight go) into a theme with its own palette, type and surfaces (*which* colours and *what* they look like), so vikunja-enterprise looks like one product and not like upstream Vikunja with a quieter coat.

The work goes in steps. Each step is recorded here with what was compared, what was decided and how it was checked.

| Step | Content | Status |
|---|---|---|
| 1 | Reference: monday.com, Notion and Trello, palettes and approaches, from their own sources | Done |
| 2 | Palette: neutrals, brand, signal and data colours for light and dark | Done |
| 3 | Type, spacing, radius, elevation | Done |
| 4 | Mechanism: `calm_ui` becomes a theme choice, tokens in the existing layer | Done |
| 5 | Components and screens on the new tokens | Done |
| 6 | Verification (unit, bundle, screenshots, contrast) and rollout | Verified; rollout waits for approval |

The result, in light and dark mode (local build with demo data):

![The overview in the enterprise theme, light mode](../assets/screenshots/overview-light.webp)

![The overview in the enterprise theme, dark mode](../assets/screenshots/overview-dark.webp)

## 1. Reference

### Sources

| Product | Source | Status |
|---|---|---|
| monday.com | `monday-ui-style` 0.26.2 (npm), the token stylesheet of monday's design system Vibe; light theme from the `:root, .light-app-theme, .default-app-theme` block of `dist/index.css` | Official package |
| Trello | `@atlaskit/tokens` 20.15.0 (npm), `atlassian-light` theme; Trello uses the Atlassian Design System tokens (Atlassian, [Using Atlassian design tokens](https://developer.atlassian.com/cloud/trello/power-ups/color-theme-compliance/using-atlassian-design-tokens)) | Official package |
| Notion | No published tokens. Values from widely used third-party references ([Matthias Frank](https://matthiasfrank.de/en/notion-colors/), [Thomas Frank's colour reference](https://thomasfrank.notion.site/Color-Reference-0877519165f34930ad1fe53071e54155)); they differ by a few values from each other and from the current app | To be verified |

Packages were read on 2026-12-08. Values below are the light theme unless stated.

### Palettes

**Text and surfaces**

| Role | monday.com | Trello (Atlassian) | Notion |
|---|---|---|---|
| Text | `#323338` | `#292A2E` | `#37352F` (warm) |
| Secondary text | `#676879` | `#505258` (subtle), `#6B6E76` (subtlest) | `#9B9A97` (gray) |
| Page | `#FFFFFF` | `#FFFFFF` (surface) | `#FFFFFF` |
| Sunken / app background | `#F6F7FB` (cool) | `#F8F8F8` (sunken) | `#F7F6F3` (sidebar, to be verified) |
| Border | `#D0D4E4` (layout), `#C3C6D4` (ui) | `#0B120E24` (14 % black, alpha) | `#E9E9E7` (to be verified) |

**Brand and interaction**

| Role | monday.com | Trello (Atlassian) | Notion |
|---|---|---|---|
| Primary | `#0073EA` | `#1868DB` (brand bold, link) | Black text on white; blue `#2383E2` only for links and selection (to be verified) |
| Primary hover | `#0060B9` | — | — |

**Status (signal) colours**

| Meaning | monday.com | Trello (Atlassian) | Notion |
|---|---|---|---|
| Success / done | `#00854D` (positive), status "Done" `#00C875` | `#4C6B1F` text, `#5B7F24` bold | Green text `#0F7B6C` |
| Warning | `#FFCB00` | `#9E4C00` text, `#FBC828` bold | Yellow text `#DFAB01` |
| Danger / stuck | `#D83A52` (negative), status "Stuck" `#DF2F4A` | `#AE2E24` text, `#C9372C` bold | Red text `#E03E3E` |
| Working / in progress | status "Working on it" `#FDAB3D` | — | Orange text `#D9730D` |

**Data colours (labels, tags, options)**

| Product | Approach |
|---|---|
| monday.com | Saturated, filled status cells: the colour *is* the value ("Done" green, "Working on it" orange, "Stuck" red, plus a large named palette: `#9D50DD` purple, `#579BFC` bright blue, `#FFCB00` egg yolk, …) |
| Trello | Labels from Atlassian accent tokens in *subtler* tints with dark text: blue `#CFE1FD`, green `#BAF3DB`, red `#FFD5D2`, yellow `#F5E989`, purple `#EED7FC`, orange `#FCE4A6`, gray `#DDDEE1`; 30 label colours since the palette was expanded for colour-blind accessibility, and a colour-blind mode ([Atlassian blog](https://www.atlassian.com/blog/trello/20-new-trello-label-colors)) |
| Notion | Pairs of a muted text colour and a pale background per colour (gray `#9B9A97`/`#EBECED`, brown `#64473A`/`#E9E5E3`, orange `#D9730D`/`#FAEBDD`, yellow `#DFAB01`/`#FBF3DB`, red `#E03E3E`/`#FBE4E4`, …); the default is no colour |

**Type and shape**

| | monday.com | Trello (Atlassian) | Notion |
|---|---|---|---|
| Typeface | Figtree (then Roboto, Noto per script) | Atlassian Sans, then the system UI stack | System UI stack (to be verified) |
| Radius | 4 px small, 8 px medium | Tokenised (shape theme) | Small, about 3–4 px (to be verified) |

### Approaches

- **monday.com: colour as data.** Status columns are filled cells in saturated colours and the board is read by scanning colour. It works because the colours are a small, fixed status vocabulary set by the team. The chrome around it (sidebar, headers) is grey on a cool `#F6F7FB` background with one blue for actions.
- **Trello: cards on a canvas.** The board background is the user's choice (photo or colour); cards are white, raised surfaces; labels are pale tints with dark text after the accessibility change, with a colour-blind mode. Semantic colours come from a token system with explicit emphasis levels (subtlest → boldest), each with light and dark values.
- **Notion: document first.** Black text on white, warm greys, very little chrome. Colour is opt-in per block or tag, always as a pale background with muted text; the default is no colour.

### What the enterprise theme takes from each

| Decision | From | Why |
|---|---|---|
| Neutral chrome on a slightly cool app background, white working surfaces | monday.com, Trello | Separates navigation from work without shadows |
| Labels and options as pale tints with dark text (or the calm dot), never saturated fills | Trello, Notion | Readable, accessible, many colours without noise |
| Saturated colour only for a small, fixed status vocabulary (overdue, today, done, failed) | monday.com, applied narrowly | The calm rule: colour means something |
| Every colour as a token with a light and a dark value and an emphasis level | Atlassian (Trello) | Dark mode and contrast by construction |
| Default is no colour | Notion | Normal is invisible |
| One brand blue for interaction | all three | Predictable affordance |

Steps 2–6 turn this into tokens and rules.

## 2. Palette

All values are tokens with a light and a dark value (the Atlassian model). Neutrals are slightly cool, like monday.com's `#F6F7FB` and Atlassian's greys, so the app background reads as "not paper" and the white working surfaces stand out without shadows. There is one brand blue, between monday.com's `#0073EA` and Atlassian's `#1868DB` in hue, a little darker so white text on it passes AA.

### Tokens

| Token | Light | Dark | Use |
|---|---|---|---|
| `--ent-bg` | `#F6F7F9` | `#14161A` | App background, sidebar |
| `--ent-surface` | `#FFFFFF` | `#1C1F25` | Cards, lists, panels, dialogs |
| `--ent-sunken` | `#EFF1F4` | `#101215` | Inputs at rest, table header, code |
| `--ent-chip` | `#EEF0F3` | `#262A31` | Neutral chips (status, counts) |
| `--ent-border` | `#E1E4EA` | `#2B3039` | Hairlines between rows and around surfaces |
| `--ent-border-strong` | `#C5CBD5` | `#3A404B` | Input borders, focus-free separators |
| `--ent-text` | `#1F2329` | `#E7E9ED` | Titles, body text |
| `--ent-text-secondary` | `#5A6170` | `#AAB0BC` | Meta: project, date, counts, labels of fields |
| `--ent-text-tertiary` | `#666D7B` | `#8F96A3` | Placeholders, secondary icons |
| `--ent-brand` | `#1F63D6` | `#5B95F5` | Links, primary button, selection, focus ring |
| `--ent-brand-hover` | `#1A54B6` | `#7AA8F7` | Hover of the above |
| `--ent-on-brand` | `#FFFFFF` | `#0B1220` | Text on a brand fill |
| `--ent-danger` | `#C2352B` | `#F2766B` | Overdue, do now, failure |
| `--ent-warning` | `#A35200` | `#F0A64A` | Due today, urgent |
| `--ent-success` | `#1E7148` | `#5BC68D` | Done (as a mark, never a fill) |

The calm tokens map onto these: `--calm-text` → `--ent-text`, `--calm-meta` → `--ent-text-secondary`, `--calm-faint` → `--ent-text-tertiary`, `--calm-line` → `--ent-border`, `--calm-chip` → `--ent-chip`, `--calm-danger` → `--ent-danger`, `--calm-warning` → `--ent-warning`.

### Data colours

Labels, project colours, custom field options and workflow statuses keep the colour the user chose. The theme decides how it is shown:

- **Chip:** a tint of the data colour, 16 % over the surface (`color-mix(in srgb, <colour> 16%, var(--ent-surface))`), with `--ent-text`. This is Trello's "subtler" accent and Notion's pale background, computed from any colour instead of a fixed list, so user colours keep working.
- **Mark:** an 8 px dot or a 3 px edge in the full colour, where a tint would be too much (rows, kanban card edge, sidebar).
- Never a saturated fill behind text. monday.com's filled status cells are the exception the theme does not take: they work for a small fixed vocabulary, and Vikunja's labels are open-ended.

### Contrast

WCAG 2 contrast ratios, computed from the values above. Text needs 4.5:1 (AA, normal size).

| Pair | Light | Dark |
|---|---|---|
| Text on surface / background / chip | 15.78 / 14.72 / 13.82 | 13.58 / 14.90 / 11.85 |
| Secondary text on surface / background / chip | 6.22 / 5.80 / 5.44 | 7.58 / 8.32 / 6.62 |
| Tertiary text on surface / background / chip | 5.20 / 4.85 / 4.55 | 5.55 / 6.09 / 4.84 |
| Brand on surface | 5.51 | 5.55 |
| On-brand text on brand | 5.51 (white) | 6.30 (`#0B1220`) |
| Danger / warning / success on surface | 5.47 / 5.58 / 5.98 | 5.96 / 8.06 / 7.79 |
| Text on a 16 % label tint (6 sample colours: red, blue, orange, green, purple, yellow) | 12.37–14.67 | 9.27–12.09 |

First candidates failed twice and were changed: tertiary text `#6E7584` was 4.05 on the chip (now `#666D7B`, 4.55), and white on the dark-mode brand was 2.97 (the dark theme puts `#0B1220` on brand, 6.30).

## 3. Type, spacing, radius, elevation

### Comparison

| | monday.com | Trello (Atlassian) | Notion | Vikunja today |
|---|---|---|---|---|
| Typeface | Figtree, shipped | Atlassian Sans, shipped; system UI fallback | System UI (to be verified) | Quicksand for headings, navigation and buttons; Open Sans for text |
| Radius | 4 px small, 8 px medium (`monday-ui-style`) | Tokenised in a shape theme | Small (to be verified) | `$radius` for buttons and cards; mixed in fork screens |
| Elevation | Flat chrome, cards with a light border | `surface` / `surface-raised` / `surface-overlay` with matching shadow tokens | Flat; shadow only on menus and dialogs | `--shadow-xs` … `--shadow-lg` on cards and buttons |

### Decisions

**Typeface.** Open Sans for everything, with the system UI stack as fallback: `"Open Sans", ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`. It already ships as a variable font (`OpenSans[wght]`, weights 400–700, Turkish and the other Latin, Greek and Cyrillic glyphs), so the theme adds no asset and no request. A display face (Quicksand, or Figtree as in monday.com) is not used: every reference uses one family and builds hierarchy with size and weight.

**Type scale.** Five sizes, three weights.

| Token | Size / line height | Weight | Use |
|---|---|---|---|
| `--ent-text-xs` | 12 / 16 px | 500 | Chips, counts, badges |
| `--ent-text-sm` | 13 / 18 px | 400 | Meta: project, date, field labels, table headers |
| `--ent-text-md` | 14 / 20 px | 400; 500 for task titles | Body, rows, cards, inputs, buttons (600) |
| `--ent-text-lg` | 16 / 24 px | 600 | Section headings, card titles in dialogs |
| `--ent-text-xl` | 20 / 28 px | 600 | Page titles; the task title in the task detail is 24 / 32 |

Upper case is not used for any text, including buttons, table headers and badges.

**Spacing.** A 4 px grid: `--ent-space-1` 4 px, `-2` 8, `-3` 12, `-4` 16, `-6` 24, `-8` 32. Rows are 36–40 px high (8–10 px vertical padding with a 20 px line), like the dense lists of Trello and Linear; cards and panels use 12–16 px padding.

**Radius.** monday.com's two steps: `--ent-radius-sm` 4 px (chips, inputs, small buttons), `--ent-radius-md` 8 px (cards, panels, dialogs, buttons). Pills (999 px) only for chips and avatars.

**Elevation.** Three levels, as in Atlassian:

| Level | Light | Dark | Use |
|---|---|---|---|
| Flat | `0 0 0 1px var(--ent-border)` | same | Cards, lists, panels, kanban cards at rest |
| Raised | flat + `0 1px 2px rgb(16 24 40 / 6%)` | flat + `0 1px 2px rgb(0 0 0 / 40%)` | Kanban card while dragged or hovered |
| Overlay | `0 8px 24px rgb(16 24 40 / 14%)` + hairline | `0 8px 24px rgb(0 0 0 / 50%)` + hairline | Dropdowns, popups, dialogs, bottom sheets |

Upstream's `--shadow-xs` … `--shadow-lg` on cards and buttons are replaced by "flat" under the theme; buttons have no shadow.

## 4. Mechanism

**Setting.** The calm checkbox becomes a choice, *Interface theme*, in Settings > General > Appearance, stored as `frontend_settings.ui_theme`:

| Value | Classes on `<html>` | Result |
|---|---|---|
| `enterprise` (default) | `calm theme-enterprise` | Calm rules + enterprise palette, type and surfaces |
| `calm` | `calm` | Calm rules on upstream's palette (what was live before the theme) |
| `upstream` | — | Upstream Vikunja |

A user who had turned the calm interface off (`calm_ui: false`) and has not chosen a theme gets `upstream`, so nobody's choice is lost. Unknown values fall back the same way. The rule is one pure function, `resolveUiTheme` in `helpers/calm/uiTheme.ts`, with unit tests.

**Tokens.** `frontend/src/styles/enterprise/` holds the `--ent-*` tokens of § 2–3 under `html.theme-enterprise` (light) and `html.theme-enterprise.dark`. It is imported from the calm layer's index, so the theme adds **no line to an upstream file** beyond what the calm layer already has. Three kinds of mapping:

- Upstream colours that are built from parts (`--primary-h/-s/-l`, `--danger-…`, `--success-…`) get the parts of the enterprise values, so every use of `--primary`, `--danger` and `--success` follows; `--warning-dark`, `--site-background`, `--text` and `--text-light` are set directly.
- The calm tokens (`--calm-text`, `--calm-meta`, …) point at the enterprise tokens, so every calm rule takes the enterprise palette without being repeated.
- `Button.vue` fixes its text colour to white on the button itself; the theme sets it to `--ent-on-brand` on `.button`, which is dark on the light dark-mode brand (contrast 6.30, § 2).

**Upstream files touched by this step:** `helpers/userSettings.ts` (the `ui_theme` type, one line) and `views/user/settings/GeneralSettingsForm.vue` (the checkbox becomes a select; its logic lives in the fork composable `useUiThemeSetting`, so the form gets one import and one call), and the `calm` string becomes `theme` and `themes` in both languages. Everything else is in fork-owned files.

**Checked:** `resolveUiTheme` and `themeClasses` unit tests (with the existing calm helpers, 16 tests); the settings, helper, chart and task view suites (99 files, 1676 tests); `vue-tsc`, ESLint, Stylelint.

## 5. Components

`frontend/src/styles/enterprise/_components.scss`, under `html.theme-enterprise`. The calm rules still decide *where* colour and weight go; these rules decide how it looks.

| Component | Calm | Enterprise | Taken from |
|---|---|---|---|
| Label | Grey chip, colour dot | 16 % tint of the label colour, dark text, 4 px radius | Trello's subtler accents, Notion's pale backgrounds |
| Workflow status | Grey chip, tinted icon | 16 % tint of the status colour, icon in full colour | Atlassian subtle lozenge |
| Cards, lists, kanban cards, overview sections | Hairline, 8 px | White surface, flat hairline; kanban card raised on hover and drag | Atlassian surface / raised |
| Dropdowns, popups | Upstream shadow | Overlay shadow, 8 px radius | Atlassian overlay |
| Inputs | Upstream | Strong border at rest, 4 px radius, brand ring (20 %) on focus; inputs that upstream shows as text (`.title`) are left alone | monday.com, Atlassian |
| Table header | Grey text | Grey text on the sunken surface | Atlassian table |
| Sidebar, active item | Upstream blue text | Chip background, brand text | monday.com, Linear |
| Type | Open Sans for headings | Open Sans everywhere, including buttons and inputs | all three use one family |

Everything that was calm stays calm: two signal colours, priorities below urgent hidden, sections on the overview, the approvals line, the chart ramp.

**Checked** with the production bundle against a local instance (fork image, SQLite, seeded data), Playwright and Chromium, in the enterprise theme at 1440 px, in dark mode and at 390 px, and in the calm and upstream themes at 1440 px: overview, upcoming, list, gantt, table, kanban, task detail, approvals, projects, labels, settings, dashboard; no page errors. One defect was found and fixed: the input rule drew a border around kanban bucket names, which upstream renders as text in an input (`.title.input`).

## 6. Verification

- **Unit tests:** the whole frontend suite passes (`vitest run --dir ./src`: 330 files, 4381 tests), including `resolveUiTheme` / `themeClasses`, the calm helpers and the settings form. `vue-tsc` reports no error; ESLint and Stylelint pass on the changed files.
- **Bundle:** `vite build` served against a local fork instance (SQLite, seeded with overdue, today, upcoming and undated tasks, labels, a coloured task, a pending approval from a second user, a dashboard). Playwright with Chromium captured the twelve screens in the enterprise theme (1440 px, dark mode, 390 px) and in the calm and upstream themes (1440 px), with no page errors; `<html>` carries `calm theme-enterprise`, `calm` or nothing as expected.
- **Contrast, measured on the rendered page** (computed text colour against the nearest opaque background), enterprise theme:

| Element | Light | Dark |
|---|---|---|
| Task title | 15.78 | 13.58 |
| Project name, date (meta) | 6.22, 5.47 | 7.58, 5.96 |
| Overdue date, "do now" | 5.47 | 5.96 |
| Due today, "urgent" | 5.58 | 6.78 |
| Label text on its tint | 12.79 | 11.53 |
| Section count | 4.51 | 7.13 |
| Approvals line | 17.74 | 16.98 |
| Sidebar active item | 4.82 | 4.84 |

All pass AA (4.5:1). The lowest, section counts and the active sidebar item, are at the margin and are the first place to adjust if the brand or neutrals change.

- **Right to left:** the overview and a kanban board in Hebrew in the enterprise theme: layout mirrored, the approvals line accent and the kanban card colour edge on the right, label tints unchanged; no page errors.
- **Not verified:** a production deployment (waits for approval).

## Upstream compatibility

Checked on 2026-12-08 against `upstream/main` (`4aed8d1d8`), 174 commits ahead of the fork's last sync.

**Merge probe.** A trial merge of `upstream/main` into this branch (not committed) conflicts in four files: `client/generated/index.ts`, `client/generated/sdk.gen.ts`, `pkg/models/task_search.go`, `pkg/yaegi_symbols/vikunja_models.go`. The same four conflict when the fork's `main` *before* the calm work (`2b9ff771e`) is merged: they come from the fork's existing modules, not from the calm interface or the theme. Of the upstream files the calm and enterprise work touch, upstream changed only `i18n/lang/en.json` since the last sync, and it merged without conflict.

**Footprint** in upstream-owned files, calm interface and enterprise theme together, measured from `2b9ff771e`:

| | Added | Changed |
|---|---|---|
| Code in 10 upstream files | 36 | 2 |
| `en.json`, `tr-TR.json` | 17 each | 0 |
| Fork-owned files (styles, components, helpers, composables, tests) | about 1 200 | — |

| Upstream file | Lines | What |
|---|---|---|
| `views/tasks/ShowTasks.vue` | +10 −1 | `CalmTaskSections` before the upstream list (`v-else-if`) |
| `views/user/settings/GeneralSettingsForm.vue` | +11 | the theme select (9 template lines), import, one call |
| `components/tasks/partials/KanbanCard.vue` | +3 −1 | `data-due-today`, `--task-color`, import |
| `helpers/userSettings.ts` | +3 | `calm_ui`, `ui_theme`, default |
| `App.vue`, `views/Home.vue`, `SingleTaskInProject.vue` | +2 each | import and one call or attribute |
| `PriorityLabel.vue`, `useLabelStyles.ts`, `styles/global.scss` | +1 each | `data-priority`, `--label-color`, `@import "calm"` |

**Contract test.** `helpers/calm/upstreamContract.test.ts` lists every class, attribute and custom property in upstream files that the calm and enterprise styles depend on (20 files: `single-task`, `data-is-overdue`, `priority-label`, `--primary-h`, `button--mark-done`, …). After an upstream merge, a renamed hook fails the test with the file and the hook, instead of an element silently falling back to upstream's look. It was shown to fail when `useCalmUi()` is removed from `App.vue`.

