const state = {
  mode: "dictate",
  listening: false,
  expanded: false,
  pinned: true,
  recognition: null,
  audioCtx: null,
  audioStream: null,
  meterRaf: null,
  committedLiveWords: 0,
  lastInterimWords: [],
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
  micMeter: document.getElementById("micMeter"),
  liveInput: document.getElementById("liveInput"),
  manualForm: document.getElementById("manualForm"),
  speechLangSelect: document.getElementById("speechLangSelect"),
  codeLangSelect: document.getElementById("codeLangSelect"),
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

function setExpanded(exp) {
  state.expanded = exp;
  document.body.classList.toggle("compact-mode", !exp);
  try {
    if (exp) window.resizeTo(940, 700);
    else window.resizeTo(660, 250);
  } catch {}
}

function setMode(mode) {
  state.mode = mode;
  document.querySelectorAll(".mode-tab").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.mode === mode);
  });
  els.codeLangSelect.style.opacity = mode === "code" ? "1" : "0.5";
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
      ? `Target: ${data.activeWindow}`
      : "Target: Click any app";
  } catch {}
}

function connectEvents() {
  const ev = new EventSource("/api/events");
  ev.addEventListener("toggle_mic", () => toggleListening());

  ev.addEventListener("native_interim", (e) => {
    const text = JSON.parse(e.data);
    els.liveInput.value = text;
  });

  ev.addEventListener("native_final", (e) => {
    const text = JSON.parse(e.data);
    els.liveInput.value = text;
    processTranscript(text);
  });

  ev.addEventListener("native_error", (e) => {
    showToast(JSON.parse(e.data));
  });
}

// Streams confirmed stable words instantly into the active OS window without waiting for phrase completion.
async function streamStableWords(interimText) {
  if (!state.settings.liveStream || !els.autoTypeToggle.checked || state.mode !== "dictate") return;
  if (!els.speechLangSelect.value.startsWith("en")) return;

  const words = interimText.trim().split(/\s+/).filter(Boolean);
  if (words.length < 2) {
    state.lastInterimWords = words;
    return;
  }

  // Commit words that stayed stable across updates (always leave the trailing 1 word uncommitted in case ASR refines it).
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
    fetch("/api/stream-type", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ text: chunk }),
    }).catch(() => {});
  }
  state.lastInterimWords = words;
}

async function processTranscript(transcript, alreadyStreamedWords = 0) {
  const clean = transcript.trim();
  if (!clean) return;

  // If part of this dictation phrase was already streamed live word-by-word, only send the remaining tail.
  let payloadText = clean;
  if (alreadyStreamedWords > 0 && state.mode === "dictate") {
    const words = clean.split(/\s+/).filter(Boolean);
    if (alreadyStreamedWords < words.length) {
      payloadText = words.slice(alreadyStreamedWords).join(" ");
    } else {
      return;
    }
  }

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

async function startMicMeter() {
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    state.audioStream = stream;
    const AudioCtx = window.AudioContext || window.webkitAudioContext;
    const ctx = new AudioCtx();
    state.audioCtx = ctx;
    const src = ctx.createMediaStreamSource(stream);
    const analyser = ctx.createAnalyser();
    analyser.fftSize = 128;
    src.connect(analyser);
    const buf = new Uint8Array(analyser.frequencyBinCount);

    const tick = () => {
      if (!state.listening) return;
      analyser.getByteFrequencyData(buf);
      let sum = 0;
      for (let i = 0; i < buf.length; i++) sum += buf[i];
      const pct = Math.min(100, Math.round((sum / buf.length) * 1.4));
      els.micMeter.style.width = `${pct}%`;
      state.meterRaf = requestAnimationFrame(tick);
    };
    tick();
  } catch {}
}

function stopMicMeter() {
  cancelAnimationFrame(state.meterRaf);
  els.micMeter.style.width = "0%";
  if (state.audioStream) {
    state.audioStream.getTracks().forEach((t) => t.stop());
    state.audioStream = null;
  }
  if (state.audioCtx) {
    state.audioCtx.close().catch(() => {});
    state.audioCtx = null;
  }
}

function initSpeechRecognition() {
  const SpeechRec = window.SpeechRecognition || window.webkitSpeechRecognition;
  if (!SpeechRec) return null;

  const rec = new SpeechRec();
  rec.interimResults = true;
  rec.continuous = true;
  rec.maxAlternatives = 1;

  rec.onstart = () => {
    state.listening = true;
    state.committedLiveWords = 0;
    state.lastInterimWords = [];
    els.micBtn.classList.add("active");
    els.micStatusText.textContent = `Listening (${els.speechLangSelect.value})`;
    els.micStatusText.classList.add("listening");
    startMicMeter();
  };

  rec.onresult = (event) => {
    let interim = "";
    for (let i = event.resultIndex; i < event.results.length; i++) {
      const res = event.results[i];
      if (res.isFinal) {
        const finalText = res[0].transcript;
        els.liveInput.value = finalText;
        const streamedSoFar = state.committedLiveWords;
        state.committedLiveWords = 0;
        state.lastInterimWords = [];
        processTranscript(finalText, streamedSoFar);
      } else {
        interim += res[0].transcript;
      }
    }
    if (interim) {
      // Instant 0ms update in the live box as you speak!
      els.liveInput.value = interim;
      streamStableWords(interim);
    }
  };

  rec.onerror = (event) => {
    if (event.error === "not-allowed" || event.error === "service-not-allowed") {
      showToast("Mic blocked — allow microphone or switch to Windows Offline Voice.");
      stopListening();
    } else if (event.error === "network") {
      showToast("Network speech unavailable — switching to Windows Offline Voice...");
      els.engineSelect.value = "native";
      stopListening();
      setTimeout(startListening, 200);
    }
  };

  rec.onend = () => {
    if (state.listening && state.settings.continuous && els.engineSelect.value === "browser") {
      try {
        rec.lang = els.speechLangSelect.value;
        rec.start();
        return;
      } catch {}
    }
    stopListening();
  };

  return rec;
}

async function startListening() {
  if (els.engineSelect.value === "native") {
    const res = await fetch("/api/native-speech/start", { method: "POST" });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      showToast(err.error || "Could not start Windows Offline Speech");
      return;
    }
    state.listening = true;
    els.micBtn.classList.add("active");
    els.micStatusText.textContent = "Listening (Windows Offline)";
    els.micStatusText.classList.add("listening");
    startMicMeter();
    return;
  }

  if (!state.recognition) state.recognition = initSpeechRecognition();
  if (!state.recognition) {
    els.engineSelect.value = "native";
    return startListening();
  }
  try {
    state.recognition.lang = els.speechLangSelect.value;
    state.recognition.start();
  } catch {}
}

async function stopListening() {
  state.listening = false;
  els.micBtn.classList.remove("active");
  els.micStatusText.textContent = "Ready";
  els.micStatusText.classList.remove("listening");
  stopMicMeter();
  if (state.recognition) {
    try { state.recognition.stop(); } catch {}
  }
  fetch("/api/native-speech/stop", { method: "POST" }).catch(() => {});
}

function toggleListening() {
  if (state.listening) stopListening();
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
  if (state.listening && els.engineSelect.value === "browser") {
    stopListening();
    setTimeout(startListening, 150);
  }
});

els.codeLangSelect.addEventListener("change", saveSettings);

els.engineSelect.addEventListener("change", () => {
  saveSettings();
  if (state.listening) {
    stopListening();
    setTimeout(startListening, 150);
  }
});

els.manualForm.addEventListener("submit", (e) => {
  e.preventDefault();
  const val = els.liveInput.value.trim();
  if (!val) return;
  processTranscript(val);
});

document.querySelectorAll(".chip").forEach((chip) => {
  chip.addEventListener("click", () => {
    if (chip.dataset.mode) setMode(chip.dataset.mode);
    else setMode("code");
    if (chip.dataset.lang) els.codeLangSelect.value = chip.dataset.lang;
    els.liveInput.value = chip.dataset.prompt;
    processTranscript(chip.dataset.prompt);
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
