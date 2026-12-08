# Enterprise theme

Design document for the fork's own visual theme. It turns the [calm interface](../../DESIGN.md#calm-interface) (rules about *where* colour and weight go) into a theme with its own palette, type and surfaces (*which* colours and *what* they look like), so vikunja-enterprise looks like one product and not like upstream Vikunja with a quieter coat.

The work goes in steps. Each step is recorded here with what was compared, what was decided and how it was checked.

| Step | Content | Status |
|---|---|---|
| 1 | Reference: monday.com, Notion and Trello, palettes and approaches, from their own sources | Done |
| 2 | Palette: neutrals, brand, signal and data colours for light and dark | Open |
| 3 | Type, spacing, radius, elevation | Open |
| 4 | Mechanism: `calm_ui` becomes a theme choice, tokens in the existing layer | Open |
| 5 | Components and screens on the new tokens | Open |
| 6 | Verification (unit, bundle, screenshots, contrast) and rollout | Open |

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
