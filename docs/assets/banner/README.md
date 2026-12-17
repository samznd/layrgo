# README banner source

`banner.html` is the source of `../layrgo-banner.png`, the image at the top of
the README. It uses the brand colors and type from `../brand/README.md`.

When what the `layrgo spec` commands print changes, update the terminal lines
in `banner.html` (copy real output), then render it at 1200 × 1200:

```bash
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new \
  --hide-scrollbars --force-device-scale-factor=1 --window-size=1200,1200 \
  --virtual-time-budget=8000 --screenshot=docs/assets/layrgo-banner.png \
  "file://$PWD/docs/assets/banner/banner.html"
```
