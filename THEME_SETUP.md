# Retro Theme Setup

## Current Configuration

Your app is now using the **custom retro theme** as the default theme throughout the entire application.

## What's Configured:

### 1. **input.css**
- Custom retro theme colors defined in `:root`
- Same theme also available via `[data-theme="retro"]` selector
- All DaisyUI components will use these colors

### 2. **Color Palette**
```
Base Colors:
- base-100: oklch(91.637% 0.034 90.515) - Cream/beige background
- base-200: oklch(84.5% 0.049 91.8) - Slightly darker cream
- base-300: oklch(79.9% 0.044 66.4) - Warm tan
- base-content: oklch(12% 0.042 264.695) - Dark text

Brand Colors:
- primary: oklch(62.9% 0.064 147.9) - Muted teal/green
- secondary: oklch(93.8% 0.084 76.1) - Pale yellow
- accent: oklch(68% 0.162 75.834) - Warm yellow/gold
- neutral: oklch(44% 0.011 73.639) - Gray-brown

Status Colors:
- info: oklch(58% 0.158 241.966) - Blue
- success: oklch(51% 0.096 186.391) - Green
- warning: oklch(64% 0.222 41.116) - Orange
- error: oklch(70% 0.191 22.216) - Red
```

### 3. **Border Radius**
- selector: 0.25rem (4px) - Small elements like checkboxes
- field: 0.25rem (4px) - Input fields and buttons
- box: 0.5rem (8px) - Cards and containers

### 4. **Effects**
- depth: 0 (no depth shadows)
- noise: 0 (no texture noise)
- border: 1px

## Usage

All DaisyUI components will automatically use the retro theme:

```html
<button class="btn btn-primary">Primary Button</button>
<div class="card bg-base-100">...</div>
<div class="alert alert-success">Success message</div>
```

## Hot Reload

When you run `./airtempl.sh`, the following processes watch for changes:

1. **Tailwind CSS** - Rebuilds CSS when you change classes in templates
2. **Air** - Rebuilds Go/Templ when you change backend code
3. **Proxy** - Triggers browser reload

## Testing

Run your app:
```bash
./airtempl.sh
```

Visit your site and you'll see:
- Cream/beige background colors
- Muted teal primary buttons
- Retro color scheme throughout

## Customization

To adjust colors, edit `input.css` and modify the CSS variables in both the `:root` and `[data-theme="retro"]` sections. The Tailwind watcher will automatically rebuild the CSS.

Example:
```css
:root {
  --color-primary: oklch(65% 0.15 200); /* Change primary to blue */
}
```

Save the file, and your changes will be reflected immediately in the browser!
