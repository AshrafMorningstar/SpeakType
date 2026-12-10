const isAndroidApp = typeof window.SpeakTypeAndroid !== "undefined";

const state = {
  mode: "dictate",
  listening: false,
  userStopped: true,
  expanded: false,
  quickDrawerOpen: false,
  settingsOpen: false,
  pinned: true,
  lastCodeLang: "txt",
  recognition: null,
  restartTimer: null,
  silenceFlushTimer: null,
  pendingInterim: "",
  committedLiveWords: 0,
  lastInterimWords: [],
  sendQueue: Promise.resolve(),
  history: [],
  settings: {
    aiProvider: "",
    aiKey: "",
    aiModel: "",
    fastPaste: true,
    continuous: true,
    liveStream: true,
    autoTranslate: true,
    soundCue: true,
  },
};

const els = {
  micBtn: document.getElementById("micBtn"),
  stateDot: document.getElementById("stateDot"),
  miniTargetLabel: document.getElementById("miniTargetLabel"),
  micStatusText: document.getElementById("micStatusText"),
  miniLivePreview: document.getElementById("miniLivePreview"),
  quickLangBtn: document.getElementById("quickLangBtn"),
  quickLangTag: document.getElementById("quickLangTag"),
  quickModeTag: document.getElementById("quickModeTag"),
  quickDrawer: document.getElementById("quickDrawer"),
  closeQuickDrawerBtn: document.getElementById("closeQuickDrawerBtn"),
  eqBars: document.getElementById("eqBars"),
  liveInput: document.getElementById("liveInput"),
  manualForm: document.getElementById("manualForm"),
  speechLangSelect: document.getElementById("speechLangSelect"),
  codeLangSelect: document.getElementById("codeLangSelect"),
  codeLangGroup: document.getElementById("codeLangGroup"),
  engineSelect: document.getElementById("engineSelect"),
  autoTypeToggle: document.getElementById("autoTypeToggle"),
  targetWindowBadge: document.getElementById("targetWindowBadge"),
  pinBtn: document.getElementById("pinBtn"),
  expandBtn: document.getElementById("expandBtn"),
  closeBtn: document.getElementById("closeBtn"),
  settingsBtn: document.getElementById("settingsBtn"),
  outputEditor: document.getElementById("outputEditor"),
  resultLangBadge: document.getElementById("resultLangBadge"),
  resultSourceBadge: document.getElementById("resultSourceBadge"),
  translatedBadge: document.getElementById("translatedBadge"),
  typeNowBtn: document.getElementById("typeNowBtn"),
  saveFileBtn: document.getElementById("saveFileBtn"),
  copyBtn: document.getElementById("copyBtn"),
  clearBtn: document.getElementById("clearBtn"),
  quickCopyBtn: document.getElementById("quickCopyBtn"),
  quickClearBtn: document.getElementById("quickClearBtn"),
  historyStrip: document.getElementById("historyStrip"),
  osBadge: document.getElementById("osBadge"),
  settingsModal: document.getElementById("settingsModal"),
  closeSettingsBtn: document.getElementById("closeSettingsBtn"),
  saveSettingsBtn: document.getElementById("saveSettingsBtn"),
  liveStreamToggle: document.getElementById("liveStreamToggle"),
  autoTranslateToggle: document.getElementById("autoTranslateToggle"),
  fastPasteToggle: document.getElementById("fastPasteToggle"),
  continuousToggle: document.getElementById("continuousToggle"),
  soundCueToggle: document.getElementById("soundCueToggle"),
  aiProvider: document.getElementById("aiProvider"),
  aiKey: document.getElementById("aiKey"),
  aiModel: document.getElementById("aiModel"),
  toast: document.getElementById("toast"),
};

function loadSettings() {
  try {
    const saved = JSON.parse(localStorage.getItem("speaktype_settings") || "{}");
    Object.assign(state.settings, saved);
    if (saved.speechLang) els.speechLangSelect.value = saved.speechLang;
    if (saved.codeLang) els.codeLangSelect.value = saved.codeLang;
    if (saved.engine) els.engineSelect.value = saved.engine;
  } catch {}
  els.liveStreamToggle.checked = state.settings.liveStream !== false;
  els.autoTranslateToggle.checked = state.settings.autoTranslate !== false;
  els.fastPasteToggle.checked = state.settings.fastPaste !== false;
  els.continuousToggle.checked = state.settings.continuous !== false;
  els.soundCueToggle.checked = state.settings.soundCue !== false;
  els.aiProvider.value = state.settings.aiProvider || "";
  els.aiKey.value = state.settings.aiKey || "";
  els.aiModel.value = state.settings.aiModel || "";
  updateQuickTags();
}

function saveSettings() {
  state.settings.liveStream = els.liveStreamToggle.checked;
  state.settings.autoTranslate = els.autoTranslateToggle.checked;
  state.settings.fastPaste = els.fastPasteToggle.checked;
  state.settings.continuous = els.continuousToggle.checked;
  state.settings.soundCue = els.soundCueToggle.checked;
  state.settings.aiProvider = els.aiProvider.value;
  state.settings.aiKey = els.aiKey.value.trim();
  state.settings.aiModel = els.aiModel.value.trim();
  localStorage.setItem(
    "speaktype_settings",
    JSON.stringify({
      ...state.settings,
      speechLang: els.speechLangSelect.value,
      codeLang: els.codeLangSelect.value,
      engine: els.engineSelect.value,
    })
  );
  updateQuickTags();
}

function updateQuickTags() {
  els.quickLangTag.textContent = els.speechLangSelect.value.toUpperCase();
  const modeMap = { dictate: "TYPE", code: els.codeLangSelect.value.toUpperCase(), assistant: "CMD" };
  els.quickModeTag.textContent = modeMap[state.mode] || "TYPE";
}

function showToast(msg) {
  els.toast.textContent = msg;
  els.toast.classList.remove("hidden");
  clearTimeout(showToast._t);
  showToast._t = setTimeout(() => els.toast.classList.add("hidden"), 2200);
}

function enqueue(task) {
  state.sendQueue = state.sendQueue.then(task).catch(() => {});
  return state.sendQueue;
}

function syncWindowSize() {
  if (isAndroidApp) return;
  try {
    const maxH = Math.min(740, (window.screen?.availHeight || 780) - 52);
    if (state.expanded) {
      window.resizeTo(960, maxH);
    } else if (state.settingsOpen) {
      window.resizeTo(500, Math.min(580, maxH));
    } else if (state.quickDrawerOpen) {
      window.resizeTo(480, 445);
    } else {
      window.resizeTo(400, 245);
    }
  } catch {}
}

function playChime(isStart) {
  if (!state.settings.soundCue) return;
  try {
    const AudioCtx = window.AudioContext || window.webkitAudioContext;
    if (!AudioCtx) return;
    const ctx = new AudioCtx();
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.type = "sine";
    osc.frequency.setValueAtTime(isStart ? 660 : 440, ctx.currentTime);
    osc.frequency.exponentialRampToValueAtTime(isStart ? 880 : 330, ctx.currentTime + 0.08);
    gain.gain.setValueAtTime(0.05, ctx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.09);
    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start();
    osc.stop(ctx.currentTime + 0.1);
    setTimeout(() => ctx.close().catch(() => {}), 150);
  } catch {}
}

function setExpanded(exp) {
  state.expanded = exp;
  document.body.classList.toggle("mini-mode", !exp);
  els.expandBtn.classList.toggle("active", exp);
  if (exp) {
    state.quickDrawerOpen = true;
    els.quickDrawer.classList.remove("hidden");
  } else {
    state.quickDrawerOpen = false;
    els.quickDrawer.classList.add("hidden");
  }
  syncWindowSize();
}

function toggleQuickDrawer() {
  if (state.expanded) {
    setExpanded(false);
    return;
  }
  state.quickDrawerOpen = !state.quickDrawerOpen;
  els.quickDrawer.classList.toggle("hidden", !state.quickDrawerOpen);
  syncWindowSize();
}

function setMode(mode) {
  state.mode = mode;
  document.querySelectorAll(".mode-tab").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.mode === mode);
  });
  els.codeLangGroup.style.opacity = mode === "code" ? "1" : "0.55";
  updateQuickTags();
}

async function refreshStatus() {
  if (isAndroidApp) {
    els.osBadge.textContent = "ANDROID";
    els.miniTargetLabel.textContent = "Android Ready";
    els.targetWindowBadge.textContent = "Android Overlay / Clipboard Ready";
    return;
  }
  try {
    const res = await fetch("/api/status");
    const data = await res.json();
    els.osBadge.textContent = `${data.os.toUpperCase()} (${data.arch})`;
    if (data.activeWindow) {
      els.miniTargetLabel.textContent = data.activeWindow;
      els.targetWindowBadge.textContent = `Typing into: ${data.activeWindow}`;
    } else {
      els.miniTargetLabel.textContent = "Preview";
      els.targetWindowBadge.textContent = "Preview Only (Click Notepad / VS Code to type there)";
    }
  } catch {}
}

function connectEvents() {
  if (isAndroidApp) return;
  const ev = new EventSource("/api/events");
  ev.addEventListener("toggle_mic", () => toggleListening());

  ev.addEventListener("native_interim", (e) => {
    const text = JSON.parse(e.data);
    els.liveInput.value = text;
    els.miniLivePreview.textContent = text;
    els.eqBars.classList.add("speaking");
  });

  ev.addEventListener("native_final", (e) => {
    const text = JSON.parse(e.data);
    els.liveInput.value = text;
    els.miniLivePreview.textContent = text;
    els.eqBars.classList.remove("speaking");
    enqueue(() => processTranscript(text, 0));
  });

  ev.addEventListener("native_error", (e) => {
    showToast(JSON.parse(e.data));
  });
}

// Called from native Android SpeechRecognizer bridge
window.onAndroidSpeechResult = function (text, isFinal) {
  els.liveInput.value = text;
  els.miniLivePreview.textContent = text;
  if (isFinal) {
    enqueue(() => processTranscript(text, 0));
  }
};

window.onAndroidSpeechState = function (active, msg) {
  state.userStopped = !active;
  setListeningVisual(active);
  if (msg) showToast(msg);
};

const COMMAND_PREFIXES = new Set([
  "open", "launch", "google", "search", "undo", "redo", "delete",
  "select", "copy", "paste", "cut", "save", "press", "hit", "volume",
  "increase", "decrease", "mute", "take", "screenshot", "lock", "what", "tell", "toggle", "comment",
]);

function applyInlinePunctuation(chunk) {
  return chunk
    .replace(/\bcomma\b/gi, ",")
    .replace(/\b(period|full stop)\b/gi, ".")
    .replace(/\bquestion mark\b/gi, "?")
    .replace(/\bexclamation (mark|point)\b/gi, "!")
    .replace(/\b(new line|next line)\b/gi, "\n")
    .replace(/\s+([.,?!])/g, "$1");
}

function streamStableWords(interimText) {
  if (isAndroidApp || !state.settings.liveStream || !els.autoTypeToggle.checked || state.mode !== "dictate") return;
  if (!els.speechLangSelect.value.startsWith("en")) return;

  const words = interimText.trim().split(/\s+/).filter(Boolean);
  if (words.length < 2) {
    state.lastInterimWords = words;
    return;
  }
  // Hold off streaming if the phrase starts with a voice command keyword so commands never type into docs.
  if (state.committedLiveWords === 0 && COMMAND_PREFIXES.has(words[0].toLowerCase())) {
    state.lastInterimWords = words;
    return;
  }

  const safeLimit = words.length - 1;
  let stableTo = state.committedLiveWords;
  for (let i = state.committedLiveWords; i < safeLimit; i++) {
    if (state.lastInterimWords[i] && state.lastInterimWords[i] === words[i]) {
      stableTo = i + 1;
    } else {
      break;
    }
  }

  if (stableTo > state.committedLiveWords) {
    const chunk = applyInlinePunctuation(words.slice(state.committedLiveWords, stableTo).join(" ")) + " ";
    state.committedLiveWords = stableTo;
    enqueue(() =>
      fetch("/api/stream-type", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ text: chunk }),
      })
    );
  }
  state.lastInterimWords = words;
}

function scheduleSilenceFlush() {
  clearTimeout(state.silenceFlushTimer);
  if (isAndroidApp || !state.settings.liveStream || state.mode !== "dictate" || !els.autoTypeToggle.checked) return;
  if (!els.speechLangSelect.value.startsWith("en")) return;

  state.silenceFlushTimer = setTimeout(() => {
    const text = state.pendingInterim.trim();
    if (!text) return;
    const words = text.split(/\s+/).filter(Boolean);
    if (state.committedLiveWords === 0 && words.length > 0 && COMMAND_PREFIXES.has(words[0].toLowerCase())) {
      return;
    }
    if (words.length > state.committedLiveWords) {
      const chunk = applyInlinePunctuation(words.slice(state.committedLiveWords).join(" ")) + " ";
      state.committedLiveWords = words.length;
      enqueue(() =>
        fetch("/api/stream-type", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ text: chunk }),
        })
      );
    }
  }, 400);
}

async function translateAndroidIfNeeded(text, speechLang) {
  if (!state.settings.autoTranslate || !speechLang || speechLang.toLowerCase().startsWith("en")) {
    return { text, translatedFrom: "" };
  }
  try {
    const base = speechLang.split("-")[0];
    const url = `https://api.mymemory.translated.net/get?q=${encodeURIComponent(text)}&langpair=${encodeURIComponent(base)}|en`;
    const res = await fetch(url);
    const json = await res.json();
    const t = json?.responseData?.translatedText?.trim();
    if (t) return { text: t, translatedFrom: speechLang };
  } catch {}
  return { text, translatedFrom: "" };
}

async function processTranscript(transcript, alreadyStreamedWords = 0) {
  const clean = transcript.trim();
  if (!clean) return;

  let payloadText = clean;
  if (alreadyStreamedWords > 0 && state.mode === "dictate") {
    const words = clean.split(/\s+/).filter(Boolean);
    if (alreadyStreamedWords < words.length) {
      payloadText = words.slice(alreadyStreamedWords).join(" ");
    } else {
      return;
    }
  }

  setProcessingVisual(true);
  try {
    let data;
    if (isAndroidApp) {
      const tr = await translateAndroidIfNeeded(payloadText, els.speechLangSelect.value);
      const raw = window.SpeakTypeAndroid.processTranscript(
        tr.text,
        els.speechLangSelect.value,
        state.mode,
        els.codeLangSelect.value,
        els.autoTypeToggle.checked
      );
      data = JSON.parse(raw);
      if (tr.translatedFrom && data?.result) {
        data.result.translatedFrom = tr.translatedFrom;
      }
    } else {
      const res = await fetch("/api/process", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          transcript: payloadText,
          speechLang: els.speechLangSelect.value,
          mode: state.mode,
          codeLang: els.codeLangSelect.value,
          autoType: els.autoTypeToggle.checked,
          fastPaste: state.settings.fastPaste,
          autoTranslate: state.settings.autoTranslate,
          isStreamTail: alreadyStreamedWords > 0,
          aiProvider: state.settings.aiProvider,
          aiKey: state.settings.aiKey,
          aiModel: state.settings.aiModel,
        }),
      });
      data = await res.json();
    }

    const out = data.result;
    if (out.kind === "code") {
      if (!state.expanded) setExpanded(true);
      state.lastCodeLang = out.detectedCodeLang || "txt";
      els.outputEditor.value = out.output;
      els.resultLangBadge.textContent = state.lastCodeLang.toUpperCase();
      els.miniLivePreview.textContent = `Generated ${state.lastCodeLang.toUpperCase()} code`;
    } else if (out.kind === "text") {
      els.outputEditor.value = els.outputEditor.value
        ? `${els.outputEditor.value.trimEnd()} ${out.output}`
        : out.output;
      els.resultLangBadge.textContent = "VOICE TYPE";
      els.miniLivePreview.textContent = out.output;
    } else {
      els.resultLangBadge.textContent = out.kind.toUpperCase();
      els.outputEditor.value = data.assistantMessage || out.output;
      els.miniLivePreview.textContent = data.assistantMessage || out.output;
    }

    els.resultSourceBadge.textContent = out.source || "builtin-engine";
    if (out.translatedFrom) {
      els.translatedBadge.textContent = `Translated: ${out.translatedFrom}`;
      els.translatedBadge.classList.remove("hidden");
    } else {
      els.translatedBadge.classList.add("hidden");
    }

    if (data.error) showToast(data.error);
    else if (data.assistantMessage) showToast(data.assistantMessage);

    addHistory(clean, els.outputEditor.value);
  } catch {
    showToast("Processing error");
  } finally {
    setProcessingVisual(false);
  }
}

function addHistory(prompt, output) {
  state.history.unshift({ prompt, output });
  if (state.history.length > 8) state.history.pop();
  els.historyStrip.innerHTML = "";
  state.history.forEach((item) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "history-item";
    b.textContent = item.prompt;
    b.onclick = () => { els.outputEditor.value = item.output; };
    els.historyStrip.appendChild(b);
  });
}

function setListeningVisual(active) {
  state.listening = active;
  els.micBtn.classList.remove("processing");
  els.eqBars.classList.remove("processing");
  els.micStatusText.classList.remove("processing");
  els.stateDot.classList.remove("processing");

  els.micBtn.classList.toggle("active", active);
  els.eqBars.classList.toggle("active", active);
  els.stateDot.classList.toggle("listening", active);
  if (!active) els.eqBars.classList.remove("speaking");
  els.micStatusText.classList.toggle("listening", active);
  els.micStatusText.textContent = active
    ? (els.engineSelect.value === "native" ? "Listening" : els.speechLangSelect.value)
    : "Ready";
}

function setProcessingVisual(processing) {
  if (processing) {
    els.micBtn.classList.remove("active");
    els.micBtn.classList.add("processing");
    els.eqBars.classList.remove("active");
    els.eqBars.classList.add("processing");
    els.stateDot.classList.remove("listening");
    els.stateDot.classList.add("processing");
    els.micStatusText.classList.remove("listening");
    els.micStatusText.classList.add("processing");
    els.micStatusText.textContent = "Processing...";
  } else {
    els.micBtn.classList.remove("processing");
    els.eqBars.classList.remove("processing");
    els.stateDot.classList.remove("processing");
    els.micStatusText.classList.remove("processing");
    setListeningVisual(!state.userStopped);
  }
}

function createRecognition() {
  const SpeechRec = window.SpeechRecognition || window.webkitSpeechRecognition;
  if (!SpeechRec) return null;

  const rec = new SpeechRec();
  rec.interimResults = true;
  rec.continuous = true;
  rec.maxAlternatives = 1;
  rec.lang = els.speechLangSelect.value;

  rec.onstart = () => {
    state.committedLiveWords = 0;
    state.lastInterimWords = [];
    state.pendingInterim = "";
    setListeningVisual(true);
  };

  rec.onspeechstart = () => { els.eqBars.classList.add("speaking"); };
  rec.onspeechend = () => { els.eqBars.classList.remove("speaking"); };

  rec.onresult = (event) => {
    els.eqBars.classList.add("speaking");
    let interim = "";
    for (let i = event.resultIndex; i < event.results.length; i++) {
      const res = event.results[i];
      if (res.isFinal) {
        clearTimeout(state.silenceFlushTimer);
        const finalText = res[0].transcript;
        els.liveInput.value = finalText;
        els.miniLivePreview.textContent = finalText;
        const streamed = state.committedLiveWords;
        state.committedLiveWords = 0;
        state.lastInterimWords = [];
        state.pendingInterim = "";
        enqueue(() => processTranscript(finalText, streamed));
      } else {
        interim += res[0].transcript;
      }
    }
    if (interim) {
      state.pendingInterim = interim;
      els.liveInput.value = interim;
      els.miniLivePreview.textContent = interim;
      streamStableWords(interim);
      scheduleSilenceFlush();
    }
  };

  rec.onerror = (event) => {
    if (event.error === "not-allowed" || event.error === "service-not-allowed") {
      showToast("Microphone permission denied.");
      stopListening();
      return;
    }
    if (event.error === "network") {
      showToast("Switching to Offline Speech...");
      els.engineSelect.value = "native";
      stopListening();
      setTimeout(startListening, 150);
    }
  };

  rec.onend = () => {
    clearTimeout(state.silenceFlushTimer);
    if (state.pendingInterim.trim()) {
      const leftover = state.pendingInterim.trim();
      const streamed = state.committedLiveWords;
      state.pendingInterim = "";
      state.committedLiveWords = 0;
      state.lastInterimWords = [];
      enqueue(() => processTranscript(leftover, streamed));
    }

    if (!state.userStopped && state.settings.continuous && els.engineSelect.value === "browser") {
      clearTimeout(state.restartTimer);
      state.restartTimer = setTimeout(() => {
        if (state.userStopped) return;
        state.recognition = createRecognition();
        if (state.recognition) {
          try { state.recognition.start(); }
          catch {
            setTimeout(() => {
              if (!state.userStopped && state.recognition) {
                try { state.recognition.start(); } catch {}
              }
            }, 250);
          }
        }
      }, 60);
      return;
    }

    setListeningVisual(false);
  };

  return rec;
}

async function startListening() {
  state.userStopped = false;
  clearTimeout(state.restartTimer);

  if (isAndroidApp) {
    playChime(true);
    window.SpeakTypeAndroid.startListening(els.speechLangSelect.value);
    setListeningVisual(true);
    return;
  }

  if (els.engineSelect.value === "native") {
    const res = await fetch("/api/native-speech/start", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ lang: els.speechLangSelect.value }),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      showToast(err.error || "Could not start Offline Speech");
      state.userStopped = true;
      return;
    }
    playChime(true);
    setListeningVisual(true);
    return;
  }

  state.recognition = createRecognition();
  if (!state.recognition) {
    els.engineSelect.value = "native";
    return startListening();
  }
  try {
    playChime(true);
    state.recognition.start();
  } catch {}
}

function stopListening() {
  const wasActive = !state.userStopped;
  state.userStopped = true;
  clearTimeout(state.restartTimer);
  clearTimeout(state.silenceFlushTimer);
  setListeningVisual(false);
  if (wasActive) playChime(false);
  if (isAndroidApp) {
    window.SpeakTypeAndroid.stopListening();
    return;
  }
  if (state.recognition) {
    try { state.recognition.stop(); } catch {}
  }
  fetch("/api/native-speech/stop", { method: "POST" }).catch(() => {});
}

function toggleListening() {
  if (!state.userStopped || state.listening) stopListening();
  else startListening();
}

// Event bindings
els.micBtn.addEventListener("click", toggleListening);
els.quickLangBtn.addEventListener("click", toggleQuickDrawer);
els.closeQuickDrawerBtn.addEventListener("click", toggleQuickDrawer);

document.querySelectorAll(".mode-tab").forEach((btn) => {
  btn.addEventListener("click", () => setMode(btn.dataset.mode));
});

els.pinBtn.addEventListener("click", async () => {
  if (isAndroidApp) {
    if (typeof window.SpeakTypeAndroid.toggleFloatingBubbleConfig === "function") {
      window.SpeakTypeAndroid.toggleFloatingBubbleConfig(
        els.speechLangSelect.value,
        state.mode,
        els.codeLangSelect.value
      );
    } else {
      window.SpeakTypeAndroid.toggleFloatingBubble();
    }
    return;
  }
  state.pinned = !state.pinned;
  els.pinBtn.classList.toggle("active", state.pinned);
  await fetch("/api/pin", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ pinned: state.pinned }),
  });
  showToast(state.pinned ? "Always on Top" : "Unpinned");
});

els.expandBtn.addEventListener("click", () => setExpanded(!state.expanded));

els.closeBtn.addEventListener("click", () => {
  if (state.expanded) {
    setExpanded(false);
    return;
  }
  if (!isAndroidApp) window.close();
});

els.speechLangSelect.addEventListener("change", () => {
  saveSettings();
  if (!state.userStopped && (isAndroidApp || els.engineSelect.value === "browser")) {
    stopListening();
    setTimeout(startListening, 120);
  }
});

els.codeLangSelect.addEventListener("change", saveSettings);

els.engineSelect.addEventListener("change", () => {
  saveSettings();
  if (!state.userStopped) {
    stopListening();
    setTimeout(startListening, 120);
  }
});

els.manualForm.addEventListener("submit", (e) => {
  e.preventDefault();
  const val = els.liveInput.value.trim();
  if (!val) return;
  enqueue(() => processTranscript(val, 0));
});

document.querySelectorAll(".chip").forEach((chip) => {
  chip.addEventListener("click", () => {
    if (chip.dataset.mode) setMode(chip.dataset.mode);
    else setMode("code");
    if (chip.dataset.lang) els.codeLangSelect.value = chip.dataset.lang;
    els.liveInput.value = chip.dataset.prompt;
    els.miniLivePreview.textContent = chip.dataset.prompt;
    enqueue(() => processTranscript(chip.dataset.prompt, 0));
  });
});

els.typeNowBtn.addEventListener("click", async () => {
  const text = els.outputEditor.value;
  if (!text) return;
  if (isAndroidApp) {
    window.SpeakTypeAndroid.copyText(text);
    showToast("Copied for Android paste");
    return;
  }
  const res = await fetch("/api/type", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ text, fastPaste: state.settings.fastPaste }),
  });
  const data = await res.json();
  if (data.ok) showToast(`Typed into ${data.targetWindow || "active window"}`);
  else showToast(data.error || "Failed to type");
});

els.saveFileBtn.addEventListener("click", () => {
  const content = els.outputEditor.value;
  if (!content) return;
  const extMap = {
    html: "html", webapp: "html", css: "css", javascript: "js",
    typescript: "ts", python: "py", go: "go", rust: "rs",
    java: "java", cpp: "cpp", sql: "sql", shell: "sh",
  };
  const ext = extMap[state.lastCodeLang] || "txt";
  const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = `speaktype-output.${ext}`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  showToast(`Saved speaktype-output.${ext}`);
});

document.querySelectorAll("[data-shortcut]").forEach((btn) => {
  btn.addEventListener("click", async () => {
    if (isAndroidApp) {
      showToast("Desktop shortcut mode only");
      return;
    }
    const action = btn.dataset.shortcut;
    await fetch("/api/shortcut", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action }),
    });
  });
});

els.copyBtn.addEventListener("click", async () => {
  if (!els.outputEditor.value) return;
  await navigator.clipboard.writeText(els.outputEditor.value);
  showToast("Copied to clipboard");
});

els.clearBtn.addEventListener("click", () => {
  els.liveInput.value = "";
  els.outputEditor.value = "";
  els.miniLivePreview.textContent = "Tap mic or Ctrl+Alt+V to talk...";
});

els.quickCopyBtn.addEventListener("click", async () => {
  const val = els.outputEditor.value || els.liveInput.value;
  if (!val) return;
  await navigator.clipboard.writeText(val);
  showToast("Copied to clipboard");
});

els.quickClearBtn.addEventListener("click", () => {
  els.liveInput.value = "";
  els.outputEditor.value = "";
  els.miniLivePreview.textContent = "Tap mic or Ctrl+Alt+V to talk...";
});

function openSettings() {
  state.settingsOpen = true;
  els.settingsModal.classList.remove("hidden");
  syncWindowSize();
}

function closeSettings() {
  state.settingsOpen = false;
  els.settingsModal.classList.add("hidden");
  syncWindowSize();
}

els.settingsBtn.addEventListener("click", openSettings);
els.closeSettingsBtn.addEventListener("click", closeSettings);
els.saveSettingsBtn.addEventListener("click", () => {
  saveSettings();
  closeSettings();
  showToast("Preferences saved");
});

loadSettings();
setMode("dictate");
refreshStatus();
if (!isAndroidApp) {
  setInterval(refreshStatus, 1800);
  connectEvents();
}
