# CSS Approach

## Strategy

Plain CSS with custom properties (design tokens). No framework — keeps dependencies minimal and the bundle small (26.85 kB, 5.33 kB gzipped).

Icons via **lucide-react** (SVG components, tree-shakeable).

## Design Tokens

All colors, spacing, radii, shadows, and typography defined as `:root` custom properties in `App.css`.

### Palette (from eneba.com reference screenshots)

| Token | Value | Usage |
|-------|-------|-------|
| `--bg-page` | `#4618ac` | Page + top header background |
| `--bg-nav` | `#341281` | Category nav bar under the header |
| `--bg-raised` | `#5825cc` | Filter sidebar panels, featured-offer panel |
| `--bg-panel` | `#351183` | Cart / summary / payment panels |
| `--bg-row` | `#2f0f73` | Cart item rows |
| `--bg-card` | `#1f0a4d` | Product card body |
| `--bg-band` | `#311178` | Alternate darker homepage section band |
| `--accent` | `#fad318` | Primary buttons (dark text on it), links |
| `--text-primary` | `#ffffff` | Body text, headings |
| `--text-secondary` | `rgba(255,255,255,0.70)` | Secondary text |
| `--text-muted` | `rgba(255,255,255,0.50)` | Muted labels |
| `--region-ok` | `#23c299` | Region label (Global / Europe) |
| `--region-warn` | `#e76a8c` | Restricted region label |
| `--success` | `#23c299` | Success states |

### Font

**Inter** (geometric sans-serif, SIL Open Font License). Self-hosted via `@font-face` in `App.css` loading `inter-var.woff2` from `/assets/`. Closest open-licensed match to eneba.com's geometric sans-serif.

## Conventions

- **BEM-like naming**: `.product-card`, `.product-card-image`, `.product-card-title`
- **No CSS-in-JS**: All styles in `App.css` (single file)
- **Square corners**: `border-radius: 0` on all cards, buttons, inputs (matches eneba.com)
- **Mobile-first breakpoints**: 768px for tablet, 375px for mobile
- **Transitions**: `var(--transition-fast)` for hover states

## Files

| File | Purpose |
|------|---------|
| `src/index.css` | Minimal reset, font-family fallback |
| `src/App.css` | All component styles + design tokens |