// Keeps bold when text is pasted into the Convert page's message box.
//
// A <textarea> only takes plain text, so pasting from Word or Google Docs
// would lose the bold words. When the clipboard also carries HTML, this turns
// each bold run into **marked** text, which is what the server reads as a
// highlighted word. A paste with no bold in it is left to the browser.
(function () {
  'use strict';

  // Elements that start and end a line. Headings are listed but are not bold
  // here: they are bold by default in a browser, and it is the author's own
  // emphasis that should be highlighted.
  const BLOCKS = new Set(['P', 'DIV', 'H1', 'H2', 'H3', 'H4', 'H5', 'H6', 'LI', 'UL', 'OL', 'TABLE',
    'TBODY', 'THEAD', 'TR', 'BLOCKQUOTE', 'SECTION', 'ARTICLE', 'PRE']);
  const SKIP = new Set(['SCRIPT', 'STYLE', 'HEAD', 'TITLE', 'META', 'LINK', 'TEMPLATE']);

  // Whether an element's text is bold, given whether its parent's was. An
  // explicit inline weight wins over the tag: Google Docs wraps everything in
  // <b style="font-weight:normal">, and uses font-weight:700 on its bold spans.
  function isBold(el, inherited) {
    const w = el.style && el.style.fontWeight;
    if (w && w !== 'inherit') {
      if (w === 'bold' || w === 'bolder') return true;
      const n = parseInt(w, 10);
      return !isNaN(n) && n >= 600;
    }
    if (w === 'inherit') return inherited;
    return el.tagName === 'B' || el.tagName === 'STRONG' || inherited;
  }

  // fromHTML returns the pasted HTML as text with **bold** markers, or null
  // when nothing in it is bold.
  function fromHTML(html) {
    const doc = new DOMParser().parseFromString(html, 'text/html');
    const lines = [[]]; // each line is a list of {text, bold}
    let emitted = 0; // text or line breaks written so far, to spot an empty paragraph
    const current = () => lines[lines.length - 1];
    const newline = () => lines.push([]);

    function addText(s, bold) {
      s = s.replace(/\s+/g, ' '); // HTML collapses whitespace, including the newlines in its source
      if (!current().length) s = s.replace(/^ /, '');
      if (!s) return;
      current().push({ text: s, bold: bold });
      emitted++;
    }

    function walk(node, bold) {
      for (const child of node.childNodes) {
        if (child.nodeType === 3) { addText(child.nodeValue, bold); continue; }
        if (child.nodeType !== 1 || SKIP.has(child.tagName)) continue;
        if (child.tagName === 'BR') { newline(); emitted++; continue; }
        const b = isBold(child, bold);
        if (!BLOCKS.has(child.tagName)) { walk(child, b); continue; }
        if (current().length) newline();
        const before = emitted;
        walk(child, b);
        if (current().length) newline();
        else if (emitted === before && child.tagName === 'P') newline(); // an empty paragraph is a blank line
      }
    }
    walk(doc.body, false);

    let wrapped = false;
    const out = lines.map(function (line) {
      // Join neighbours of the same weight so <b>a</b><b>b</b> is one span.
      const parts = [];
      for (const seg of line) {
        const last = parts[parts.length - 1];
        if (last && last.bold === seg.bold) last.text += seg.text;
        else parts.push({ text: seg.text, bold: seg.bold });
      }
      return parts.map(function (p) {
        if (!p.bold) return p.text;
        const m = /^(\s*)([\s\S]*?)(\s*)$/.exec(p.text);
        if (!m[2]) return p.text;
        // Spaces stay outside the markers, and text already marked is left alone.
        if (m[2].length > 4 && m[2].startsWith('**') && m[2].endsWith('**')) return p.text;
        wrapped = true;
        return m[1] + '**' + m[2] + '**' + m[3];
      }).join('').replace(/\s+$/, '');
    });
    if (!wrapped) return null;
    return out.join('\n').replace(/^\n+|\n+$/g, '');
  }

  function insert(box, text) {
    box.focus();
    // execCommand keeps the browser's undo history; setRangeText is the fallback.
    if (document.execCommand && document.execCommand('insertText', false, text)) return;
    box.setRangeText(text, box.selectionStart, box.selectionEnd, 'end');
    box.dispatchEvent(new Event('input', { bubbles: true }));
  }

  function install(box) {
    box.addEventListener('paste', function (e) {
      const clip = e.clipboardData;
      if (!clip) return;
      const html = clip.getData('text/html');
      if (!html) return;
      // Already marked up by hand (or copied from a text editor): leave it be.
      if (clip.getData('text/plain').indexOf('**') !== -1) return;
      const text = fromHTML(html);
      if (text === null) return;
      e.preventDefault();
      insert(box, text);
    });
  }

  window.pasteBold = { fromHTML: fromHTML };
  const box = document.getElementById('text');
  if (box) install(box);
})();
