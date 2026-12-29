// The line icons, on a 20 x 20 grid: one or more paths each. They take the
// color of the text beside them. An icon never carries the meaning alone: the
// button or row it is in has a name.
const PATHS = {
  side: "M4.500 3.500h11a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-11a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2zM7.500 3.500v13",
  open: "M2.500 15.500v-11h5l1.500 2h8.500v2.500M2.500 15.500l2.300-6.500h13.700l-2.300 6.500z",
  gear: "M3 6h6M13 6h4M3 14h3M10 14h7M9 6a2 2 0 1 0 4 0 2 2 0 1 0-4 0M6 14a2 2 0 1 0 4 0 2 2 0 1 0-4 0",
  help: "M2.500 10a7.500 7.500 0 1 0 15 0 7.500 7.500 0 1 0-15 0M7.800 7.800a2.300 2.300 0 1 1 3.300 2.100c-.8.400-1.100.9-1.100 1.700M10 14.200v.1",
  plus: "M10 4v12M4 10h12",
  folder: "M2.500 15.500v-11h5l1.500 2h8.500v9z",
  addfolder: "M2.500 15.500v-11h5l1.500 2h8.500v9zM10 8.500v5M7.500 11h5",
  file: "M5 2.500h6.500L15 6v11.500H5zM11.500 2.500V6H15",
  search: "M3.500 8.800a5.300 5.300 0 1 0 10.600 0 5.300 5.300 0 1 0-10.600 0M12.700 12.700l4.300 4.300",
  star: "M10 2.800l2.200 4.700 5.100.6-3.800 3.500 1 5.100L10 14.200l-4.500 2.500 1-5.100L2.700 8.100l5.100-.6z",
  clock: "M2.500 10a7.500 7.500 0 1 0 15 0 7.500 7.500 0 1 0-15 0M10 5.500V10l3 2",
  lock: "M5.500 9h9a1.500 1.500 0 0 1 1.500 1.500v5a1.500 1.500 0 0 1-1.500 1.500h-9A1.500 1.500 0 0 1 4 15.500v-5A1.500 1.500 0 0 1 5.500 9zM6.800 9V6.500a3.200 3.200 0 0 1 6.400 0V9",
  unlock: "M5.500 9h9a1.500 1.500 0 0 1 1.500 1.500v5a1.500 1.500 0 0 1-1.500 1.500h-9A1.500 1.500 0 0 1 4 15.500v-5A1.500 1.500 0 0 1 5.500 9zM6.800 9V6.500a3.200 3.200 0 0 1 6.200-1",
  key: "M3 13.500a3.500 3.500 0 1 0 7 0 3.500 3.500 0 1 0-7 0M9 11l7-7M13 7l2.500 2.500",
  trash: "M3.500 5.500h13M8 5.500V3h4v2.500M5 5.500l.8 11.500h8.400L15 5.500",
  read: "M10 5.500C8 4 5.500 3.800 2.500 4v11.500c3-.2 5.500 0 7.500 1.500 2-1.500 4.500-1.700 7.500-1.500V4c-3-.2-5.500 0-7.500 1.500zM10 5.500V17",
  split: "M4.500 3.500h11a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-11a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2zM10 3.500v13",
  edit: "M3.500 16.500l.8-3.700L13.500 3.600l2.900 2.900-9.200 9.200z",
  save: "M4 10.500l4 4 8-9",
  undo: "M7 4L3.500 7.500 7 11M3.500 7.500H12a4.300 4.300 0 0 1 0 8.500H8",
  list: "M7.500 5.500H17M7.500 10H17M7.500 14.500H17M3.500 5.500h.1M3.500 10h.1M3.500 14.500h.1",
  copy: "M7 7h10v10H7zM13 7V3H3v10h4",
  more: "M4.500 10h.1M10 10h.1M15.500 10h.1",
  x: "M6 6l8 8M14 6l-8 8",
  up: "M10 16V4M5 9l5-5 5 5",
  next: "M10 4v12M5 11l5 5 5-5",
  down: "M6 8l4 4 4-4",
  right: "M8 6l4 4-4 4",
};
const NS = "http://www.w3.org/2000/svg";

export function icon(name, size = 16) {
  const s = document.createElementNS(NS, "svg"), p = document.createElementNS(NS, "path");
  s.setAttribute("viewBox", "0 0 20 20");
  s.setAttribute("width", size);
  s.setAttribute("height", size);
  s.setAttribute("class", "i i-" + name);
  s.setAttribute("aria-hidden", "true");
  p.setAttribute("d", PATHS[name]);
  s.append(p);
  return s;
}

// label changes a button's words and leaves its icon.
export function label(button, text, name) {
  const old = button.querySelector("svg");
  button.replaceChildren(name ? icon(name, old ? old.getAttribute("width") : 16) : old || "", text);
}

// Buttons in index.html name their icon with data-icon="lock" or "lock 20".
for (const e of document.querySelectorAll("[data-icon]")) {
  const [name, size] = e.dataset.icon.split(" ");
  e.prepend(icon(name, size || 16));
}
