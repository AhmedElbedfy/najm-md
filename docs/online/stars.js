// The five stars in the status bar. Each one lights the first time someone uses
// that thing in this visit, with a short note. Nothing is kept.
// To take them out: delete this file, the lines in online.js that say "stars",
// the #stars button in both pages and the #stars rules in online.css.
const FIND = {
  heading: "h1, h2, h3, h4, h5, h6", bold: "strong", checklist: "li input[type=checkbox]", diagram: ".diagram", list: "li" };
const NOT_LIST = (li) => li.closest(".footnotes") || /^input$/i.test((li.firstElementChild?.localName === "p" ? li.firstElementChild : li).firstElementChild?.localName || "");

export function stars(button, out, ar, note) {
  const names = ar ? { heading: "عنوان", bold: "خط عريض", list: "قائمة", checklist: "قائمة مهام", diagram: "رسم" }
    : { heading: "heading", bold: "bold text", list: "list", checklist: "checklist", diagram: "diagram" };
  const kinds = Object.keys(names), marks = button.querySelectorAll("svg"), lit = new Set();
  const count = (k) => [...out.querySelectorAll(FIND[k])].filter((e) => k !== "list" || !NOT_LIST(e)).length;
  const had = Object.fromEntries(kinds.map((k) => [k, count(k)]));
  const and = (list) => (ar ? list.join(" و") : list.length < 2 ? list.join("") : `${list.slice(0, -1).join(", ")} and ${list.at(-1)}`);
  const about = () => {
    const left = kinds.filter((k) => !lit.has(k)).map((k) => names[k]);
    if (!left.length) return ar ? "أضاءت النجوم الخمس. صرت تعرف أساسيات Markdown." : "All five stars are lit. You know the basics of Markdown.";
    return ar ? `تضيء كل نجمة عند أول استخدام لشيء جديد. أضاء ${lit.size} من 5، وبقي: ${and(left)}.`
      : `Each star lights the first time you use something new. ${lit.size} of 5 lit, still to try: ${and(left)}.`;
  };
  const show = () => {
    kinds.forEach((k, i) => marks[i].classList.toggle("on", lit.has(k)));
    button.setAttribute("aria-label", ar ? `النجوم: أضاء ${lit.size} من 5` : `Stars: ${lit.size} of 5 lit`);
    button.title = about();
  };
  button.addEventListener("click", () => note(about()));
  show();
  // seen looks at what the page holds now. own says that the person's own typing changed it.
  return function seen(own, which) {
    const fresh = [];
    for (const k of kinds) {
      if ((k === "diagram") !== (which === "diagram")) continue;
      const n = count(k);
      if (own && n > had[k] && !lit.has(k)) { lit.add(k); fresh.push(names[k]); }
      had[k] = n;
    }
    if (!fresh.length) return;
    show();
    const n = fresh.length, many = ar ? (n === 1 ? "أضاءت نجمة" : n === 2 ? "أضاءت نجمتان" : `أضاءت ${n} نجوم`) : n === 1 ? "That lights a star" : `That lights ${n} stars`;
    note(lit.size === 5 ? about() : ar ? `أول ${and(fresh)}. ${many} لك: ${lit.size} من 5.` : `Your first ${and(fresh)}. ${many}: ${lit.size} of 5.`);
  };
}
