const state = {
  mode: "dictate",
  listening: false,
  userStopped: true,
  expanded: false,
  pinned: true,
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
  },
};

const els = {
  micBtn: document.getElementById("micBtn"),
  micStatusText: document.getElementById("micStatusText"),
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
  settingsBtn: document.getElementById("settingsBtn"),
  outputEditor: document.getElementById("outputEditor"),
  resultLangBadge: document.getElementById("resultLangBadge"),
  resultSourceBadge: document.getElementById("resultSourceBadge"),
  translatedBadge: document.getElementById("translatedBadge"),
  typeNowBtn: document.getElementById("typeNowBtn"),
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
  els.aiProvider.value = state.settings.aiProvider || "";
  els.aiKey.value = state.settings.aiKey || "";
  els.aiModel.value = state.settings.aiModel || "";
}

function saveSettings() {
  state.settings.liveStream = els.liveStreamToggle.checked;
  state.settings.autoTranslate = els.autoTranslateToggle.checked;
  state.settings.fastPaste = els.fastPasteToggle.checked;
  state.settings.continuous = els.continuousToggle.checked;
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

function setExpanded(exp) {
  state.expanded = exp;
  document.body.classList.toggle("compact-mode", !exp);
  els.expandBtn.classList.toggle("active", exp);
  try {
    const maxH = Math.min(720, (window.screen?.availHeight || 760) - 56);
    if (exp) window.resizeTo(960, maxH);
    else window.resizeTo(760, 320);
  } catch {}
}

function setMode(mode) {
  state.mode = mode;
  document.querySelectorAll(".mode-tab").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.mode === mode);
  });
  els.codeLangGroup.style.opacity = mode === "code" ? "1" : "0.55";
  if (mode === "code" && !state.expanded) {
    setExpanded(true);
  }
}

async function refreshStatus() {
  try {
    const res = await fetch("/api/status");
    const data = await res.json();
    els.osBadge.textContent = `${data.os.toUpperCase()} (${data.arch})`;
    els.targetWindowBadge.textContent = data.activeWindow
      ? `Typing into: ${data.activeWindow}`
      : "Preview Only (Click Notepad / VS Code to type there)";
  } catch {}
}

function connectEvents() {
  const ev = new EventSource("/api/events");
  ev.addEventListener("toggle_mic", () => toggleListening());

  ev.addEventListener("native_interim", (e) => {
    const text = JSON.parse(e.data);
    els.liveInput.value = text;
    els.eqBars.classList.add("speaking");
  });

  ev.addEventListener("native_final", (e) => {
    const text = JSON.parse(e.data);
    els.liveInput.value = text;
    els.eqBars.classList.remove("speaking");
    enqueue(() => processTranscript(text, 0));
  });

  ev.addEventListener("native_error", (e) => {
    showToast(JSON.parse(e.data));
  });
}

function streamStableWords(interimText) {
  if (!state.settings.liveStream || !els.autoTypeToggle.checked || state.mode !== "dictate") return;
  if (!els.speechLangSelect.value.startsWith("en")) return;

  const words = interimText.trim().split(/\s+/).filter(Boolean);
  if (words.length < 2) {
    state.lastInterimWords = words;
    return;
  }

  // Stream words that stayed unchanged (leave trailing 1 word buffered for ASR accuracy).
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
    const chunk = words.slice(state.committedLiveWords, stableTo).join(" ") + " ";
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
  if (!state.settings.liveStream || state.mode !== "dictate" || !els.autoTypeToggle.checked) return;
  if (!els.speechLangSelect.value.startsWith("en")) return;

  // If user pauses for 400ms without Chrome firing isFinal yet, stream the buffered words immediately.
  state.silenceFlushTimer = setTimeout(() => {
    const text = state.pendingInterim.trim();
    if (!text) return;
    const words = text.split(/\s+/).filter(Boolean);
    if (words.length > state.committedLiveWords) {
      const chunk = words.slice(state.committedLiveWords).join(" ") + " ";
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
    const data = await res.json();
    const out = data.result;

    if (out.kind === "code") {
      if (!state.expanded) setExpanded(true);
      els.outputEditor.value = out.output;
      els.resultLangBadge.textContent = (out.detectedCodeLang || "code").toUpperCase();
    } else if (out.kind === "text") {
      els.outputEditor.value = els.outputEditor.value
        ? `${els.outputEditor.value.trimEnd()} ${out.output}`
        : out.output;
      els.resultLangBadge.textContent = "VOICE TYPE";
    } else {
      els.resultLangBadge.textContent = out.kind.toUpperCase();
      els.outputEditor.value = data.assistantMessage || out.output;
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
    showToast("Backend connection error");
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
  els.micBtn.classList.toggle("active", active);
  els.eqBars.classList.toggle("active", active);
  if (!active) els.eqBars.classList.remove("speaking");
  els.micStatusText.classList.toggle("listening", active);
  els.micStatusText.textContent = active
    ? (els.engineSelect.value === "native" ? "Listening (Offline)" : `Listening (${els.speechLangSelect.value})`)
    : "Ready";
}

function setProcessingVisual(processing) {
  if (processing) {
    els.micBtn.classList.remove("active");
    els.micBtn.classList.add("processing");
    els.eqBars.classList.remove("active");
    els.eqBars.classList.add("processing");
    els.micStatusText.classList.remove("listening");
    els.micStatusText.classList.add("processing");
    els.micStatusText.textContent = "Processing...";
  } else {
    els.micBtn.classList.remove("processing");
    els.eqBars.classList.remove("processing");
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

  rec.onspeechstart = () => {
    els.eqBars.classList.add("speaking");
  };

  rec.onspeechend = () => {
    els.eqBars.classList.remove("speaking");
  };

  rec.onresult = (event) => {
    els.eqBars.classList.add("speaking");
    let interim = "";
    for (let i = event.resultIndex; i < event.results.length; i++) {
      const res = event.results[i];
      if (res.isFinal) {
        clearTimeout(state.silenceFlushTimer);
        const finalText = res[0].transcript;
        els.liveInput.value = finalText;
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
      streamStableWords(interim);
      scheduleSilenceFlush();
    }
  };

  rec.onerror = (event) => {
    if (event.error === "not-allowed" || event.error === "service-not-allowed") {
      showToast("Microphone permission denied. Allow mic or use Windows Offline Speech.");
      stopListening();
      return;
    }
    if (event.error === "network") {
      showToast("Browser speech network unavailable — switching to Windows Offline Speech.");
      els.engineSelect.value = "native";
      stopListening();
      setTimeout(startListening, 150);
    }
    // For "no-speech" or "aborted", keep state.userStopped = false so onend restarts seamlessly.
  };

  rec.onend = () => {
    clearTimeout(state.silenceFlushTimer);
    // Flush any uncommitted interim speech before restarting so zero words are dropped!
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
        // Recreate a fresh SpeechRecognition instance so Chrome never gets stuck in InvalidStateError.
        state.recognition = createRecognition();
        if (state.recognition) {
          try {
            state.recognition.start();
          } catch {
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

  if (els.engineSelect.value === "native") {
    const res = await fetch("/api/native-speech/start", { method: "POST" });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      showToast(err.error || "Could not start Windows Offline Speech");
      state.userStopped = true;
      return;
    }
    setListeningVisual(true);
    return;
  }

  state.recognition = createRecognition();
  if (!state.recognition) {
    els.engineSelect.value = "native";
    return startListening();
  }
  try {
    state.recognition.start();
  } catch {}
}

function stopListening() {
  state.userStopped = true;
  clearTimeout(state.restartTimer);
  clearTimeout(state.silenceFlushTimer);
  setListeningVisual(false);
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

document.querySelectorAll(".mode-tab").forEach((btn) => {
  btn.addEventListener("click", () => setMode(btn.dataset.mode));
});

els.pinBtn.addEventListener("click", async () => {
  state.pinned = !state.pinned;
  els.pinBtn.classList.toggle("active", state.pinned);
  await fetch("/api/pin", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ pinned: state.pinned }),
  });
  showToast(state.pinned ? "Pinned on top of all windows" : "Unpinned");
});

els.expandBtn.addEventListener("click", () => setExpanded(!state.expanded));

els.speechLangSelect.addEventListener("change", () => {
  saveSettings();
  if (!state.userStopped && els.engineSelect.value === "browser") {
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
    enqueue(() => processTranscript(chip.dataset.prompt, 0));
  });
});

els.typeNowBtn.addEventListener("click", async () => {
  const text = els.outputEditor.value;
  if (!text) return;
  const res = await fetch("/api/type", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ text, fastPaste: state.settings.fastPaste }),
  });
  const data = await res.json();
  if (data.ok) showToast(`Typed into ${data.targetWindow || "active window"}`);
  else showToast(data.error || "Failed to type");
});

els.copyBtn.addEventListener("click", async () => {
  if (!els.outputEditor.value) return;
  await navigator.clipboard.writeText(els.outputEditor.value);
  showToast("Copied to clipboard");
});

els.clearBtn.addEventListener("click", () => {
  els.liveInput.value = "";
  els.outputEditor.value = "";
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
});

els.settingsBtn.addEventListener("click", () => els.settingsModal.classList.remove("hidden"));
els.closeSettingsBtn.addEventListener("click", () => els.settingsModal.classList.add("hidden"));
els.saveSettingsBtn.addEventListener("click", () => {
  saveSettings();
  els.settingsModal.classList.add("hidden");
  showToast("Preferences saved");
});

loadSettings();
setMode("dictate");
refreshStatus();
setInterval(refreshStatus, 1800);
connectEvents();
