// Draws Mermaid diagrams as SVG text. build.mjs packs this file with Mermaid
// into frontend/dist/vendor/diagram.js, which the page loads only when a
// document has a diagram. Mermaid 13 needs no page to draw on, so nothing in
// Najm's strict CSP has to change.
import { createMermaid } from "mermaid";

let mermaid = null, set = "";

// draw makes one diagram. look holds the colors of Najm's theme.
export async function draw(text, look) {
  const key = JSON.stringify(look);
  if (!mermaid || key !== set) {
    mermaid ||= createMermaid();
    set = key;
    mermaid.initialize({
      securityLevel: "strict", startOnLoad: false, theme: "base", darkMode: look.dark, fontFamily: look.font,
      output: { cssVariables: false }, // plain colors: the picture can't see the page's
      themeVariables: {
        darkMode: look.dark, fontFamily: look.font, fontSize: "14px", background: look.bg, lineColor: look.muted,
        primaryColor: look.box, primaryTextColor: look.ink, primaryBorderColor: look.muted,
        secondaryColor: look.side, secondaryTextColor: look.ink, secondaryBorderColor: look.muted,
        tertiaryColor: look.side, tertiaryTextColor: look.ink, tertiaryBorderColor: look.muted,
        noteBkgColor: look.code, noteTextColor: look.ink, noteBorderColor: look.muted, titleColor: look.ink, textColor: look.ink,
        ...look.sets,
      },
    });
  }
  const r = await mermaid.render("d", text);
  return { svg: r.svg, width: r.width, height: r.height, type: r.diagramType };
}

// forget drops what Mermaid remembers of the texts it drew.
export function forget() { mermaid = null; }
