# DaisyUI Theme Configuration Guide

## Current Setup

Your app now has:
- Light theme (default)
- Dark theme (toggle with the sun/moon icon)
- Theme persistence via localStorage
- Automatic theme switching

## Available DaisyUI Themes

DaisyUI comes with 34 built-in themes. Here are the most popular ones:

### Light Themes
- `light` - Default light theme
- `cupcake` - Soft pastels
- `bumblebee` - Yellow accent
- `emerald` - Green accent
- `corporate` - Professional look
- `retro` - Vintage style
- `garden` - Nature-inspired
- `lofi` - Minimal black & white
- `pastel` - Soft colors
- `fantasy` - Vibrant and playful
- `wireframe` - Minimalist outline
- `cmyk` - Print-style colors
- `autumn` - Warm orange tones
- `acid` - Neon bright
- `lemonade` - Fresh yellow
- `winter` - Cool blue tones

### Dark Themes
- `dark` - Default dark theme
- `synthwave` - Retro neon
- `halloween` - Orange & purple
- `forest` - Green dark
- `aqua` - Blue dark
- `black` - Pure black
- `luxury` - Gold accents
- `dracula` - Purple theme
- `business` - Professional dark
- `night` - Deep blue
- `coffee` - Brown tones
- `dim` - Medium contrast dark
- `sunset` - Warm dark colors

## How to Add More Themes

### Option 1: Edit input.css (Current Method)

Edit `input.css`:

```css
@theme {
  /* Add more themes - first one with --default is the default */
  --themes: "light --default", "dark --prefersdark", "cupcake", "synthwave";
}
```

### Option 2: Add Theme Dropdown to Template

Replace the theme toggle in `templates/home.templ` with a dropdown:

```html
<div class="dropdown dropdown-end">
  <label tabindex="0" class="btn btn-ghost">
    Theme
  </label>
  <ul tabindex="0" class="dropdown-content menu p-2 shadow bg-base-100 rounded-box w-52">
    <li><a data-set-theme="light">Light</a></li>
    <li><a data-set-theme="dark">Dark</a></li>
    <li><a data-set-theme="cupcake">Cupcake</a></li>
    <li><a data-set-theme="synthwave">Synthwave</a></li>
    <li><a data-set-theme="retro">Retro</a></li>
    <li><a data-set-theme="cyberpunk">Cyberpunk</a></li>
  </ul>
</div>
```

And update the JavaScript:

```javascript
document.querySelectorAll('[data-set-theme]').forEach(item => {
  item.addEventListener('click', () => {
    const theme = item.getAttribute('data-set-theme');
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('theme', theme);
  });
});
```

## Custom Theme

You can also create your own theme by defining CSS variables in `input.css`:

```css
@theme {
  --themes: "mytheme --default";
}

[data-theme="mytheme"] {
  --color-primary: oklch(65% 0.25 240);
  --color-primary-content: oklch(100% 0 0);
  --color-secondary: oklch(70% 0.20 310);
  --color-secondary-content: oklch(100% 0 0);
  --color-accent: oklch(75% 0.22 150);
  --color-accent-content: oklch(15% 0 0);
  --color-neutral: oklch(30% 0.05 250);
  --color-neutral-content: oklch(95% 0 0);
  --color-base-100: oklch(100% 0 0);
  --color-base-200: oklch(95% 0.01 250);
  --color-base-300: oklch(90% 0.02 250);
  --color-base-content: oklch(20% 0.05 250);
  --color-info: oklch(70% 0.15 230);
  --color-success: oklch(65% 0.18 150);
  --color-warning: oklch(75% 0.20 85);
  --color-error: oklch(60% 0.22 25);
  --radius-selector: 0.5rem;
  --radius-field: 0.5rem;
  --radius-box: 1rem;
}
```

## Testing Themes

Visit https://daisyui.com/theme-generator/ to:
- Preview all built-in themes
- Create custom themes with a visual editor
- Export theme configurations

## Current Implementation

Your app currently uses:
- ✅ Light theme as default
- ✅ Dark theme with toggle
- ✅ localStorage persistence
- ✅ Smooth transitions between themes
- ✅ Hot reload support (CSS regenerates when you change themes)
