/* 拼豆底稿生成器 - 前端逻辑 */
'use strict';

const state = {
  imageBase64: null,
  grid: null, n: 0, m: 0,
  colorCounts: {}, totalCount: 0,
  initialGridColors: [], excludedColors: [],
  palette: [],            // 全量色板 [{key, hex}]
  selectedPalette: null,  // Set(hex) 自定义色板选择；null=全选
  tool: 'none',           // none | paint | erase | replace
  replaceSource: null,
  focus: { active: false, completed: new Set(), color: null, startTime: null, timerId: null },
  busy: false,
};

const $ = id => document.getElementById(id);
const TRANSPARENT_KEY = 'ERASE';

/* ================= 上传 ================= */
const dropZone = $('dropZone'), fileInput = $('fileInput');
dropZone.onclick = () => fileInput.click();
dropZone.ondragover = e => { e.preventDefault(); dropZone.classList.add('dragover'); };
dropZone.ondragleave = () => dropZone.classList.remove('dragover');
dropZone.ondrop = e => {
  e.preventDefault(); dropZone.classList.remove('dragover');
  if (e.dataTransfer.files[0]) loadFile(e.dataTransfer.files[0]);
};
fileInput.onchange = () => { if (fileInput.files[0]) loadFile(fileInput.files[0]); };

function loadFile(file) {
  if (file.name.toLowerCase().endsWith('.csv')) {
    importCsv(file);
    return;
  }
  const reader = new FileReader();
  reader.onload = () => {
    openCropModal(reader.result);
  };
  reader.readAsDataURL(file);
}

/* ================= 图片裁剪 ================= */
const cropState = { img: null, dragging: false, startX: 0, startY: 0, rect: null };

function openCropModal(dataUrl) {
  const img = new Image();
  img.onload = () => {
    cropState.img = img;
    cropState.rect = null;
    const canvas = $('cropCanvas');
    // 限制显示宽度
    const maxW = Math.min(640, window.innerWidth * 0.85);
    const scale = Math.min(1, maxW / img.width);
    canvas.width = Math.round(img.width * scale);
    canvas.height = Math.round(img.height * scale);
    canvas._scale = scale;
    drawCrop();
    $('cropModal').classList.remove('hidden');
  };
  img.src = dataUrl;
}

function drawCrop() {
  const canvas = $('cropCanvas'), ctx = canvas.getContext('2d');
  ctx.drawImage(cropState.img, 0, 0, canvas.width, canvas.height);
  if (cropState.rect) {
    const { x, y, w, h } = cropState.rect;
    // 遮罩
    ctx.fillStyle = 'rgba(0,0,0,.45)';
    ctx.fillRect(0, 0, canvas.width, y);
    ctx.fillRect(0, y + h, canvas.width, canvas.height - y - h);
    ctx.fillRect(0, y, x, h);
    ctx.fillRect(x + w, y, canvas.width - x - w, h);
    // 选框
    ctx.strokeStyle = '#4f46e5';
    ctx.lineWidth = 2;
    ctx.strokeRect(x, y, w, h);
  }
}

function cropPos(e) {
  const canvas = $('cropCanvas');
  const rect = canvas.getBoundingClientRect();
  return {
    x: Math.max(0, Math.min(canvas.width, (e.clientX - rect.left) * (canvas.width / rect.width))),
    y: Math.max(0, Math.min(canvas.height, (e.clientY - rect.top) * (canvas.height / rect.height))),
  };
}

$('cropCanvas').addEventListener('mousedown', e => {
  const p = cropPos(e);
  cropState.dragging = true;
  cropState.startX = p.x; cropState.startY = p.y;
  cropState.rect = { x: p.x, y: p.y, w: 0, h: 0 };
});
$('cropCanvas').addEventListener('mousemove', e => {
  if (!cropState.dragging) return;
  const p = cropPos(e);
  cropState.rect = {
    x: Math.min(cropState.startX, p.x),
    y: Math.min(cropState.startY, p.y),
    w: Math.abs(p.x - cropState.startX),
    h: Math.abs(p.y - cropState.startY),
  };
  drawCrop();
});
window.addEventListener('mouseup', () => { cropState.dragging = false; });
// 触屏支持
$('cropCanvas').addEventListener('touchstart', e => {
  e.preventDefault();
  const t = e.touches[0];
  const p = cropPos(t);
  cropState.dragging = true;
  cropState.startX = p.x; cropState.startY = p.y;
  cropState.rect = { x: p.x, y: p.y, w: 0, h: 0 };
}, { passive: false });
$('cropCanvas').addEventListener('touchmove', e => {
  e.preventDefault();
  if (!cropState.dragging) return;
  const p = cropPos(e.touches[0]);
  cropState.rect = {
    x: Math.min(cropState.startX, p.x),
    y: Math.min(cropState.startY, p.y),
    w: Math.abs(p.x - cropState.startX),
    h: Math.abs(p.y - cropState.startY),
  };
  drawCrop();
}, { passive: false });
$('cropCanvas').addEventListener('touchend', () => { cropState.dragging = false; });

function confirmCrop() {
  const img = cropState.img, canvas = $('cropCanvas');
  const scale = canvas._scale || 1;
  let sx = 0, sy = 0, sw = img.width, sh = img.height;
  if (cropState.rect && cropState.rect.w > 5 && cropState.rect.h > 5) {
    sx = cropState.rect.x / scale;
    sy = cropState.rect.y / scale;
    sw = cropState.rect.w / scale;
    sh = cropState.rect.h / scale;
  }
  // 裁剪并输出 data URL
  const out = document.createElement('canvas');
  out.width = Math.round(sw);
  out.height = Math.round(sh);
  out.getContext('2d').drawImage(img, sx, sy, sw, sh, 0, 0, out.width, out.height);
  state.imageBase64 = out.toDataURL('image/png');
  closeModal('cropModal');
  $('controlPanel').classList.remove('hidden');
  $('resultPanel').classList.remove('hidden');
  $('focusPanel').classList.add('hidden');
  state.focus.active = false;
  process();
}

$('cropConfirmBtn').onclick = confirmCrop;
$('cropBtn').onclick = () => {
  if (state.imageBase64) openCropModal(state.imageBase64);
  else alert('请先导入图片');
};

/* ================= CSV 导入 ================= */
async function importCsv(file) {
  const text = await file.text();
  const lines = text.trim().split(/\r?\n/);
  if (!lines.length) { alert('CSV 文件为空'); return; }
  const m = lines.length;
  const firstRow = lines[0].split(',');
  const n = firstRow.length;
  const grid = [];
  for (let j = 0; j < m; j++) {
    const cells = lines[j].split(',');
    if (cells.length !== n) { alert(`第 ${j + 1} 行列数不匹配`); return; }
    const row = [];
    for (let i = 0; i < n; i++) {
      const v = cells[i].trim();
      if (v === 'TRANSPARENT' || v === '') {
        row.push({ key: TRANSPARENT_KEY, color: '#FFFFFF', isExternal: true });
      } else if (/^#[0-9A-Fa-f]{6}$/.test(v)) {
        row.push({ key: v.toUpperCase(), color: v.toUpperCase(), isExternal: false });
      } else {
        alert(`第 ${j + 1} 行第 ${i + 1} 列颜色无效: ${v}`); return;
      }
    }
    grid.push(row);
  }
  state.grid = grid; state.n = n; state.m = m;
  state.imageBase64 = null;
  state.initialGridColors = [...new Set(grid.flat().filter(c => !c.isExternal).map(c => c.color))];
  state.excludedColors = [];
  recalcStatsLocal();
  $('controlPanel').classList.remove('hidden');
  $('resultPanel').classList.remove('hidden');
  $('focusPanel').classList.add('hidden');
  drawPreview();
  renderStatsList();
}

/* ================= 参数 ================= */
$('granularity').oninput = e => $('granularityVal').textContent = e.target.value;
$('threshold').oninput = e => $('thresholdVal').textContent = e.target.value;
$('reprocessBtn').onclick = () => process();
$('mode').onchange = () => process();
$('colorSystem').onchange = () => {
  state.excludedColors = [];
  if (state.grid) { recalcStatsLocal(); renderStatsList(); drawPreview(); }
};

/* ================= 像素化 ================= */
async function process() {
  if (!state.imageBase64 || state.busy) return;
  state.busy = true;
  $('statusMsg').textContent = '处理中...';
  $('statusMsg').classList.remove('hidden');
  try {
    const resp = await fetch('/api/pixelate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        imageBase64: state.imageBase64,
        granularity: +$('granularity').value,
        threshold: +$('threshold').value,
        mode: $('mode').value,
        colorSystem: $('colorSystem').value,
        paletteHexes: state.selectedPalette ? [...state.selectedPalette] : null,
      }),
    });
    const data = await resp.json();
    if (data.error) { alert(data.error); return; }
    applyGridResponse(data);
  } catch (err) {
    alert('处理失败: ' + err.message);
  } finally {
    state.busy = false;
  }
}

function applyGridResponse(data) {
  state.grid = data.grid; state.n = data.n; state.m = data.m;
  state.colorCounts = data.colorCounts; state.totalCount = data.totalCount;
  state.initialGridColors = [...new Set(data.grid.flat()
    .filter(c => !c.isExternal && c.key !== TRANSPARENT_KEY).map(c => c.color))];
  state.excludedColors = [];
  drawPreview();
  renderStatsList();
  $('statusMsg').classList.add('hidden');
}

function recalcStatsLocal() {
  const counts = {};
  let total = 0;
  for (const row of state.grid) {
    for (const cell of row) {
      if (cell.isExternal || cell.key === TRANSPARENT_KEY) continue;
      const hex = cell.color.toUpperCase();
      counts[hex] = counts[hex] || { count: 0, color: hex };
      counts[hex].count++;
      total++;
    }
  }
  state.colorCounts = counts;
  state.totalCount = total;
}

/* ================= 预览绘制 ================= */
function drawPreview() {
  if (!state.grid) return;
  const canvas = $('previewCanvas');
  const cellSize = Math.max(4, Math.floor(640 / state.n));
  canvas.width = state.n * cellSize;
  canvas.height = state.m * cellSize;
  const ctx = canvas.getContext('2d');
  ctx.fillStyle = '#e5e7eb';
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  for (let j = 0; j < state.m; j++) {
    for (let i = 0; i < state.n; i++) {
      const cell = state.grid[j][i];
      if (cell.isExternal) continue;
      ctx.fillStyle = cell.color;
      ctx.fillRect(i * cellSize, j * cellSize, cellSize, cellSize);
    }
  }
  canvas._cellSize = cellSize;
}

/* 悬停 tooltip */
const previewCanvas = $('previewCanvas'), tooltip = $('tooltip');
previewCanvas.addEventListener('mousemove', e => {
  if (!state.grid || !previewCanvas._cellSize) return;
  const rect = previewCanvas.getBoundingClientRect();
  const i = Math.floor((e.clientX - rect.left) / previewCanvas._cellSize);
  const j = Math.floor((e.clientY - rect.top) / previewCanvas._cellSize);
  if (i < 0 || i >= state.n || j < 0 || j >= state.m) { tooltip.classList.add('hidden'); return; }
  const cell = state.grid[j][i];
  if (cell.isExternal) { tooltip.classList.add('hidden'); return; }
  tooltip.textContent = `${cell.key} ${cell.color}`;
  tooltip.classList.remove('hidden');
  const wrap = previewCanvas.parentElement;
  const wrapRect = wrap.getBoundingClientRect();
  tooltip.style.left = (e.clientX - wrapRect.left + 12) + 'px';
  tooltip.style.top = (e.clientY - wrapRect.top + 12) + 'px';
});
previewCanvas.addEventListener('mouseleave', () => tooltip.classList.add('hidden'));

/* ================= 统计列表 / 去杂色 ================= */
function renderStatsList() {
  const ul = $('statsList');
  ul.innerHTML = '';
  $('totalInfo').textContent = `总计: ${state.totalCount} 颗`;
  const keys = Object.keys(state.colorCounts).sort();
  for (const hex of keys) {
    const cc = state.colorCounts[hex];
    const li = document.createElement('li');
    if (state.excludedColors.includes(hex)) li.classList.add('excluded');
    li.innerHTML = `<span class="swatch" style="background:${hex}"></span>
      <span>${hex}</span><span style="color:#999">x${cc.count}</span>`;
    li.onclick = () => toggleExclude(hex);
    ul.appendChild(li);
  }
}

async function toggleExclude(hex) {
  const idx = state.excludedColors.indexOf(hex);
  if (idx >= 0) {
    state.excludedColors.splice(idx, 1);
    await process();  // 恢复 = 完整重映射
    return;
  }
  const resp = await fetch('/api/remap', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      grid: state.grid,
      initialGridColors: state.initialGridColors,
      excludedColors: state.excludedColors,
      excludeHex: hex,
      colorSystem: $('colorSystem').value,
    }),
  });
  const data = await resp.json();
  if (data.error) { alert(data.error); return; }
  state.excludedColors.push(hex);
  state.grid = data.grid;
  state.colorCounts = data.colorCounts;
  state.totalCount = data.totalCount;
  drawPreview();
  renderStatsList();
}

/* ================= 一键去背景 ================= */
$('removeBgBtn').onclick = async () => {
  const resp = await fetch('/api/remove-background', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ grid: state.grid, colorSystem: $('colorSystem').value }),
  });
  const data = await resp.json();
  if (data.error) { alert(data.error); return; }
  state.grid = data.grid;
  state.colorCounts = data.colorCounts;
  state.totalCount = data.totalCount;
  drawPreview();
  renderStatsList();
};

/* ================= 手动编辑 ================= */
const toolBtns = { none: $('toolNone'), paint: $('toolPaint'), erase: $('toolErase'), replace: $('toolReplace') };
function setTool(tool) {
  state.tool = tool;
  for (const [k, btn] of Object.entries(toolBtns)) btn.classList.toggle('active', k === tool);
  $('replaceSourceWrap').style.display = tool === 'replace' ? '' : 'none';
  $('replaceTargetWrap').style.display = tool === 'replace' ? '' : 'none';
  $('replaceApplyBtn').style.display = tool === 'replace' ? '' : 'none';
  $('paintRow').style.display = (tool === 'paint' || tool === 'replace') ? '' : 'none';
  if (tool !== 'replace') { state.replaceSource = null; $('replaceSource').value = ''; }
}
toolBtns.none.onclick = () => setTool('none');
toolBtns.paint.onclick = () => setTool('paint');
toolBtns.erase.onclick = () => setTool('erase');
toolBtns.replace.onclick = () => setTool('replace');
setTool('none');

previewCanvas.addEventListener('click', async e => {
  if (!state.grid || state.tool === 'none') return;
  const rect = previewCanvas.getBoundingClientRect();
  const i = Math.floor((e.clientX - rect.left) / previewCanvas._cellSize);
  const j = Math.floor((e.clientY - rect.top) / previewCanvas._cellSize);
  if (i < 0 || i >= state.n || j < 0 || j >= state.m) return;

  if (state.tool === 'paint') {
    const hex = $('paintColor').value.toUpperCase();
    const key = lookupKey(hex) || hex;
    state.grid[j][i] = { key, color: hex, isExternal: false };
    recalcStatsLocal(); drawPreview(); renderStatsList();
  } else if (state.tool === 'erase') {
    await floodFillErase(i, j);
  } else if (state.tool === 'replace') {
    if (!state.replaceSource) {
      state.replaceSource = state.grid[j][i].color.toUpperCase();
      $('replaceSource').value = state.replaceSource;
    }
  }
});

function lookupKey(hex) {
  const pc = state.palette.find(p => p.hex.toUpperCase() === hex);
  return pc ? pc.key : null;
}

/* 橡皮擦：洪水填充擦除连通区域（前端实现，与参考项目一致） */
async function floodFillErase(startI, startJ) {
  const target = state.grid[startJ][startI];
  if (target.isExternal) return;
  const visited = Array.from({ length: state.m }, () => new Array(state.n).fill(false));
  const stack = [[startI, startJ]];
  while (stack.length) {
    const [i, j] = stack.pop();
    if (i < 0 || i >= state.n || j < 0 || j >= state.m || visited[j][i]) continue;
    const cell = state.grid[j][i];
    if (cell.isExternal || cell.color !== target.color) continue;
    visited[j][i] = true;
    state.grid[j][i] = { key: TRANSPARENT_KEY, color: '#FFFFFF', isExternal: true };
    stack.push([i - 1, j], [i + 1, j], [i, j - 1], [i, j + 1]);
  }
  recalcStatsLocal(); drawPreview(); renderStatsList();
}

/* 颜色替换 */
$('replaceApplyBtn').onclick = async () => {
  if (!state.replaceSource) { alert('请先点击画布选取源颜色'); return; }
  const target = $('replaceTarget').value.toUpperCase();
  const targetKey = lookupKey(target) || target;
  let count = 0;
  for (let j = 0; j < state.m; j++) {
    for (let i = 0; i < state.n; i++) {
      const cell = state.grid[j][i];
      if (!cell.isExternal && cell.color.toUpperCase() === state.replaceSource) {
        state.grid[j][i] = { key: targetKey, color: target, isExternal: false };
        count++;
      }
    }
  }
  state.replaceSource = null;
  $('replaceSource').value = '';
  recalcStatsLocal(); drawPreview(); renderStatsList();
  alert(`已替换 ${count} 格`);
};

/* ================= 色板管理 ================= */
async function loadPalette() {
  const system = $('colorSystem').value;
  const resp = await fetch(`/api/palette?system=${encodeURIComponent(system)}`);
  const data = await resp.json();
  state.palette = data.colors;
  // 恢复本地保存的色板选择（仅保留当前色板中存在的 hex）
  const saved = loadPaletteSelections();
  if (saved) {
    const valid = new Set(state.palette.map(p => p.hex).filter(h => saved.has(h)));
    state.selectedPalette = valid.size > 0 ? valid : null;
  } else {
    state.selectedPalette = null;
  }
  renderPaletteList();
}

function renderPaletteList() {
  const list = $('paletteList');
  list.innerHTML = '';
  const sel = state.selectedPalette;
  let count = 0;
  for (const pc of state.palette) {
    const checked = !sel || sel.has(pc.hex);
    if (checked) count++;
    const item = document.createElement('label');
    item.className = 'palette-item' + (checked ? '' : ' unchecked');
    item.innerHTML = `<input type="checkbox" ${checked ? 'checked' : ''}>
      <span class="swatch" style="background:${pc.hex}"></span><span>${pc.key}</span>`;
    item.querySelector('input').onchange = e => {
      if (!state.selectedPalette) state.selectedPalette = new Set(state.palette.map(p => p.hex));
      if (e.target.checked) state.selectedPalette.add(pc.hex);
      else state.selectedPalette.delete(pc.hex);
      item.classList.toggle('unchecked', !e.target.checked);
      updatePaletteCount();
      savePaletteSelections();
    };
    list.appendChild(item);
  }
  updatePaletteCount(count);
}

function updatePaletteCount(n) {
  if (n === undefined) {
    n = state.selectedPalette ? state.selectedPalette.size : state.palette.length;
  }
  $('paletteCount').textContent = `(${n} 色)`;
}

$('paletteAllBtn').onclick = () => { state.selectedPalette = null; renderPaletteList(); savePaletteSelections(); };
$('paletteNoneBtn').onclick = () => {
  state.selectedPalette = new Set();
  renderPaletteList();
  savePaletteSelections();
};
$('paletteSaveBtn').onclick = () => {
  if (state.selectedPalette && state.selectedPalette.size === 0) {
    alert('至少选择一种颜色'); return;
  }
  savePaletteSelections();
  if (state.imageBase64) process();
  else alert('色板已保存，导入图片后生效');
};

$('colorSystem').addEventListener('change', loadPalette);

/* ================= CSV 导出 ================= */
$('downloadCsvBtn').onclick = () => {
  if (!state.grid) return;
  const lines = [];
  for (let j = 0; j < state.m; j++) {
    const row = [];
    for (let i = 0; i < state.n; i++) {
      const cell = state.grid[j][i];
      row.push(cell.isExternal ? 'TRANSPARENT' : cell.color);
    }
    lines.push(row.join(','));
  }
  const blob = new Blob([lines.join('\n')], { type: 'text/csv;charset=utf-8;' });
  downloadBlob(blob, `bead-pattern-${state.n}x${state.m}-${$('colorSystem').value}.csv`);
};

/* ================= 下载图纸 / 统计图 ================= */
$('downloadPatternBtn').onclick = () => downloadPattern();

async function downloadPattern() {
  if (!state.grid) return;
  const resp = await fetch('/api/pattern', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      grid: state.grid,
      colorCounts: state.colorCounts,
      totalCount: state.totalCount,
      colorSystem: $('colorSystem').value,
      options: downloadOptions,
    }),
  });
  downloadBlob(await resp.blob(), `bead-pattern-${state.n}x${state.m}.png`);
}

$('downloadStatsBtn').onclick = async () => {
  const resp = await fetch('/api/stats', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ colorCounts: state.colorCounts, totalCount: state.totalCount, colorSystem: $('colorSystem').value }),
  });
  downloadBlob(await resp.blob(), 'bead-stats.png');
};

function downloadBlob(blob, filename) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url; a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

/* ================= 专心拼豆 ================= */
let focusEnterBtn = null;
// 在预览面板 actions 中动态加入"专心拼豆"按钮
(function () {
  const btn = document.createElement('button');
  btn.className = 'btn secondary';
  btn.textContent = '专心拼豆';
  btn.onclick = enterFocusMode;
  document.querySelector('#resultPanel .actions').appendChild(btn);
  focusEnterBtn = btn;
})();

function enterFocusMode() {
  if (!state.grid) return;
  state.focus.active = true;
  state.focus.completed = new Set();
  state.focus.startTime = Date.now();
  $('resultPanel').classList.add('hidden');
  $('controlPanel').classList.add('hidden');
  $('uploadPanel').classList.add('hidden');
  $('focusPanel').classList.remove('hidden');

  // 填充颜色下拉（按数量降序）
  const sel = $('focusColor');
  sel.innerHTML = '';
  const entries = Object.entries(state.colorCounts).sort((a, b) => b[1].count - a[1].count);
  for (const [hex, cc] of entries) {
    const opt = document.createElement('option');
    opt.value = hex;
    opt.textContent = `${hex} (剩 ${cc.count})`;
    sel.appendChild(opt);
  }
  sel.onchange = () => drawFocusCanvas();
  drawFocusCanvas();

  state.focus.timerId = setInterval(updateFocusTimer, 1000);
  updateFocusTimer();
}

function exitFocusMode() {
  state.focus.active = false;
  clearInterval(state.focus.timerId);
  $('focusPanel').classList.add('hidden');
  $('uploadPanel').classList.remove('hidden');
  $('controlPanel').classList.remove('hidden');
  $('resultPanel').classList.remove('hidden');
}

$('focusExitBtn').onclick = exitFocusMode;

function updateFocusTimer() {
  const sec = Math.floor((Date.now() - state.focus.startTime) / 1000);
  const mm = String(Math.floor(sec / 60)).padStart(2, '0');
  const ss = String(sec % 60).padStart(2, '0');
  $('focusTimer').textContent = `${mm}:${ss}`;
}

function drawFocusCanvas() {
  const canvas = $('focusCanvas');
  const cellSize = Math.max(8, Math.floor(640 / state.n));
  canvas.width = state.n * cellSize;
  canvas.height = state.m * cellSize;
  const ctx = canvas.getContext('2d');
  const current = $('focusColor').value;
  ctx.fillStyle = '#f0f0f0';
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  for (let j = 0; j < state.m; j++) {
    for (let i = 0; i < state.n; i++) {
      const cell = state.grid[j][i];
      if (cell.isExternal) continue;
      const done = state.focus.completed.has(`${i},${j}`);
      if (done) {
        ctx.fillStyle = cell.color;
        ctx.fillRect(i * cellSize, j * cellSize, cellSize, cellSize);
      } else if (cell.color === current) {
        // 当前颜色：高亮显示
        ctx.fillStyle = cell.color;
        ctx.fillRect(i * cellSize, j * cellSize, cellSize, cellSize);
        ctx.strokeStyle = '#4f46e5';
        ctx.lineWidth = 1;
        ctx.strokeRect(i * cellSize + .5, j * cellSize + .5, cellSize - 1, cellSize - 1);
      } else {
        // 其他颜色：灰色占位
        ctx.fillStyle = '#d1d5db';
        ctx.fillRect(i * cellSize, j * cellSize, cellSize, cellSize);
      }
    }
  }
  canvas._cellSize = cellSize;
  updateFocusProgress();
}

function updateFocusProgress() {
  const current = $('focusColor').value;
  let total = 0, done = 0;
  for (let j = 0; j < state.m; j++) {
    for (let i = 0; i < state.n; i++) {
      const cell = state.grid[j][i];
      if (cell.isExternal) continue;
      total++;
      if (state.focus.completed.has(`${i},${j}`)) done++;
    }
  }
  $('focusProgress').textContent = `${done} / ${total}`;
  // 更新下拉中的剩余数
  const sel = $('focusColor');
  for (const opt of sel.options) {
    const hex = opt.value;
    let remain = 0;
    for (let j = 0; j < state.m; j++) {
      for (let i = 0; i < state.n; i++) {
        const cell = state.grid[j][i];
        if (!cell.isExternal && cell.color === hex && !state.focus.completed.has(`${i},${j}`)) remain++;
      }
    }
    opt.textContent = `${hex} (剩 ${remain})`;
  }
}

$('focusCanvas').addEventListener('click', e => {
  if (!state.focus.active) return;
  const canvas = $('focusCanvas');
  const rect = canvas.getBoundingClientRect();
  const i = Math.floor((e.clientX - rect.left) / canvas._cellSize);
  const j = Math.floor((e.clientY - rect.top) / canvas._cellSize);
  if (i < 0 || i >= state.n || j < 0 || j >= state.m) return;
  const cell = state.grid[j][i];
  if (cell.isExternal || cell.color !== $('focusColor').value) return;
  // 点击当前颜色的格子：洪水填充标记整个连通区域完成
  markRegionComplete(i, j);
  drawFocusCanvas();
});

function markRegionComplete(startI, startJ) {
  const target = state.grid[startJ][startI].color;
  const visited = Array.from({ length: state.m }, () => new Array(state.n).fill(false));
  const stack = [[startI, startJ]];
  while (stack.length) {
    const [i, j] = stack.pop();
    if (i < 0 || i >= state.n || j < 0 || j >= state.m || visited[j][i]) continue;
    const cell = state.grid[j][i];
    if (cell.isExternal || cell.color !== target) continue;
    visited[j][i] = true;
    state.focus.completed.add(`${i},${j}`);
    stack.push([i - 1, j], [i + 1, j], [i, j - 1], [i, j + 1]);
  }
}

/* ================= 弹窗通用 ================= */
function closeModal(id) { $(id).classList.add('hidden'); }
document.querySelectorAll('[data-close]').forEach(el => {
  el.addEventListener('click', () => closeModal(el.dataset.close));
});
// 点击遮罩关闭
document.querySelectorAll('.modal').forEach(m => {
  m.addEventListener('click', e => { if (e.target === m) m.classList.add('hidden'); });
});

/* ================= AI 优化 ================= */
const aiState = { optimizedDataUrl: null };

$('aiOptimizeBtn').onclick = () => {
  if (!state.imageBase64) { alert('请先导入图片'); return; }
  aiState.optimizedDataUrl = null;
  $('aiPreviewRow').classList.add('hidden');
  $('aiUseBtn').classList.add('hidden');
  $('aiProgressWrap').classList.add('hidden');
  $('aiProgressBar').style.width = '0';
  $('aiStatus').textContent = '';
  $('aiPreviewBefore').src = state.imageBase64;
  $('aiModal').classList.remove('hidden');
};

$('aiStartBtn').onclick = async () => {
  if (state.busy) return;
  state.busy = true;
  $('aiStartBtn').disabled = true;
  $('aiProgressWrap').classList.remove('hidden');
  setProgress(15);
  $('aiStatus').textContent = '提交任务中...';
  try {
    const resp = await fetch('/api/ai-optimize', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        imageBase64: state.imageBase64,
        prompt: $('aiPrompt').value.trim(),
      }),
    });
    setProgress(60);
    $('aiStatus').textContent = 'AI 生成中，请耐心等待（最长 3 分钟）...';
    const data = await resp.json();
    if (data.error) throw new Error(data.error);

    setProgress(85);
    // data URL（后端 base64 兜底）直接使用；http(s) URL 走代理下载避免跨域
    if (data.imageUrl.startsWith('data:')) {
      aiState.optimizedDataUrl = data.imageUrl;
    } else {
      $('aiStatus').textContent = '下载优化结果...';
      const fetchResp = await fetch('/api/fetch-image', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url: data.imageUrl }),
      });
      const fetchData = await fetchResp.json();
      if (fetchData.error) throw new Error(fetchData.error);
      aiState.optimizedDataUrl = fetchData.dataUrl;
    }

    $('aiPreviewAfter').src = aiState.optimizedDataUrl;
    $('aiPreviewRow').classList.remove('hidden');
    $('aiUseBtn').classList.remove('hidden');
    setProgress(100);
    $('aiStatus').textContent = '优化完成';
  } catch (err) {
    $('aiStatus').textContent = '失败: ' + err.message;
    if (err.message.includes('not configured')) {
      $('aiStatus').textContent = 'AI 优化未启用：请配置 VOLC_ACCESS_KEY_ID / VOLC_SECRET_ACCESS_KEY 环境变量后重启服务';
    }
  } finally {
    state.busy = false;
    $('aiStartBtn').disabled = false;
  }
};

function setProgress(pct) {
  $('aiProgressBar').style.width = pct + '%';
}

$('aiUseBtn').onclick = () => {
  if (!aiState.optimizedDataUrl) return;
  state.imageBase64 = aiState.optimizedDataUrl;
  closeModal('aiModal');
  process();
};

/* ================= 放大镜 ================= */
const magnifierState = { active: false, selecting: false, sx: 0, sy: 0, area: null };

$('toolMagnifier').onclick = () => {
  magnifierState.active = !magnifierState.active;
  $('toolMagnifier').classList.toggle('active', magnifierState.active);
  if (magnifierState.active) {
    setTool('none');
    $('magnifier').classList.remove('hidden');
  } else {
    $('magnifier').classList.add('hidden');
    magnifierState.area = null;
  }
};

previewCanvas.addEventListener('mousedown', e => {
  if (!magnifierState.active) return;
  magnifierState.selecting = true;
  const p = canvasPos(e);
  magnifierState.sx = p.i; magnifierState.sy = p.j;
});
window.addEventListener('mouseup', () => { magnifierState.selecting = false; });

function canvasPos(e) {
  const rect = previewCanvas.getBoundingClientRect();
  const cs = previewCanvas._cellSize || 1;
  return {
    i: Math.floor((e.clientX - rect.left) / cs),
    j: Math.floor((e.clientY - rect.top) / cs),
  };
}

previewCanvas.addEventListener('mousemove', e => {
  if (!magnifierState.active) return;
  // 跟随鼠标显示放大镜
  const mag = $('magnifier'), magCanvas = $('magnifierCanvas');
  mag.style.left = (e.clientX + 20) + 'px';
  mag.style.top = (e.clientY + 20) + 'px';
  drawMagnifier(e);
  // 框选区域
  if (magnifierState.selecting) {
    const p = canvasPos(e);
    magnifierState.area = {
      i0: Math.min(magnifierState.sx, p.i), j0: Math.min(magnifierState.sy, p.j),
      i1: Math.max(magnifierState.sx, p.i), j1: Math.max(magnifierState.sy, p.j),
    };
    drawMagnifier(e);
  }
});
previewCanvas.addEventListener('mouseleave', () => {
  if (magnifierState.active) $('magnifier').classList.add('hidden');
});
previewCanvas.addEventListener('mouseenter', () => {
  if (magnifierState.active) $('magnifier').classList.remove('hidden');
});

function drawMagnifier(e) {
  if (!state.grid) return;
  const magCanvas = $('magnifierCanvas');
  const ctx = magCanvas.getContext('2d');
  const p = canvasPos(e);
  const view = 9; // 显示 9x9 格
  const cell = magCanvas.width / view;
  ctx.fillStyle = '#f0f0f0';
  ctx.fillRect(0, 0, magCanvas.width, magCanvas.height);
  const half = Math.floor(view / 2);
  for (let dj = -half; dj <= half; dj++) {
    for (let di = -half; di <= half; di++) {
      const i = p.i + di, j = p.j + dj;
      if (i < 0 || i >= state.n || j < 0 || j >= state.m) continue;
      const cellData = state.grid[j][i];
      if (cellData.isExternal) continue;
      ctx.fillStyle = cellData.color;
      ctx.fillRect((di + half) * cell, (dj + half) * cell, cell, cell);
      // 色号
      if (cell >= 14) {
        ctx.fillStyle = cellData.color === '#FFFFFF' ? '#000' : '#fff';
        ctx.font = '8px monospace';
        ctx.textAlign = 'center';
        ctx.fillText(cellData.key, (di + half) * cell + cell / 2, (dj + half) * cell + cell / 2 + 3);
      }
    }
  }
  // 框选高亮
  if (magnifierState.area) {
    const a = magnifierState.area;
    ctx.strokeStyle = '#4f46e5';
    ctx.lineWidth = 2;
    const x0 = (a.i0 - (p.i - half)) * cell;
    const y0 = (a.j0 - (p.j - half)) * cell;
    const w = (a.i1 - a.i0 + 1) * cell;
    const h = (a.j1 - a.j0 + 1) * cell;
    ctx.strokeRect(x0, y0, w, h);
  }
}

/* ================= 下载设置 ================= */
let downloadOptions = {
  showGrid: true, gridInterval: 10, showCoordinates: true,
  showCellNumbers: true, gridLineColor: '#CCCCCC', includeStats: true,
};

$('downloadSettingsBtn').onclick = () => {
  $('dlShowGrid').checked = downloadOptions.showGrid;
  $('dlGridInterval').value = downloadOptions.gridInterval;
  $('dlGridIntervalVal').textContent = downloadOptions.gridInterval;
  $('dlShowCoords').checked = downloadOptions.showCoordinates;
  $('dlShowKeys').checked = downloadOptions.showCellNumbers;
  $('dlIncludeStats').checked = downloadOptions.includeStats;
  $('dlGridColor').value = downloadOptions.gridLineColor;
  $('dlModal').classList.remove('hidden');
};

$('dlGridInterval').oninput = e => $('dlGridIntervalVal').textContent = e.target.value;

$('dlConfirmBtn').onclick = async () => {
  downloadOptions = {
    showGrid: $('dlShowGrid').checked,
    gridInterval: +$('dlGridInterval').value,
    showCoordinates: $('dlShowCoords').checked,
    showCellNumbers: $('dlShowKeys').checked,
    gridLineColor: $('dlGridColor').value,
    includeStats: $('dlIncludeStats').checked,
  };
  closeModal('dlModal');
  await downloadPattern();
};

/* ================= localStorage 持久化 ================= */
const LS_PALETTE_KEY = 'perler_palette_selections';
const LS_PARAMS_KEY = 'perler_params';

function savePaletteSelections() {
  try {
    if (state.selectedPalette) {
      localStorage.setItem(LS_PALETTE_KEY, JSON.stringify([...state.selectedPalette]));
    } else {
      localStorage.removeItem(LS_PALETTE_KEY);
    }
  } catch (e) { /* 存储不可用时忽略 */ }
}

function loadPaletteSelections() {
  try {
    const raw = localStorage.getItem(LS_PALETTE_KEY);
    if (raw) {
      const arr = JSON.parse(raw);
      if (Array.isArray(arr) && arr.length > 0) return new Set(arr);
    }
  } catch (e) { /* ignore */ }
  return null;
}

function saveParams() {
  try {
    localStorage.setItem(LS_PARAMS_KEY, JSON.stringify({
      granularity: +$('granularity').value,
      threshold: +$('threshold').value,
      mode: $('mode').value,
      colorSystem: $('colorSystem').value,
    }));
  } catch (e) { /* ignore */ }
}

function loadParams() {
  try {
    const raw = localStorage.getItem(LS_PARAMS_KEY);
    if (!raw) return;
    const p = JSON.parse(raw);
    if (p.granularity) { $('granularity').value = p.granularity; $('granularityVal').textContent = p.granularity; }
    if (p.threshold !== undefined) { $('threshold').value = p.threshold; $('thresholdVal').textContent = p.threshold; }
    if (p.mode) $('mode').value = p.mode;
    if (p.colorSystem) $('colorSystem').value = p.colorSystem;
  } catch (e) { /* ignore */ }
}

// 参数变化时保存
$('granularity').addEventListener('change', saveParams);
$('threshold').addEventListener('change', saveParams);
$('mode').addEventListener('change', saveParams);
$('colorSystem').addEventListener('change', saveParams);

/* ================= 初始化 ================= */
loadParams();
loadPalette();
