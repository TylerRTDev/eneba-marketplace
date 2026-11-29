# CSS Approach

## Strategy

Plain CSS with custom properties (design tokens). No framework — keeps dependencies minimal and the bundle small (15.80 kB gzipped 3.49 kB).

## Design Tokens

All colors, spacing, radii, shadows, and typography defined as `:root` custom properties in `App.css`:

```css
:root {
  --bg-primary: #0f0f1a;
  --bg-secondary: #1a1a2e;
  --accent: #e94560;
  --font-primary: -apple-system, ...;
  --space-md: 1rem;
  --radius-md: 8px;
  --transition-fast: 0.15s ease;
}
```

## Palette

| Token | Value | Usage |
|-------|-------|-------|
| `--bg-primary` | `#0f0f1a` | Page background |
| `--bg-secondary` | `#1a1a2e` | Header, card backgrounds |
| `--bg-tertiary` | `#16213e` | Inputs, code blocks |
| `--bg-card` | `#1e1e36` | Product cards, modals |
| `--accent` | `#e94560` | Primary buttons, links, prices |
| `--accent-hover` | `#ff6b81` | Button hover state |
| `--text-primary` | `#f0f0f0` | Headings, body text |
| `--border` | `#2d2d4a` | Card borders, dividers |

## Conventions

- **BEM-like naming**: `.product-card`, `.product-card-image`, `.product-card-title`
- **No CSS-in-JS**: All styles in `App.css` (single file)
- **Mobile-first breakpoints**: 768px for tablet/mobile
- **Transitions**: `var(--transition-fast)` for hover states, `var(--transition-normal)` for layout changes

## Files

| File | Purpose |
|------|---------|
| `src/index.css` | Minimal reset, imports |
| `src/App.css` | All component styles + design tokens |