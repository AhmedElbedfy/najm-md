// The Markdown language for the editor: colors and the formatting buttons
// both read its syntax tree.
import { Language, defineLanguageFacet } from "@codemirror/language";
import { parser, GFM } from "@lezer/markdown";

export const markdown = new Language(defineLanguageFacet({ commentTokens: { block: { open: "<!--", close: "-->" } } }), parser.configure(GFM), [], "markdown");
