/* Дашборд настроек clank. ES3: IE9 и Safari 6. Стили и виджеты только из kit. */
var dashLang = dashLang || "en";

var STR = {
  en: {
    title: "clank",
    save: "Save",
    general: "General",
    active: "Active profile",
    none: "none",
    mode: "Mode",
    mode0: "Text only. No tools.",
    modeR: "Reads run freely. Everything else asks, each time.",
    modeW: "Reads and file edits run freely. Commands ask, each time.",
    modeX: "Everything runs without asking, including keys and other directories.",
    language: "Language",
    auto: "auto",
    completions: "Completion scripts",
    noCompletions: "none installed",
    completionsNote: "Where completion install wrote scripts. Not editable: lang and uninstall use this list.",
    profile: "Profile",
    newProfile: "New profile",
    name: "Name",
    baseURL: "API URL",
    baseNote: "A trailing /v1 is stripped on save, same as the CLI.",
    apiKey: "API key",
    proxy: "Proxy",
    proxyNote: "Empty uses HTTP_PROXY / HTTPS_PROXY.",
    reasoning: "Reasoning",
    reasoningNote: "Empty uses the profile default. none is saved as off. on/true are rejected.",
    reasoningDef: "Default reasoning",
    timeout: "Command timeout, seconds",
    timeoutNote: "0 is the default (10 minutes).",
    created: "Created",
    createdNote: "Set when the profile is created. Not editable. Used only if active points nowhere.",
    models: "Models",
    noModels: "No models yet. Order in this list is the fallback order.",
    id: "id",
    modelName: "Name",
    tools: "tools",
    vision: "vision",
    context: "Context",
    contextNote: "Tokens. Empty means unknown. 128k and 1m are accepted.",
    disabled: "disabled",
    up: "Up",
    down: "Down",
    remove: "Remove",
    addModel: "Add model",
    addProfile: "Add profile",
    deleteProfile: "Delete",
    conflictTitle: "Config on disk changed",
    conflictBody: "The file has changed since serve started. Overwrite it with the site, or discard the site's changes? Discard reloads the page and reads the file again.",
    keep: "Overwrite from the site",
    drop: "Discard site changes",
    loadFail: "Could not load the config.",
    saveFail: "Could not save.",
    netFail: "No answer from the server.",
    badFields: "Fix the marked fields.",
    needName: "Profile name is required.",
    dupName: "This profile name is already used.",
    needURL: "API URL is required.",
    badReasoning: "Name a level, or off. on/true are not a level.",
    badTimeout: "Timeout is a whole number of seconds, 0 or more.",
    badContext: "Context is a number of tokens, like 131072 or 128k.",
    needID: "Model id is required.",
    dupID: "This model id is already in the profile.",
    badActive: "Active profile is not in the list."
  },
  ru: {
    title: "clank",
    save: "Сохранить",
    general: "Общее",
    active: "Активный профиль",
    none: "нет",
    mode: "Режим",
    mode0: "Только текст. Инструментов нет.",
    modeR: "Чтение само. Всё остальное спрашивается каждый раз.",
    modeW: "Чтение и правка файлов сами. Команды спрашиваются каждый раз.",
    modeX: "Всё без вопросов, включая ключи и чужие каталоги.",
    language: "Язык",
    auto: "авто",
    completions: "Скрипты автодополнения",
    noCompletions: "не установлены",
    completionsNote: "Куда completion install положил скрипты. Менять нельзя: от списка зависят lang и uninstall.",
    profile: "Профиль",
    newProfile: "Новый профиль",
    name: "Имя",
    baseURL: "URL API",
    baseNote: "Хвостовой /v1 при сохранении снимается, как в CLI.",
    apiKey: "Ключ API",
    proxy: "Прокси",
    proxyNote: "Пусто — берутся HTTP_PROXY / HTTPS_PROXY.",
    reasoning: "Reasoning",
    reasoningNote: "Пусто — берётся значение профиля. none пишется как off. on/true отвергаются.",
    reasoningDef: "Reasoning по умолчанию",
    timeout: "Таймаут команды, секунды",
    timeoutNote: "0 — значение по умолчанию (10 минут).",
    created: "Создан",
    createdNote: "Ставится при создании профиля. Менять нельзя. Нужен, только если active указывает в никуда.",
    models: "Модели",
    noModels: "Моделей нет. Порядок в списке — порядок фолбэка.",
    id: "id",
    modelName: "Имя",
    tools: "tools",
    vision: "vision",
    context: "Контекст",
    contextNote: "Токены. Пусто — неизвестно. Можно 128k и 1m.",
    disabled: "выключена",
    up: "Выше",
    down: "Ниже",
    remove: "Убрать",
    addModel: "Добавить модель",
    addProfile: "Добавить профиль",
    deleteProfile: "Удалить",
    conflictTitle: "Конфиг на диске изменился",
    conflictBody: "Файл изменился после запуска serve. Перезаписать его тем, что сейчас на сайте, или сбросить изменения сайта? Сброс перезагрузит страницу и прочитает файл заново.",
    keep: "Перезаписать с сайта",
    drop: "Сбросить изменения сайта",
    loadFail: "Не удалось прочитать конфиг.",
    saveFail: "Не удалось сохранить.",
    netFail: "Сервер не ответил.",
    badFields: "Исправь отмеченные поля.",
    needName: "Нужно имя профиля.",
    dupName: "Такое имя профиля уже есть.",
    needURL: "Нужен URL API.",
    badReasoning: "Назови уровень или off. on/true — не уровень.",
    badTimeout: "Таймаут — целое число секунд, 0 или больше.",
    badContext: "Контекст — число токенов, например 131072 или 128k.",
    needID: "Нужен id модели.",
    dupID: "Такой id модели в профиле уже есть.",
    badActive: "Активный профиль не из списка."
  }
};

var L = STR[dashLang] || STR.en;
var state = null;
var saving = false;
var loaded = false;

function el(tag, cls) {
  var n = document.createElement(tag);
  if (cls) n.className = cls;
  return n;
}

function text(s) {
  return document.createTextNode(s == null ? "" : String(s));
}

function trim(s) {
  return String(s == null ? "" : s).replace(/^\s+|\s+$/g, "");
}

function on(node, type, fn) {
  if (node.addEventListener) node.addEventListener(type, fn, false);
  else node.attachEvent("on" + type, function () { fn.call(node, window.event); });
}

function xhr(method, url, body, done) {
  var req = new XMLHttpRequest();
  req.open(method, url, true);
  req.onreadystatechange = function () {
    if (req.readyState !== 4) return;
    done(req.status, req.responseText);
  };
  if (body != null) {
    req.setRequestHeader("Content-Type", "application/json");
    req.send(body);
  } else {
    req.send();
  }
}

function toast(msg) {
  if (window.kit && kit.toast) kit.toast.show(msg);
}

function field(label, note, control, path) {
  var box = el("label", "kit-field");
  var lab = el("span", "kit-field-label");
  lab.appendChild(text(label));
  box.appendChild(lab);
  if (path) control.setAttribute("data-path", path);
  box.appendChild(control);
  if (note) {
    var n = el("span", "kit-field-note");
    n.appendChild(text(note));
    box.appendChild(n);
  }
  return box;
}

function input(type, value) {
  var n = el("input", "kit-field-input");
  n.type = type || "text";
  n.value = value == null ? "" : String(value);
  return n;
}

function check(checked, label) {
  var lab = el("label", "kit-check");
  var native = el("input", "kit-check-native");
  native.type = "checkbox";
  native.checked = !!checked;
  lab.appendChild(native);
  lab.appendChild(el("span", "kit-check-face"));
  if (label) lab.appendChild(text(label));
  return lab;
}

function button(cls, label, title) {
  var b = el("button", cls);
  b.type = "button";
  b.appendChild(text(label));
  if (title) b.setAttribute("title", title);
  return b;
}

function card(titleText, trailing) {
  var c = el("div", "kit-card");
  var h = el("div", trailing ? "kit-card-header kit-tall" : "kit-card-header");
  if (trailing) h.appendChild(trailing);
  h.appendChild(text(titleText));
  c.appendChild(h);
  var body = el("div", "kit-card-body");
  c.appendChild(body);
  c.body = body;
  c.head = h;
  return c;
}

function emptyModel() {
  return { id: "", name: "", tools: false, vision: false, reasoning: "", context: "", disabled: false };
}

function emptyProfile() {
  return {
    name: "", orig: "", base_url: "", api_key: "", proxy: "",
    reasoning_default: "", exec_timeout_sec: "0", created: "", models: []
  };
}

function fromServer(data) {
  var profiles = [], i, p, models, j, m;
  var src = data.profiles || [];
  for (i = 0; i < src.length; i++) {
    p = src[i];
    models = [];
    var ms = p.models || [];
    for (j = 0; j < ms.length; j++) {
      m = ms[j];
      models.push({
        id: m.id || "",
        name: m.name || "",
        tools: !!m.tools,
        vision: !!m.vision,
        reasoning: m.reasoning || "",
        context: m.context ? String(m.context) : "",
        disabled: !!m.disabled
      });
    }
    profiles.push({
      name: p.name || "",
      orig: p.orig || "",
      base_url: p.base_url || "",
      api_key: p.api_key || "",
      proxy: p.proxy || "",
      reasoning_default: p.reasoning_default || "",
      exec_timeout_sec: String(p.exec_timeout_sec || 0),
      created: p.created || "",
      models: models
    });
  }
  state = {
    active: data.active || "",
    mode: data.mode || "0",
    language: data.language || "auto",
    completions: data.completions || [],
    profiles: profiles
  };
  state.mode = ({ "0": "0", r: "R", w: "W", x: "X", ask: "0", read: "R", auto: "X" })[String(state.mode).toLowerCase()] || "0";
  if (state.language !== "ru" && state.language !== "en") state.language = "auto";
}

function parseTimeout(v) {
  var s = trim(v);
  if (!s) return { ok: true, n: 0 };
  if (!/^\d+$/.test(s)) return { ok: false };
  return { ok: true, n: parseInt(s, 10) };
}

function parseTokens(v) {
  var s = trim(v).toLowerCase(), mult = 1, n;
  if (!s || s === "0") return { ok: true, n: 0 };
  if (s.charAt(s.length - 1) === "k") {
    mult = 1024;
    s = s.substring(0, s.length - 1);
  } else if (s.charAt(s.length - 1) === "m") {
    mult = 1024 * 1024;
    s = s.substring(0, s.length - 1);
  }
  if (!/^\d+$/.test(s)) return { ok: false };
  n = parseInt(s, 10);
  if (!n) return { ok: false };
  return { ok: true, n: n * mult };
}

function badReasoning(v) {
  var s = trim(v).toLowerCase();
  if (!s) return false;
  if (s === "on" || s === "true" || s === "yes" || s === "1") return true;
  if (/[ \t,]/.test(v)) return true;
  return false;
}

function validate() {
  var errs = [], i, j, names = {}, p, ids, m, t;
  for (i = 0; i < state.profiles.length; i++) {
    p = state.profiles[i];
    if (!trim(p.name)) errs.push({ path: "profiles." + i + ".name", message: L.needName });
    else if (names[trim(p.name)]) errs.push({ path: "profiles." + i + ".name", message: L.dupName });
    else names[trim(p.name)] = true;
    if (!trim(p.base_url)) errs.push({ path: "profiles." + i + ".base_url", message: L.needURL });
    if (badReasoning(p.reasoning_default)) errs.push({ path: "profiles." + i + ".reasoning_default", message: L.badReasoning });
    t = parseTimeout(p.exec_timeout_sec);
    if (!t.ok) errs.push({ path: "profiles." + i + ".exec_timeout_sec", message: L.badTimeout });
    ids = {};
    for (j = 0; j < p.models.length; j++) {
      m = p.models[j];
      if (!trim(m.id)) errs.push({ path: "profiles." + i + ".models." + j + ".id", message: L.needID });
      else if (ids[trim(m.id)]) errs.push({ path: "profiles." + i + ".models." + j + ".id", message: L.dupID });
      else ids[trim(m.id)] = true;
      if (badReasoning(m.reasoning)) errs.push({ path: "profiles." + i + ".models." + j + ".reasoning", message: L.badReasoning });
      if (!parseTokens(m.context).ok) errs.push({ path: "profiles." + i + ".models." + j + ".context", message: L.badContext });
    }
  }
  if (state.active && !names[state.active]) errs.push({ path: "active", message: L.badActive });
  return errs;
}

function payload(overwrite) {
  var profiles = [], i, j, p, models, m, t;
  for (i = 0; i < state.profiles.length; i++) {
    p = state.profiles[i];
    models = [];
    for (j = 0; j < p.models.length; j++) {
      m = p.models[j];
      models.push({
        id: trim(m.id),
        name: trim(m.name),
        tools: !!m.tools,
        vision: !!m.vision,
        reasoning: trim(m.reasoning),
        context: parseTokens(m.context).n || 0,
        disabled: !!m.disabled
      });
    }
    t = parseTimeout(p.exec_timeout_sec);
    profiles.push({
      name: trim(p.name),
      orig: p.orig || "",
      base_url: trim(p.base_url),
      api_key: p.api_key || "",
      proxy: trim(p.proxy),
      reasoning_default: trim(p.reasoning_default),
      exec_timeout_sec: t.ok ? t.n : 0,
      models: models
    });
  }
  return {
    overwrite: !!overwrite,
    active: state.active || "",
    mode: state.mode,
    language: state.language === "auto" ? "" : state.language,
    profiles: profiles
  };
}

function clearErrors() {
  var notes = document.getElementsByTagName("span"), i, n, list = [];
  for (i = 0; i < notes.length; i++) {
    if (notes[i].getAttribute("data-dash-error")) list.push(notes[i]);
  }
  for (i = 0; i < list.length; i++) {
    n = list[i];
    if (n.parentNode) n.parentNode.removeChild(n);
  }
}

function showErrors(errs) {
  var i, node, note, nodes, j;
  clearErrors();
  for (i = 0; i < errs.length; i++) {
    nodes = document.getElementsByTagName("*");
    node = null;
    for (j = 0; j < nodes.length; j++) {
      if (nodes[j].getAttribute("data-path") === errs[i].path) { node = nodes[j]; break; }
    }
    if (!node) continue;
    note = el("span", "kit-field-note kit-error");
    note.setAttribute("data-dash-error", "1");
    note.appendChild(text(errs[i].message));
    if (node.parentNode) {
      if (node.nextSibling) node.parentNode.insertBefore(note, node.nextSibling);
      else node.parentNode.appendChild(note);
    }
  }
}

function syncActive() {
  var sel = document.getElementById("active");
  var i, opt, p, keep = state.active;
  if (!sel) return;
  while (sel.firstChild) sel.removeChild(sel.firstChild);
  opt = el("option");
  opt.value = "";
  opt.appendChild(text(L.none));
  sel.appendChild(opt);
  for (i = 0; i < state.profiles.length; i++) {
    p = state.profiles[i];
    opt = el("option");
    opt.value = p.name;
    opt.appendChild(text(p.name || L.newProfile));
    sel.appendChild(opt);
  }
  sel.value = keep;
  state.active = sel.value || "";
  if (window.kit && kit.selectSync) kit.selectSync(sel);
}

function render() {
  var page = document.getElementById("page");
  var focusPath = null, i;
  while (page.firstChild) page.removeChild(page.firstChild);
  page.appendChild(renderGeneral());
  for (i = 0; i < state.profiles.length; i++) page.appendChild(renderProfile(i));
  page.appendChild(button("kit-btn", L.addProfile));
  on(page.lastChild, "click", function () {
    state.profiles.push(emptyProfile());
    render();
    focusByPath("profiles." + (state.profiles.length - 1) + ".name");
  });
  syncActive();
  if (window.kit && kit.init) kit.init(page);
}

function focusByPath(path) {
  var nodes = document.getElementsByTagName("*"), i;
  for (i = 0; i < nodes.length; i++) {
    if (nodes[i].getAttribute("data-path") === path && nodes[i].focus) {
      nodes[i].focus();
      return;
    }
  }
}

function renderGeneral() {
  var c = card(L.general);
  var stack = el("div", "kit-vstack");
  var sel = el("select", "kit-select-native");
  sel.id = "active";
  var wrap = el("span", "kit-select");
  wrap.appendChild(sel);
  var face = el("span", "kit-select-face");
  face.appendChild(el("span", "kit-select-label"));
  wrap.appendChild(face);
  wrap.setAttribute("data-path", "active");
  on(sel, "change", function () { state.active = sel.value || ""; });
  stack.appendChild(field(L.active, "", wrap, ""));
  stack.appendChild(segmented("mode", L.mode, [
    ["0", "0"], ["R", "R"], ["W", "W"], ["X", "X"]
  ], state.mode, function (v) {
    state.mode = v;
    var note = document.getElementById("mode-note");
    if (note) {
      while (note.firstChild) note.removeChild(note.firstChild);
      note.appendChild(text(modeNote(v)));
    }
  }));
  var modeCap = el("span", "kit-field-note");
  modeCap.id = "mode-note";
  modeCap.appendChild(text(modeNote(state.mode)));
  stack.appendChild(modeCap);
  stack.appendChild(segmented("language", L.language, [
    ["auto", L.auto], ["ru", "ru"], ["en", "en"]
  ], state.language, function (v) { state.language = v; }));
  c.body.appendChild(stack);
  return c;
}

function modeNote(v) {
  return { "0": L.mode0, R: L.modeR, W: L.modeW, X: L.modeX }[v] || L.mode0;
}

function segmented(name, label, items, value, fn) {
  var box = el("div");
  box.setAttribute("data-path", name);
  var lab = el("span", "kit-field-label");
  lab.appendChild(text(label));
  box.appendChild(lab);
  var seg = el("span", "kit-segmented");
  var i, item, radio, face;
  for (i = 0; i < items.length; i++) {
    item = el("label", "kit-segment");
    radio = el("input", "kit-segment-native");
    radio.type = "radio";
    radio.name = name;
    radio.value = items[i][0];
    radio.checked = value === items[i][0];
    on(radio, "change", (function (v, r) {
      return function () { if (r.checked) fn(v); };
    })(items[i][0], radio));
    face = el("span", "kit-segment-face");
    face.appendChild(text(items[i][1]));
    item.appendChild(radio);
    item.appendChild(face);
    seg.appendChild(item);
  }
  box.appendChild(seg);
  return box;
}

function renderCompletions() {
  var c = card(L.completions);
  var stack = el("div", "kit-vstack");
  var note = el("span", "kit-field-note");
  note.appendChild(text(L.completionsNote));
  stack.appendChild(note);
  if (!state.completions.length) {
    var empty = el("span", "kit-caption");
    empty.appendChild(text(L.noCompletions));
    stack.appendChild(empty);
  } else {
    var i, line;
    for (i = 0; i < state.completions.length; i++) {
      line = el("div", "kit-caption");
      line.appendChild(text(state.completions[i]));
      stack.appendChild(line);
    }
  }
  c.body.appendChild(stack);
  return c;
}

function renderProfile(i) {
  var p = state.profiles[i];
  var trailing = el("span", "kit-card-trailing");
  var del = button("kit-btn kit-small kit-tint-danger", L.deleteProfile);
  trailing.appendChild(del);
  var c = card(p.name || L.newProfile, trailing);
  on(del, "click", function () {
    if (state.active === p.name) state.active = "";
    state.profiles.splice(i, 1);
    render();
  });
  var stack = el("div", "kit-vstack");
  var name = input("text", p.name);
  on(name, "input", function () {
    var prev = p.name;
    p.name = name.value;
    if (state.active === prev) state.active = p.name;
    var heads = c.getElementsByTagName("div");
    if (heads.length) {
      var h = heads[0], node;
      for (node = h.firstChild; node; node = node.nextSibling) {
        if (node.nodeType === 3) { node.nodeValue = p.name || L.newProfile; break; }
      }
    }
    syncActive();
  });
  stack.appendChild(field(L.name, "", name, "profiles." + i + ".name"));
  var url = input("text", p.base_url);
  on(url, "input", function () { p.base_url = url.value; });
  stack.appendChild(field(L.baseURL, L.baseNote, url, "profiles." + i + ".base_url"));
  var key = input("password", p.api_key);
  key.setAttribute("autocomplete", "off");
  on(key, "input", function () { p.api_key = key.value; });
  stack.appendChild(field(L.apiKey, "", key, "profiles." + i + ".api_key"));
  var proxy = input("text", p.proxy);
  on(proxy, "input", function () { p.proxy = proxy.value; });
  stack.appendChild(field(L.proxy, L.proxyNote, proxy, "profiles." + i + ".proxy"));
  var rd = input("text", p.reasoning_default);
  on(rd, "input", function () { p.reasoning_default = rd.value; });
  stack.appendChild(field(L.reasoningDef, L.reasoningNote, rd, "profiles." + i + ".reasoning_default"));
  var to = input("text", p.exec_timeout_sec);
  on(to, "input", function () { p.exec_timeout_sec = to.value; });
  stack.appendChild(field(L.timeout, L.timeoutNote, to, "profiles." + i + ".exec_timeout_sec"));
  stack.appendChild(renderModels(i));
  c.body.appendChild(stack);
  return c;
}

function renderModels(pi) {
  var p = state.profiles[pi];
  var box = el("div", "kit-vstack");
  var lab = el("span", "kit-field-label");
  lab.appendChild(text(L.models));
  box.appendChild(lab);
  if (!p.models.length) {
    var empty = el("span", "kit-caption");
    empty.appendChild(text(L.noModels));
    box.appendChild(empty);
  } else {
    var wrap = el("div", "kit-table-wrap");
    var table = el("table", "kit-table");
    var head = el("thead");
    var hr = el("tr");
    var cols = [L.id, L.modelName, L.reasoning, L.context];
    var c, th;
    for (c = 0; c < cols.length; c++) {
      th = el("th");
      th.appendChild(text(cols[c]));
      hr.appendChild(th);
    }
    th = el("th");
    th.setAttribute("title", L.tools);
    th.innerHTML = ICON_WRENCH;
    hr.appendChild(th);
    th = el("th");
    th.setAttribute("title", L.vision);
    th.innerHTML = ICON_EYE;
    hr.appendChild(th);
    hr.appendChild(el("th"));
    head.appendChild(hr);
    table.appendChild(head);
    var body = el("tbody");
    var j;
    for (j = 0; j < p.models.length; j++) body.appendChild(modelRow(pi, j));
    table.appendChild(body);
    wrap.appendChild(table);
    box.appendChild(wrap);
  }
  var add = button("kit-btn kit-small", L.addModel);
  on(add, "click", function () {
    p.models.push(emptyModel());
    render();
    focusByPath("profiles." + pi + ".models." + (p.models.length - 1) + ".id");
  });
  box.appendChild(add);
  return box;
}

function modelRow(pi, j) {
  var p = state.profiles[pi];
  var m = p.models[j];
  var tr = el("tr");
  function td(node, path) {
    var cell = el("td");
    if (path) node.setAttribute("data-path", path);
    cell.appendChild(node);
    tr.appendChild(cell);
    return node;
  }
  var id = input("text", m.id);
  id.className = "kit-field-input kit-small";
  on(id, "input", function () { m.id = id.value; });
  td(id, "profiles." + pi + ".models." + j + ".id");
  var name = input("text", m.name);
  name.className = "kit-field-input kit-small";
  on(name, "input", function () { m.name = name.value; });
  td(name, "profiles." + pi + ".models." + j + ".name");
  var rs = input("text", m.reasoning);
  rs.className = "kit-field-input kit-small";
  on(rs, "input", function () { m.reasoning = rs.value; });
  td(rs, "profiles." + pi + ".models." + j + ".reasoning");
  var ctx = input("text", m.context);
  ctx.className = "kit-field-input kit-small";
  on(ctx, "input", function () { m.context = ctx.value; });
  td(ctx, "profiles." + pi + ".models." + j + ".context");
  var tools = check(m.tools);
  on(tools.getElementsByTagName("input")[0], "change", function () { m.tools = this.checked; });
  td(tools, "profiles." + pi + ".models." + j + ".tools");
  var vision = check(m.vision);
  on(vision.getElementsByTagName("input")[0], "change", function () { m.vision = this.checked; });
  td(vision, "profiles." + pi + ".models." + j + ".vision");
  var actions = el("td", "kit-cell-actions");
  var row = el("span", "kit-hstack kit-gap-4");
  var up = button("kit-btn kit-small kit-borderless", "↑", L.up);
  var down = button("kit-btn kit-small kit-borderless", "↓", L.down);
  var rm = iconBtn("kit-btn kit-icon kit-small kit-borderless kit-tint-danger", ICON_TRASH, L.remove);
  if (j === 0) up.disabled = true;
  if (j === p.models.length - 1) down.disabled = true;
  on(up, "click", function () {
    if (j === 0) return;
    var tmp = p.models[j - 1];
    p.models[j - 1] = p.models[j];
    p.models[j] = tmp;
    render();
  });
  on(down, "click", function () {
    if (j === p.models.length - 1) return;
    var tmp = p.models[j + 1];
    p.models[j + 1] = p.models[j];
    p.models[j] = tmp;
    render();
  });
  on(rm, "click", function () {
    p.models.splice(j, 1);
    render();
  });
  var sw = el("label", "kit-check kit-switch");
  var swIn = el("input", "kit-check-native");
  swIn.type = "checkbox";
  swIn.checked = !!m.disabled;
  swIn.setAttribute("data-path", "profiles." + pi + ".models." + j + ".disabled");
  on(swIn, "change", function () { m.disabled = swIn.checked; });
  sw.appendChild(swIn);
  sw.appendChild(el("span", "kit-check-face"));
  sw.setAttribute("title", L.disabled);
  row.appendChild(up);
  row.appendChild(down);
  row.appendChild(rm);
  row.appendChild(sw);
  actions.appendChild(row);
  tr.appendChild(actions);
  return tr;
}

function setSaving(onFlag) {
  saving = onFlag;
  var b = document.getElementById("save");
  if (b) b.disabled = onFlag || !loaded;
}

function save(overwrite) {
  var errs, body;
  if (saving || !loaded) return;
  errs = validate();
  if (errs.length) {
    showErrors(errs);
    toast(L.badFields);
    return;
  }
  clearErrors();
  setSaving(true);
  body = JSON.stringify(payload(overwrite));
  xhr("POST", "/api/config", body, function (status, raw) {
    var data = {};
    setSaving(false);
    try { data = JSON.parse(raw || "{}"); } catch (e) { data = {}; }
    if (status === 409) {
      if (window.kit && kit.modal) kit.modal.open("conflict");
      return;
    }
    if (status === 400 && data.errors) {
      showErrors(data.errors);
      toast(L.badFields);
      return;
    }
    if (status >= 200 && status < 300) {
      window.location.reload();
      return;
    }
    toast((data && data.error) || L.saveFail);
  });
}

function discard() {
  if (saving) return;
  setSaving(true);
  xhr("POST", "/api/config/discard", "{}", function (status, raw) {
    setSaving(false);
    if (status >= 200 && status < 300) {
      window.location.reload();
      return;
    }
    toast(L.saveFail);
  });
}

function load() {
  xhr("GET", "/api/config", null, function (status, raw) {
    var data;
    if (status < 200 || status >= 300) {
      var page = document.getElementById("page");
      var banner = el("div", "kit-banner kit-tint-danger");
      var msg = L.loadFail;
      try {
        data = JSON.parse(raw || "{}");
        if (data.error) msg = data.error;
      } catch (e) { /* ответ не JSON */ }
      banner.appendChild(text(msg));
      page.appendChild(banner);
      return;
    }
    data = JSON.parse(raw);
    fromServer(data);
    loaded = true;
    document.getElementById("save").disabled = false;
    render();
  });
}

var ICON_WRENCH = '<svg viewBox="0 0 24 24" width="16" height="16"><path d="M14.7 6.3a4 4 0 0 0-5.4 5.4L4 17l3 3 5.3-5.3a4 4 0 0 0 5.4-5.4L15 12l-3-3 2.7-2.7z"/></svg>';
var ICON_EYE = '<svg viewBox="0 0 24 24" width="16" height="16"><path d="M2 12s4-6 10-6 10 6 10 6-4 6-10 6S2 12 2 12z"/><circle cx="12" cy="12" r="3"/></svg>';
var ICON_TRASH = '<svg viewBox="0 0 24 24" width="16" height="16"><path d="M4 7h16M9 7V4h6v3M7 7l1 13h8l1-13M10 11v6M14 11v6"/></svg>';

function iconBtn(cls, svg, title) {
  var b = el("button", cls);
  b.type = "button";
  b.setAttribute("title", title);
  if (title) b.setAttribute("aria-label", title);
  b.innerHTML = svg;
  return b;
}

function boot() {
  if (window.kit && kit.accent) kit.accent("4285F4");
  document.title = L.title;
  var title = document.getElementById("title");
  while (title.firstChild) title.removeChild(title.firstChild);
  title.appendChild(text(L.title));
  var saveBtn = document.getElementById("save");
  while (saveBtn.firstChild) saveBtn.removeChild(saveBtn.firstChild);
  saveBtn.appendChild(text(L.save));
  on(saveBtn, "click", function () { save(false); });
  document.getElementById("conflict-title").appendChild(text(L.conflictTitle));
  document.getElementById("conflict-text").appendChild(text(L.conflictBody));
  document.getElementById("conflict-keep").appendChild(text(L.keep));
  document.getElementById("conflict-drop").appendChild(text(L.drop));
  on(document.getElementById("conflict-keep"), "click", function () {
    if (window.kit && kit.modal) kit.modal.close("conflict");
    save(true);
  });
  on(document.getElementById("conflict-drop"), "click", function () {
    if (window.kit && kit.modal) kit.modal.close("conflict");
    discard();
  });
  load();
}

boot();
