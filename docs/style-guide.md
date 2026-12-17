# Style guide

This guide keeps the VeriTrellis website, the HTML report and any other
material consistent. The tokens below are defined in
[`site/style.css`](https://github.com/ignaciosp82/VeriTrellis/blob/main/site/style.css),
[`cmd/vt/dashboard.css`](../cmd/vt/dashboard.css) and
[`cmd/vt/report.html`](../cmd/vt/report.html). Change them together.

## Logo

<img src="https://raw.githubusercontent.com/ignaciosp82/VeriTrellis/main/site/logo.svg" alt="VeriTrellis logo" width="96">

Two requirement nodes join a verified node: requirements traced to evidence.
The source is [`site/logo.svg`](https://github.com/ignaciosp82/VeriTrellis/blob/main/site/logo.svg).

- Use the full tile (mint mark on night blue) on light backgrounds.
- On a night-blue surface, such as the report header, the mint mark can stand
  alone without the tile.
- Keep the mark flat. Do not add gradients, outlines, shadows on the mark,
  or other colors.
- Keep clear space around the tile of at least a quarter of its width.
- Minimum size is 16 px. At that size use the PNG favicon or the SVG as is.

## Colors

| Token | Hex | Use |
| --- | --- | --- |
| Night | `#0b1437` | Logo tile, report header, terminal blocks, dark surfaces |
| Mint | `#31f9be` | Logo mark and accents on Night only. Never as text on light backgrounds |
| Teal | `#087866` | Links, primary buttons and highlighted words on light backgrounds (5.4:1 on white) |
| Ink | `#1a1745` | Body text and headings |
| Muted | `#55587a` | Secondary text |
| Surface | `#f7f7fc` | Page background |
| Panel | `#ffffff` | Cards and sections |
| Line | `#e2e1f2` | Borders and dividers |
| Code | `#ecebf8` | Inline code and state chips |
| Violet | `#6d5dfc` | Secondary accent, such as list markers. Not for body text |

Status colors stay separate from the brand palette so a state is never
mistaken for decoration.

| State | Hex |
| --- | --- |
| Passing or verified | `#1f8a4c` on the site, `#11a389` in report charts |
| Failing | `#c53030` |
| Informational | `#1769aa` |
| Pending | `#efa938` |
| Unknown or unavailable | `#6b7280` |

Text must meet WCAG AA contrast (4.5:1, or 3:1 for text of 24 px and more).

## Typography

- Use the system stack: `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`.
- Use the monospace stack for identifiers, commands and numbers in status
  cards: `ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`.
- Headings are bold with slightly tight letter spacing. Body text uses a line
  height of about 1.5.

## Components

- **Cards** are white panels with a 1 px Line border, a 12–14 px radius and a
  soft shadow. Status cards add a 3 px top border in their state color.
- **Primary buttons** are solid Teal with white text. Secondary buttons are
  white with a Line border.
- **Headers** in tools, such as the report dashboard, use Night with white
  text and a Mint underline for the active tab.
- **Eyebrows** are short uppercase monospace labels in Teal above a section
  heading.
- **Terminal blocks and trace cards** use Night with light text. Prompts and
  highlighted lines use Mint; results use the status colors.
- **Tabs** follow the WAI-ARIA tabs pattern, with a Teal underline on the
  selected tab. Without JavaScript the first panel stays readable.
- **Gradients** are limited to very soft background glows on the website.
  Do not use them on the logo, text or buttons.

## Voice

Write short, plain sentences. Lead with what VeriTrellis does with evidence,
not with claims. The website exists in English and Spanish, so keep both
versions in step when you change the copy.
