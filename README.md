# 3BBtechs — Zip Cutter (Vue 3 + Vite)

A lightweight frontend for the 3BBtechs Zip Cutter product. Built with Vue 3 (script setup), Vite and Tailwind CSS. Includes a standalone 3D viewer that can be embedded via iframe.

## Quick start

1. Install dependencies

   ```bash
   npm install
   ```

2. Start dev server

   ```bash
   npm run dev
   ```

3. Open

   http://localhost:5173

## Build

```bash
npm run build
npm run preview
```

## Embed the 3D viewer

Place the exported viewer folder under `public/viewer/` so the entry file is:

```
public/viewer/Fermuar-Kesimi-3D.html
```

Embed with an iframe in a component or view:

```html
<iframe src="/viewer/Montaj2.html" style="width:100%; height:70vh; min-height:600px; border:0;" loading="lazy"></iframe>
```

If the viewer shows a blank page, open `Montaj2.html` and replace any absolute `file:///` or local Windows paths with relative paths like `./sessions/...`.

## Project layout (short)

- public/ — static assets and viewer/
- src/ — app source (components, views, router)
- src/components/Product3DViewer.vue — iframe component (if present)
- src/views/* — page views (Home, About, Product, Iletisim)

## Notes

- The navbar and site copy are in Turkish by design. Edit `src/components/layout/AppNavbar.vue` to change menu labels.
- Images should use `w-full h-auto max-w-full` to avoid distortion.

## Contact
musaabalt@gmail.com

## License

No license specified. Ask the project owner for licensing details.

Last updated: Feb 25, 2026
