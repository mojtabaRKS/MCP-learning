(() => {
  const DOC = window.DOC;
  if (!DOC) {
    document.body.innerHTML = "<p style='padding:2rem'>Missing content.global.js — run <code>node generate.mjs</code> in docs/.</p>";
    return;
  }

  const state = {
    pkg: "server",
    file: null,
    pinned: null,
  };

  const el = {
    pkgNav: document.getElementById("pkg-nav"),
    fileNav: document.getElementById("file-nav"),
    intro: document.getElementById("intro"),
    code: document.querySelector("#code code"),
    codeTitle: document.getElementById("code-title"),
    codeMeta: document.getElementById("code-meta"),
    codeScroll: document.getElementById("code-scroll"),
    notes: document.getElementById("notes"),
    noteMeta: document.getElementById("note-meta"),
    noteScroll: document.getElementById("note-scroll"),
    split: document.getElementById("split"),
    float: document.getElementById("float"),
    floatLines: document.getElementById("float-lines"),
    floatTitle: document.getElementById("float-title"),
    floatBody: document.getElementById("float-body"),
  };

  const params = new URLSearchParams(location.search);
  if (params.get("pkg") && DOC[params.get("pkg")]) state.pkg = params.get("pkg");

  function escapeHtml(s) {
    return s
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;");
  }

  function inlineMd(s) {
    return escapeHtml(s).replace(/`([^`]+)`/g, "<code>$1</code>");
  }

  function lineLabel(anno) {
    const [a, b] = anno.lines;
    return a === b ? `L${a}` : `L${a}–${b}`;
  }

  function lineToAnnos(annotations) {
    const map = new Map();
    for (const a of annotations) {
      const [start, end] = a.lines;
      for (let n = start; n <= end; n++) {
        if (!map.has(n)) map.set(n, []);
        map.get(n).push(a.id);
      }
    }
    return map;
  }

  function setUrl() {
    const u = new URL(location.href);
    u.searchParams.set("pkg", state.pkg);
    u.searchParams.set("file", state.file);
    history.replaceState(null, "", u);
  }

  function renderPkgNav() {
    el.pkgNav.innerHTML = "";
    for (const key of Object.keys(DOC)) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "tab" + (key === state.pkg ? " active" : "");
      btn.textContent = DOC[key].title;
      btn.addEventListener("click", () => {
        state.pkg = key;
        state.file = Object.keys(DOC[key].files)[0];
        state.pinned = null;
        renderAll();
      });
      el.pkgNav.appendChild(btn);
    }
  }

  function renderIntro() {
    const pkg = DOC[state.pkg];
    el.intro.innerHTML = `<h1>${escapeHtml(pkg.title)}</h1><p>${escapeHtml(pkg.blurb)}</p>`;
  }

  function renderFileNav() {
    const files = Object.keys(DOC[state.pkg].files);
    if (!state.file || !DOC[state.pkg].files[state.file]) {
      state.file = files[0];
    }
    el.fileNav.innerHTML = "";
    for (const f of files) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "tab" + (f === state.file ? " active" : "");
      btn.textContent = f;
      btn.addEventListener("click", () => {
        state.file = f;
        state.pinned = null;
        renderFile();
        setUrl();
      });
      el.fileNav.appendChild(btn);
    }
  }

  function clearHot() {
    el.split.classList.remove("dim");
    el.code.querySelectorAll(".hot").forEach((n) => n.classList.remove("hot"));
    el.notes.querySelectorAll(".hot").forEach((n) => n.classList.remove("hot"));
    el.float.hidden = true;
  }

  function applyPinClasses() {
    el.code.querySelectorAll(".pinned").forEach((n) => n.classList.remove("pinned"));
    el.notes.querySelectorAll(".pinned").forEach((n) => n.classList.remove("pinned"));
    if (!state.pinned) return;
    el.code.querySelectorAll(`.code-line[data-ids*="${state.pinned}"]`).forEach((n) => n.classList.add("pinned"));
    const note = el.notes.querySelector(`.note[data-id="${state.pinned}"]`);
    if (note) note.classList.add("pinned");
  }

  function highlight(id, { scrollCode, scrollNote, showFloat, event } = {}) {
    clearHot();
    if (!id) {
      applyPinClasses();
      return;
    }
    el.split.classList.add("dim");
    el.code.querySelectorAll(`.code-line[data-ids*="${id}"]`).forEach((n) => n.classList.add("hot"));
    const note = el.notes.querySelector(`.note[data-id="${id}"]`);
    if (note) note.classList.add("hot");

    if (scrollCode) {
      const first = el.code.querySelector(`.code-line[data-ids*="${id}"]`);
      if (first) first.scrollIntoView({ block: "nearest", behavior: "smooth" });
    }
    if (scrollNote && note) {
      note.scrollIntoView({ block: "nearest", behavior: "smooth" });
    }

    const file = DOC[state.pkg].files[state.file];
    const anno = file.annotations.find((a) => a.id === id);
    if (showFloat && anno && event) {
      el.floatLines.textContent = lineLabel(anno);
      el.floatTitle.textContent = anno.title;
      el.floatBody.textContent = anno.body.replace(/`/g, "");
      el.float.hidden = false;
      const pad = 16;
      let x = event.clientX + pad;
      let y = event.clientY + pad;
      el.float.style.left = "0px";
      el.float.style.top = "0px";
      const rect = el.float.getBoundingClientRect();
      if (x + rect.width > window.innerWidth - 8) x = event.clientX - rect.width - pad;
      if (y + rect.height > window.innerHeight - 8) y = event.clientY - rect.height - pad;
      el.float.style.left = `${Math.max(8, x)}px`;
      el.float.style.top = `${Math.max(8, y)}px`;
    }

    applyPinClasses();
  }

  function renderFile() {
    const file = DOC[state.pkg].files[state.file];
    const lines = file.source.split("\n");
    // drop trailing empty from final newline
    if (lines.length && lines[lines.length - 1] === "") lines.pop();
    const byLine = lineToAnnos(file.annotations);

    el.codeTitle.textContent = state.file;
    el.codeMeta.textContent = `${lines.length} lines · ${file.annotations.length} notes`;
    el.noteMeta.textContent = `${file.annotations.length} sections`;

    el.code.innerHTML = lines
      .map((text, i) => {
        const n = i + 1;
        const ids = byLine.get(n) || [];
        const cls = ids.length ? "code-line linked" : "code-line";
        const data = ids.length ? ` data-ids="${ids.join(" ")}" data-primary="${ids[0]}"` : "";
        return `<div class="${cls}" data-line="${n}"${data}><span class="ln">${n}</span><span class="tx">${escapeHtml(text) || " "}</span></div>`;
      })
      .join("");

    el.notes.innerHTML = file.annotations
      .map(
        (a) => `<li class="note" data-id="${a.id}" tabindex="0">
        <div class="note-lines">${lineLabel(a)}</div>
        <h3 class="note-title">${escapeHtml(a.title)}</h3>
        <p class="note-body">${inlineMd(a.body)}</p>
      </li>`
      )
      .join("");

    // Code hover / click
    el.code.querySelectorAll(".code-line.linked").forEach((node) => {
      node.addEventListener("mouseenter", (e) => {
        if (state.pinned) return;
        highlight(node.dataset.primary, { scrollNote: true, showFloat: true, event: e });
      });
      node.addEventListener("mousemove", (e) => {
        if (state.pinned || el.float.hidden) return;
        const pad = 16;
        let x = e.clientX + pad;
        let y = e.clientY + pad;
        const rect = el.float.getBoundingClientRect();
        if (x + rect.width > window.innerWidth - 8) x = e.clientX - rect.width - pad;
        if (y + rect.height > window.innerHeight - 8) y = e.clientY - rect.height - pad;
        el.float.style.left = `${Math.max(8, x)}px`;
        el.float.style.top = `${Math.max(8, y)}px`;
      });
      node.addEventListener("mouseleave", () => {
        if (state.pinned) return;
        clearHot();
        applyPinClasses();
      });
      node.addEventListener("click", () => {
        const id = node.dataset.primary;
        state.pinned = state.pinned === id ? null : id;
        highlight(state.pinned, { scrollNote: true });
      });
    });

    // Note hover / click
    el.notes.querySelectorAll(".note").forEach((node) => {
      node.addEventListener("mouseenter", () => {
        if (state.pinned) return;
        highlight(node.dataset.id, { scrollCode: true });
      });
      node.addEventListener("mouseleave", () => {
        if (state.pinned) return;
        clearHot();
        applyPinClasses();
      });
      node.addEventListener("click", () => {
        const id = node.dataset.id;
        state.pinned = state.pinned === id ? null : id;
        highlight(state.pinned, { scrollCode: true });
      });
      node.addEventListener("keydown", (e) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          node.click();
        }
      });
    });

    applyPinClasses();
    if (state.pinned) highlight(state.pinned, { scrollCode: true, scrollNote: true });
  }

  function renderAll() {
    renderPkgNav();
    renderIntro();
    renderFileNav();
    renderFile();
    setUrl();
  }

  // initial file from URL
  const pkgFiles = Object.keys(DOC[state.pkg].files);
  state.file = params.get("file") && DOC[state.pkg].files[params.get("file")]
    ? params.get("file")
    : pkgFiles[0];

  renderAll();
})();
