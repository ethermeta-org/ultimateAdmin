# ultimateAdmin Web Frontend

Vue 3 + Vite + Siemens Industrial Experience (`@siemens/ix` / `@siemens/ix-vue` v6, `community` dark-first theme) frontend for the embedded `ultimateAdmin` management portal.

## Common Commands

```bash
npm install
npm run dev
npm run build
node --test tests/*.test.mjs
```

`npm run build` compiles the production bundle into `dist/` and syncs it to `../server/webdist/dist` for Go `go:embed` packaging (`-tags uc_admin`).

See [../README.md](../README.md) (or [../README-en.md](../README-en.md)) for the full architecture, backend layout, and development guide.
