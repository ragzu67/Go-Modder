let projectDirectory = "";
let projectID = "";
let projectWorkspace = "";
let parts = [];
let animation = {rotate:false,flames:false};
let activePart = "square";
let draggingPart = -1;
let selectedPart = -1;
let playtestFrame = 0;
let playtestPreviousTime = 0;
let playtestParts = [];
let dragSnapshot = null;
let propertyEditSnapshot = null;
let undoStack = [];
let redoStack = [];
let audioContext = null;
const form = document.querySelector("#create-form");
const status = document.querySelector("#status");
const details = document.querySelector("#details");
const buildButton = document.querySelector("#build");
const modeler = document.querySelector("#modeler");
const blenderImport = document.querySelector("#blender-import");
const gameSelect = document.querySelector("#game");
const customGame = document.querySelector("#custom-game");
const assistantMessages = [];
const assistantLog = document.querySelector("#assistant-messages");
const canvas = document.querySelector("#model-canvas");
const partsGroup = document.querySelector("#model-parts");
const partColors = {square:"#77e6b2",circle:"#73b7ff",triangle:"#ffbd69",connector:"#dc8bff",flame:"#ff762e"};

function captureModel() {
  return JSON.stringify({parts,animation});
}

function updateHistoryButtons() {
  document.querySelector("#undo-model").disabled = undoStack.length === 0;
  document.querySelector("#redo-model").disabled = redoStack.length === 0;
}

function recordHistorySnapshot(snapshot) {
  if (snapshot === captureModel()) return;
  undoStack.push(snapshot);
  if (undoStack.length > 100) undoStack.shift();
  redoStack = [];
  updateHistoryButtons();
}

function clearHistory() {
  undoStack = [];
  redoStack = [];
  updateHistoryButtons();
}

function restoreHistory(stackFrom, stackTo) {
  if (stackFrom.length === 0) return;
  stackTo.push(captureModel());
  const state = JSON.parse(stackFrom.pop());
  parts = state.parts;
  animation = state.animation;
  selectedPart = Math.min(selectedPart, parts.length - 1);
  updateAnimationControls();
  renderParts();
  stopPlaytest();
  updateHistoryButtons();
}

function playSound(effect) {
  if (!document.querySelector("#sound-effects").checked) return;
  const AudioContextType = window.AudioContext || window.webkitAudioContext;
  if (!AudioContextType) return;
  if (!audioContext) audioContext = new AudioContextType();
  if (audioContext.state !== "running") return;
  const settings = {
    place:[620,0.07,"sine"],
    remove:[190,0.11,"triangle"],
    undo:[430,0.08,"sine"],
    redo:[560,0.08,"sine"],
    play:[340,0.13,"sine"],
    impact:[110,0.12,"triangle"]
  }[effect];
  if (!settings) return;
  const [frequency,duration,waveform] = settings;
  const now = audioContext.currentTime;
  const oscillator = audioContext.createOscillator();
  const gain = audioContext.createGain();
  oscillator.type = waveform;
  oscillator.frequency.setValueAtTime(frequency, now);
  gain.gain.setValueAtTime(0.0001, now);
  gain.gain.linearRampToValueAtTime(0.045, now + 0.008);
  gain.gain.exponentialRampToValueAtTime(0.0001, now + duration);
  oscillator.connect(gain);
  gain.connect(audioContext.destination);
  oscillator.start(now);
  oscillator.stop(now + duration);
}

document.querySelector("#undo-model").addEventListener("click", () => {
  restoreHistory(undoStack, redoStack);
  playSound("undo");
});
document.querySelector("#redo-model").addEventListener("click", () => {
  restoreHistory(redoStack, undoStack);
  playSound("redo");
});
window.addEventListener("keydown", (event) => {
  const target = event.target;
  if (target instanceof HTMLElement && (target.isContentEditable || ["INPUT","TEXTAREA","SELECT"].includes(target.tagName))) return;
  const undo = (event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "z" && !event.shiftKey;
  const redo = (event.ctrlKey || event.metaKey) && ((event.key.toLowerCase() === "z" && event.shiftKey) || event.key.toLowerCase() === "y");
  if (modeler.hidden || (!undo && !redo)) return;
  event.preventDefault();
  if (undo) restoreHistory(undoStack, redoStack);
  else restoreHistory(redoStack, undoStack);
});

function beginPropertyEdit() {
  if (propertyEditSnapshot === null) propertyEditSnapshot = captureModel();
}

function finishPropertyEdit() {
  if (propertyEditSnapshot === null) return;
  recordHistorySnapshot(propertyEditSnapshot);
  propertyEditSnapshot = null;
}

for (const selector of ["#part-color", "#part-hardness"]) {
  const control = document.querySelector(selector);
  control.addEventListener("pointerdown", beginPropertyEdit);
  control.addEventListener("keydown", beginPropertyEdit);
  control.addEventListener("change", finishPropertyEdit);
}

function exampleCrate() {
  const crateParts = [];
  for (let y = 0; y < 3; y++) {
    for (let x = 0; x < 3; x++) {
      crateParts.push({
        type:"square",x:13+x,y:7+y,color:"#b87945",rotation:0,scale:1,
        hardness:70,anchored:false
      });
    }
  }
  return crateParts;
}

function updateSelectionControls() {
  const part = parts[selectedPart];
  document.querySelector("#part-color").disabled = !part;
  document.querySelector("#part-shadow").disabled = !part;
  document.querySelector("#texture-file").disabled = !part;
  document.querySelector("#remove-part").disabled = !part;
  document.querySelector("#part-scale").disabled = !part;
  document.querySelector("#part-rotation").disabled = !part;
  document.querySelector("#part-hardness").disabled = !part;
  document.querySelector("#part-anchored").disabled = !part;
  if (part) {
    document.querySelector("#part-color").value = part.color;
    document.querySelector("#part-shadow").checked = Boolean(part.shadow);
    document.querySelector("#part-scale").value = part.scale || 1;
    document.querySelector("#part-rotation").value = part.rotation || 0;
    document.querySelector("#part-hardness").value = part.hardness || 50;
    document.querySelector("#hardness-value").value = part.hardness || 50;
    document.querySelector("#part-anchored").checked = Boolean(part.anchored);
  }
}

function updateAnimationControls() {
  document.querySelector("#animate-rotation").checked = animation.rotate;
  document.querySelector("#animate-flames").checked = animation.flames;
}

function renderParts() {
  partsGroup.replaceChildren();
  parts.forEach((part, index) => {
    const group = document.createElementNS("http://www.w3.org/2000/svg", "g");
    group.dataset.index = index;
    const rotation = Number(part.rotation || 0);
    const scale = Number(part.scale || 1);
    group.setAttribute("transform", "translate(" + (part.x * 20 + 1) + " " + (part.y * 20 + 1) + ") translate(9 9) rotate(" + rotation + ") scale(" + scale + ") translate(-9 -9)");
    if (part.shadow) group.style.filter = "drop-shadow(2px 3px 2px #000)";
    const shapeName = part.type === "circle" ? "circle" : part.type === "triangle" ? "polygon" : part.type === "flame" ? "path" : "rect";
    const shape = document.createElementNS("http://www.w3.org/2000/svg", shapeName);
    shape.setAttribute("fill", part.color);
    shape.setAttribute("stroke", index === selectedPart ? "#ffffff" : "#11131a");
    shape.setAttribute("stroke-width", "2");
    if (part.type === "circle") {
      shape.setAttribute("cx", "9");
      shape.setAttribute("cy", "9");
      shape.setAttribute("r", "8");
    } else if (part.type === "triangle") {
      shape.setAttribute("points", "9,1 18,18 0,18");
    } else if (part.type === "flame") {
      shape.setAttribute("d", "M9 18 C3 14 7 10 8 5 C12 8 11 11 12 12 C15 9 14 5 15 3 C20 11 18 16 9 18 Z");
      shape.classList.add("flame-shape");
    } else {
      shape.setAttribute("x", "0");
      shape.setAttribute("y", part.type === "connector" ? "6" : "0");
      shape.setAttribute("width", "18");
      shape.setAttribute("height", part.type === "connector" ? "6" : "18");
      if (part.type === "connector") shape.setAttribute("rx", "3");
    }
    group.append(shape);
    if (part.image) {
      const image = document.createElementNS("http://www.w3.org/2000/svg", "image");
      image.setAttribute("x", "1");
      image.setAttribute("y", "1");
      image.setAttribute("width", "16");
      image.setAttribute("height", "16");
      image.setAttribute("preserveAspectRatio", "xMidYMid slice");
      image.setAttribute("href", "/api/texture/file?id=" + encodeURIComponent(projectID) + "&name=" + encodeURIComponent(part.image));
      group.append(image);
    }
    if (animation.flames && part.type !== "flame") {
      const flame = document.createElementNS("http://www.w3.org/2000/svg", "path");
      flame.setAttribute("d", "M7 3 C4 0 8 -1 8 -4 C12 -1 8 1 11 2 C13 -1 12 -3 14 -5 C17 0 15 3 12 4 Z");
      flame.setAttribute("fill", "#ff762e");
      flame.classList.add("flame-shape");
      group.append(flame);
    }
    partsGroup.append(group);
  });
  updateSelectionControls();
}

function animateParts(timestamp) {
  if (animation.rotate) {
    partsGroup.querySelectorAll("[data-index]").forEach((group) => {
      const part = parts[Number(group.dataset.index)];
      const rotation = Number(part.rotation || 0) + (timestamp / 10) % 360;
      const scale = Number(part.scale || 1);
      group.setAttribute("transform", "translate(" + (part.x * 20 + 1) + " " + (part.y * 20 + 1) + ") translate(9 9) rotate(" + rotation + ") scale(" + scale + ") translate(-9 -9)");
    });
  }
  requestAnimationFrame(animateParts);
}
requestAnimationFrame(animateParts);

function drawPlaytest() {
  const group = document.querySelector("#playtest-parts");
  group.replaceChildren();
  playtestParts.forEach((part, index) => {
    const object = document.createElementNS("http://www.w3.org/2000/svg", "g");
    const rotation = Number(part.rotation || 0) + (animation.rotate ? (performance.now() / 10) % 360 : 0);
    const scale = Number(part.scale || 1);
    object.setAttribute("transform", "translate(" + (part.x * 20 + 1) + " " + (part.y * 20 + 1) + ") translate(9 9) rotate(" + rotation + ") scale(" + scale + ") translate(-9 -9)");
    object.setAttribute("opacity", part.anchored ? "1" : "0.92");
    const shape = document.createElementNS("http://www.w3.org/2000/svg", part.type === "circle" ? "circle" : part.type === "triangle" ? "polygon" : part.type === "flame" ? "path" : "rect");
    shape.setAttribute("fill", part.color);
    shape.setAttribute("stroke", "#11131a");
    shape.setAttribute("stroke-width", "2");
    if (part.type === "circle") {
      shape.setAttribute("cx", "9");
      shape.setAttribute("cy", "9");
      shape.setAttribute("r", "8");
    } else if (part.type === "triangle") {
      shape.setAttribute("points", "9,1 18,18 0,18");
    } else if (part.type === "flame") {
      shape.setAttribute("d", "M9 18 C3 14 7 10 8 5 C12 8 11 11 12 12 C15 9 14 5 15 3 C20 11 18 16 9 18 Z");
      shape.classList.add("flame-shape");
    } else {
      shape.setAttribute("x", "0");
      shape.setAttribute("y", part.type === "connector" ? "6" : "0");
      shape.setAttribute("width", "18");
      shape.setAttribute("height", part.type === "connector" ? "6" : "18");
    }
    if (part.shadow) object.style.filter = "drop-shadow(2px 3px 2px #000)";
    object.append(shape);
    if (part.image) {
      const image = document.createElementNS("http://www.w3.org/2000/svg", "image");
      image.setAttribute("x", "1");
      image.setAttribute("y", "1");
      image.setAttribute("width", "16");
      image.setAttribute("height", "16");
      image.setAttribute("preserveAspectRatio", "xMidYMid slice");
      image.setAttribute("href", "/api/texture/file?id=" + encodeURIComponent(projectID) + "&name=" + encodeURIComponent(part.image));
      object.append(image);
    }
    const label = document.createElementNS("http://www.w3.org/2000/svg", "title");
    label.textContent = "Part " + (index + 1) + (part.anchored ? ", anchored" : ", hardness " + part.hardness);
    object.append(label);
    group.append(object);
  });
}

function stepPlaytest(timestamp) {
  if (!playtestFrame) return;
  const delta = Math.min((timestamp - (playtestPreviousTime || timestamp)) / 1000, 0.05);
  playtestPreviousTime = timestamp;
  const ordered = [...playtestParts].sort((a, b) => b.y - a.y);
  for (const part of ordered) {
    if (part.anchored) continue;
    part.velocity = (part.velocity || 0) + 32 * delta;
    const previousY = part.y;
    part.y += part.velocity * delta;
    const scale = Number(part.scale || 1);
    let impact = part.y >= 19 - scale;
    if (impact) part.y = 19 - scale;
    for (const support of playtestParts) {
      if (support === part || (part.x + scale <= support.x || support.x + Number(support.scale || 1) <= part.x)) continue;
      if (part.velocity > 0 && previousY + scale <= support.y && part.y + scale >= support.y) {
        part.y = support.y - scale;
        impact = true;
      }
    }
    if (impact) {
      if (Math.abs(part.velocity) > 1.5 && timestamp - (part.lastImpactSound || 0) > 350) {
        part.lastImpactSound = timestamp;
        playSound("impact");
      }
      part.velocity = -part.velocity * Math.max(0.03, Math.min(0.45, Number(part.hardness || 50) / 220));
      if (Math.abs(part.velocity) < 0.8) part.velocity = 0;
    }
  }
  drawPlaytest();
  playtestFrame = requestAnimationFrame(stepPlaytest);
}

function startPlaytest() {
  if (!parts.length) {
    status.textContent = "Add at least one part before starting a playtest.";
    return;
  }
  if (playtestFrame) cancelAnimationFrame(playtestFrame);
  playtestParts = parts.map((part) => ({...part,velocity:0}));
  document.querySelector("#playtest-panel").hidden = false;
  document.querySelector("#stop-playtest").disabled = false;
  document.querySelector("#play-playtest").disabled = true;
  playtestPreviousTime = 0;
  playtestFrame = requestAnimationFrame(stepPlaytest);
  playSound("play");
  status.textContent = "Playtest running.";
}

function stopPlaytest() {
  if (playtestFrame) cancelAnimationFrame(playtestFrame);
  playtestFrame = 0;
  playtestPreviousTime = 0;
  playtestParts = [];
  drawPlaytest();
  document.querySelector("#playtest-panel").hidden = true;
  document.querySelector("#stop-playtest").disabled = true;
  document.querySelector("#play-playtest").disabled = false;
}

gameSelect.addEventListener("change", () => {
  const isCustom = gameSelect.value === "custom";
  customGame.hidden = !isCustom;
  customGame.required = isCustom;
  if (!isCustom) customGame.value = "";
});

function appendChatMessage(role, content) {
  const message = document.createElement("div");
  message.className = "chat-message " + role;
  message.textContent = content;
  assistantLog.append(message);
  assistantLog.scrollTop = assistantLog.scrollHeight;
}

fetch("/api/assistant/status")
  .then((response) => response.json())
  .then((result) => {
    document.querySelector("#assistant-config").textContent = result.configured
      ? "AI connected (" + result.model + ")."
      : "Set GO_MODDER_AI_API_KEY and restart Go-Modder to enable AI chat.";
  })
  .catch(() => {
    document.querySelector("#assistant-config").textContent = "Could not check AI configuration.";
  });

document.querySelector("#assistant-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const question = document.querySelector("#assistant-question");
  const sendButton = document.querySelector("#assistant-send");
  const content = question.value.trim();
  if (!content) return;
  assistantMessages.push({role:"user",content});
  appendChatMessage("user", content);
  question.value = "";
  sendButton.disabled = true;
  try {
    const response = await fetch("/api/assistant", {
      method:"POST",
      headers:{"Content-Type":"application/json"},
      body:JSON.stringify({messages:assistantMessages.slice(-12)})
    });
    const result = await response.json();
    if (!response.ok) {
      appendChatMessage("assistant", result.error || "The assistant request failed.");
      return;
    }
    assistantMessages.push({role:"assistant",content:result.reply});
    if (assistantMessages.length > 12) assistantMessages.splice(0, assistantMessages.length - 12);
    appendChatMessage("assistant", result.reply);
  } catch (error) {
    appendChatMessage("assistant", "Could not reach the assistant: " + error.message);
  } finally {
    sendButton.disabled = false;
    question.focus();
  }
});

function snapPoint(event) {
  const point = new DOMPoint(event.clientX, event.clientY).matrixTransform(canvas.getScreenCTM().inverse());
  return {
    x: Math.max(0, Math.min(29, Math.floor(point.x / 20))),
    y: Math.max(0, Math.min(19, Math.floor(point.y / 20)))
  };
}

document.querySelector("#part-tools").addEventListener("click", (event) => {
  const button = event.target.closest("button[data-part]");
  if (!button) return;
  activePart = button.dataset.part;
  document.querySelectorAll("#part-tools [data-part]").forEach((item) => item.setAttribute("aria-pressed", item === button));
});

document.querySelector("#load-example").addEventListener("click", () => {
  const before = captureModel();
  parts = exampleCrate();
  selectedPart = 4;
  renderParts();
  recordHistorySnapshot(before);
  playSound("place");
  status.textContent = "Loaded the example crate.";
});
document.querySelector("#play-playtest").addEventListener("click", startPlaytest);
document.querySelector("#stop-playtest").addEventListener("click", () => {
  stopPlaytest();
  status.textContent = "Playtest stopped.";
});

canvas.addEventListener("pointerdown", (event) => {
  const group = event.target.closest("[data-index]");
  if (group) {
    draggingPart = Number(group.dataset.index);
    dragSnapshot = captureModel();
    selectedPart = draggingPart;
    updateSelectionControls();
    canvas.setPointerCapture(event.pointerId);
    event.preventDefault();
    return;
  }
  if (!activePart) return;
  const before = captureModel();
  const point = snapPoint(event);
  parts.push({type:activePart,x:point.x,y:point.y,color:partColors[activePart],scale:1,rotation:0,hardness:50,anchored:false});
  selectedPart = parts.length - 1;
  renderParts();
  recordHistorySnapshot(before);
  playSound("place");
});

canvas.addEventListener("pointermove", (event) => {
  if (draggingPart < 0) return;
  const point = snapPoint(event);
  parts[draggingPart].x = point.x;
  parts[draggingPart].y = point.y;
  renderParts();
});
function finishDrag() {
  draggingPart = -1;
  if (dragSnapshot === null) return;
  const changed = dragSnapshot !== captureModel();
  recordHistorySnapshot(dragSnapshot);
  dragSnapshot = null;
  if (changed) playSound("place");
}
canvas.addEventListener("pointerup", finishDrag);
canvas.addEventListener("pointercancel", finishDrag);
document.querySelector("#clear-model").addEventListener("click", () => {
  const before = captureModel();
  stopPlaytest();
  document.querySelector("#playtest-panel").hidden = true;
  parts = [];
  selectedPart = -1;
  renderParts();
  recordHistorySnapshot(before);
  playSound("remove");
});

document.querySelector("#part-color").addEventListener("input", (event) => {
  if (selectedPart < 0) return;
  beginPropertyEdit();
  parts[selectedPart].color = event.target.value;
  renderParts();
});
document.querySelector("#part-shadow").addEventListener("change", (event) => {
  if (selectedPart < 0) return;
  const before = captureModel();
  parts[selectedPart].shadow = event.target.checked;
  renderParts();
  recordHistorySnapshot(before);
});
document.querySelector("#part-scale").addEventListener("change", (event) => {
  if (selectedPart < 0) return;
  const scale = Number(event.target.value);
  if (!Number.isFinite(scale) || scale < 0.25 || scale > 4) {
    updateSelectionControls();
    return;
  }
  const before = captureModel();
  parts[selectedPart].scale = scale;
  renderParts();
  recordHistorySnapshot(before);
});
document.querySelector("#part-rotation").addEventListener("change", (event) => {
  if (selectedPart < 0) return;
  const rotation = Number(event.target.value);
  if (!Number.isInteger(rotation) || rotation < -360 || rotation > 360) {
    updateSelectionControls();
    return;
  }
  const before = captureModel();
  parts[selectedPart].rotation = rotation;
  renderParts();
  recordHistorySnapshot(before);
});
document.querySelector("#part-hardness").addEventListener("input", (event) => {
  if (selectedPart < 0) return;
  beginPropertyEdit();
  parts[selectedPart].hardness = Number(event.target.value);
  document.querySelector("#hardness-value").value = event.target.value;
});
document.querySelector("#part-anchored").addEventListener("change", (event) => {
  if (selectedPart < 0) return;
  const before = captureModel();
  parts[selectedPart].anchored = event.target.checked;
  renderParts();
  recordHistorySnapshot(before);
});
document.querySelector("#remove-part").addEventListener("click", () => {
  if (selectedPart < 0) return;
  const before = captureModel();
  parts.splice(selectedPart, 1);
  selectedPart = -1;
  renderParts();
  recordHistorySnapshot(before);
  playSound("remove");
});
document.querySelector("#animate-rotation").addEventListener("change", (event) => {
  const before = captureModel();
  animation.rotate = event.target.checked;
  recordHistorySnapshot(before);
});
document.querySelector("#animate-flames").addEventListener("change", (event) => {
  const before = captureModel();
  animation.flames = event.target.checked;
  renderParts();
  recordHistorySnapshot(before);
});

document.querySelector("#texture-file").addEventListener("change", async (event) => {
  const file = event.target.files[0];
  if (!file || selectedPart < 0) return;
  const data = new FormData();
  data.append("id", projectID);
  data.append("image", file);
  status.textContent = "Uploading texture...";
  const before = captureModel();
  try {
    const response = await fetch("/api/texture/import", {method:"POST",body:data});
    const result = await response.json();
    if (!response.ok) {
      status.textContent = result.error;
      return;
    }
    parts[selectedPart].image = result.filename;
    renderParts();
    recordHistorySnapshot(before);
    status.textContent = "Texture applied to selected part.";
  } catch (error) {
    status.textContent = "Could not upload texture: " + error.message;
  } finally {
    event.target.value = "";
  }
});

async function saveModel() {
  const response = await fetch("/api/model/save", {
    method:"POST",
    headers:{"Content-Type":"application/json"},
    body:JSON.stringify({id:projectID,parts,animation})
  });
  const result = await response.json();
  if (!response.ok) throw new Error(result.error || "Could not save model");
}

document.querySelector("#save-model").addEventListener("click", async () => {
  status.textContent = "Saving 2D model...";
  try {
    await saveModel();
    status.textContent = "2D model saved in workspace/2d/model.json.";
  } catch (error) {
    status.textContent = error.message;
  }
});

document.querySelector("#run-script").addEventListener("click", async () => {
  status.textContent = "Running script in the restricted sandbox...";
  const before = captureModel();
  try {
    const response = await fetch("/api/script/run", {
      method:"POST",
      headers:{"Content-Type":"application/json"},
      body:JSON.stringify({
        id:projectID,
        language:document.querySelector("#script-language").value,
        code:document.querySelector("#script-code").value
      })
    });
    const result = await response.json();
    if (!response.ok) {
      status.textContent = result.error;
      return;
    }
    parts = result.parts;
    animation = result.animation;
    updateAnimationControls();
    renderParts();
    recordHistorySnapshot(before);
    status.textContent = "Script ran and changes were saved to the project.";
  } catch (error) {
    status.textContent = "Could not run script: " + error.message;
  }
});

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const data = Object.fromEntries(new FormData(form));
  if (data.game === "custom") data.game = data.customGame;
  delete data.customGame;
  status.textContent = "Creating project...";
  try {
    const response = await fetch("/api/create", {
      method: "POST",
      headers: {"Content-Type":"application/json"},
      body: JSON.stringify(data)
    });
    const result = await response.json();
    if (!response.ok) {
      status.textContent = result.error;
      return;
    }
    projectDirectory = result.directory;
    projectID = result.id;
    projectWorkspace = result.workspace;
    buildButton.disabled = false;
    modeler.hidden = projectWorkspace !== "2d";
    blenderImport.hidden = projectWorkspace !== "3d";
    stopPlaytest();
    parts = projectWorkspace === "2d" ? exampleCrate() : [];
    animation = {rotate:false,flames:false};
    selectedPart = parts.length ? 4 : -1;
    clearHistory();
    updateAnimationControls();
    renderParts();
    status.textContent = "Workspace created.";
    details.textContent = JSON.stringify({
      name: result.name,
      game: result.game,
      workspace: result.workspace,
      directory: result.directory
    }, null, 2);
  } catch (error) {
    status.textContent = "Could not connect to Go-Modder: " + error.message;
  }
});

document.querySelector("#blender-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const fileInput = document.querySelector("#model-file");
  if (!fileInput.files.length || !projectID) return;
  const data = new FormData();
  data.append("id", projectID);
  data.append("model", fileInput.files[0]);
  status.textContent = "Importing Blender model...";
  try {
    const response = await fetch("/api/blender/import", {method:"POST",body:data});
    const result = await response.json();
    if (!response.ok) {
      status.textContent = result.error;
      return;
    }
    status.textContent = "Imported " + result.filename + ". Build the ZIP to download it with your mod.";
    fileInput.value = "";
  } catch (error) {
    status.textContent = "Could not import model: " + error.message;
  }
});

buildButton.addEventListener("click", async () => {
  status.textContent = "Building ZIP...";
  try {
    if (projectWorkspace === "2d") await saveModel();
    const response = await fetch("/api/build", {
      method:"POST",
      headers:{"Content-Type":"application/json"},
      body:JSON.stringify({directory:projectDirectory})
    });
    if (!response.ok) {
      const result = await response.json();
      status.textContent = result.error;
      return;
    }
    const blob = await response.blob();
    const disposition = response.headers.get("Content-Disposition") || "";
    const match = disposition.match(/filename="([^"]+)"/);
    const link = document.createElement("a");
    link.href = URL.createObjectURL(blob);
    link.download = match ? match[1] : "mod.zip";
    link.click();
    URL.revokeObjectURL(link.href);
    status.textContent = "ZIP downloaded.";
  } catch (error) {
    status.textContent = error.message;
  }
});
