import './style.css';
import {GetHardwareInfo, CopyShareText, CopyShareImage} from '../wailsjs/go/main/App';

document.querySelector('#app').innerHTML = `
  <div class="shell">
    <div class="glow glow-a" aria-hidden="true"></div>
    <div class="glow glow-b" aria-hidden="true"></div>

    <header class="top">
      <h1 class="brand">hwshare</h1>
      <p class="tagline">點一下，複製你的規格</p>
    </header>

    <main class="panel" id="specs" aria-live="polite">
      <div class="loading">讀取硬體資訊…</div>
    </main>

    <footer class="actions">
      <button class="copy-btn copy-btn-primary" id="copyTextBtn" type="button" disabled>
        複製文字
      </button>
      <button class="copy-btn copy-btn-secondary" id="copyImageBtn" type="button" disabled>
        複製圖片
      </button>
    </footer>
  </div>
`;

const specsEl = document.getElementById('specs');
const copyTextBtn = document.getElementById('copyTextBtn');
const copyImageBtn = document.getElementById('copyImageBtn');

let currentInfo = null;
let currentRows = [];

function formatModule(m) {
    return [m.brand, m.part, m.type, m.size, m.speed].filter(Boolean).join(' ');
}

function collapseModules(modules) {
    if (!modules || modules.length < 2) return null;
    const first = formatModule(modules[0]);
    if (!first) return null;
    if (modules.every((m) => formatModule(m) === first)) {
        return `${modules.length} × ${first}`;
    }
    return null;
}

function buildRows(info) {
    const rows = [];
    let i = 0;
    const push = (label, value, {optional = false, cont = false} = {}) => {
        const v = (value || '').trim();
        if ((!v || v === '—') && optional) return;
        rows.push({label: cont ? '' : label, value: v || '—', i: i++});
    };

    push('CPU', info.cpu);
    push('Board', info.board, {optional: true});

    const gpus = (info.gpus && info.gpus.length)
        ? info.gpus
        : (info.gpu ? [info.gpu] : []);
    if (gpus.length === 0) {
        push('GPU', '—');
    } else {
        gpus.forEach((name, idx) => {
            if (idx === 0) push('GPU', name);
            else push('', name, {cont: true});
        });
    }

    push('RAM', info.ram);

    const modules = info.modules || [];
    if (modules.length) {
        const collapsed = collapseModules(modules);
        if (collapsed) {
            push('', collapsed, {cont: true});
        } else {
            modules.forEach((m) => push('', formatModule(m), {cont: true}));
        }
    }

    const drives = info.drives || [];
    const ssds = drives.filter((d) => d.kind === 'SSD');
    const hdds = drives.filter((d) => d.kind === 'HDD');

    if (ssds.length === 0) {
        push('SSD', '—');
    } else {
        ssds.forEach((d, idx) => {
            const label = d.label || [d.brand, d.model, d.size].filter(Boolean).join(' ');
            if (idx === 0) push('SSD', label);
            else push('', label, {cont: true});
        });
    }

    if (hdds.length === 0) {
        push('HDD', '—');
    } else {
        hdds.forEach((d, idx) => {
            const label = d.label || [d.brand, d.model, d.size].filter(Boolean).join(' ');
            if (idx === 0) push('HDD', label);
            else push('', label, {cont: true});
        });
    }

    push('OS', info.os);
    return rows;
}

function renderSpecs(info) {
    currentRows = buildRows(info);
    const items = currentRows
        .map((row) => `
          <div class="row ${row.label ? '' : 'row-cont'}" style="--i:${row.i}">
            <span class="label">${escapeHtml(row.label)}</span>
            <span class="value">${escapeHtml(row.value)}</span>
          </div>
        `)
        .join('');

    specsEl.innerHTML = `<div class="rows">${items}</div>`;
}

function escapeHtml(text) {
    return String(text)
        .replaceAll('&', '&amp;')
        .replaceAll('<', '&lt;')
        .replaceAll('>', '&gt;')
        .replaceAll('"', '&quot;');
}

function flashButton(btn, okText, failText, ok) {
    const original = btn.dataset.label || btn.textContent;
    btn.textContent = ok ? okText : failText;
    btn.classList.toggle('copied', ok);
    btn.disabled = true;
    setTimeout(() => {
        btn.textContent = original;
        btn.classList.remove('copied');
        btn.disabled = false;
    }, 1400);
}

async function load() {
    try {
        currentInfo = await GetHardwareInfo();
        renderSpecs(currentInfo);
        copyTextBtn.disabled = false;
        copyImageBtn.disabled = false;
        requestAnimationFrame(() => {
            document.querySelector('.shell')?.classList.add('ready');
        });
    } catch (err) {
        console.error(err);
        specsEl.innerHTML = `<div class="error">無法讀取硬體資訊</div>`;
    }
}

copyTextBtn.dataset.label = '複製文字';
copyImageBtn.dataset.label = '複製圖片';

copyTextBtn.addEventListener('click', async () => {
    if (copyTextBtn.disabled) return;
    copyTextBtn.disabled = true;
    try {
        await CopyShareText();
        flashButton(copyTextBtn, '已複製！', '複製失敗', true);
    } catch (err) {
        console.error(err);
        flashButton(copyTextBtn, '已複製！', '複製失敗', false);
    }
});

copyImageBtn.addEventListener('click', async () => {
    if (copyImageBtn.disabled || !currentRows.length) return;
    copyImageBtn.disabled = true;
    try {
        const dataUrl = await renderShareImage(currentRows);
        await CopyShareImage(dataUrl);
        flashButton(copyImageBtn, '已複製！', '複製失敗', true);
    } catch (err) {
        console.error(err);
        flashButton(copyImageBtn, '已複製！', '複製失敗', false);
    }
});

function wrapText(ctx, text, maxWidth) {
    const words = String(text).split(/\s+/);
    const lines = [];
    let line = '';
    for (const word of words) {
        const next = line ? `${line} ${word}` : word;
        if (ctx.measureText(next).width <= maxWidth) {
            line = next;
            continue;
        }
        if (line) lines.push(line);
        if (ctx.measureText(word).width <= maxWidth) {
            line = word;
        } else {
            // hard-break long tokens
            let rest = word;
            while (rest.length) {
                let cut = rest.length;
                while (cut > 1 && ctx.measureText(rest.slice(0, cut)).width > maxWidth) cut--;
                lines.push(rest.slice(0, cut));
                rest = rest.slice(cut);
            }
            line = '';
        }
    }
    if (line) lines.push(line);
    return lines.length ? lines : [''];
}

async function renderShareImage(rows) {
    await document.fonts.ready;

    const scale = 2;
    // Narrower canvas so values don't leave a large empty right margin.
    const width = 560;
    const padX = 36;
    const padTop = 40;
    const padBottom = 72;
    const labelWidth = 78;
    const gap = 14;
    const brandSize = 48;
    const tagSize = 16;
    const labelSize = 13;
    const valueSize = 18;

    const measure = document.createElement('canvas').getContext('2d');
    measure.font = `500 ${valueSize}px Outfit, sans-serif`;

    let contentH = brandSize + 12 + tagSize + 24;
    for (const row of rows) {
        const isCont = !row.label;
        const maxVal = width - padX * 2 - labelWidth - gap;
        const lines = wrapText(measure, row.value, maxVal);
        contentH += Math.max(isCont ? 0 : 14, lines.length * (valueSize + 4)) + (isCont ? 8 : 18);
    }
    // Extra breathing room under the last divider.
    contentH += 12;

    const height = padTop + contentH + padBottom;
    const canvas = document.createElement('canvas');
    canvas.width = width * scale;
    canvas.height = height * scale;
    const ctx = canvas.getContext('2d');
    ctx.scale(scale, scale);

    const bg = ctx.createLinearGradient(0, 0, width, height);
    bg.addColorStop(0, '#eef3ec');
    bg.addColorStop(0.45, '#f7f4ee');
    bg.addColorStop(1, '#e4efe9');
    ctx.fillStyle = bg;
    ctx.fillRect(0, 0, width, height);

    const g1 = ctx.createRadialGradient(width - 20, 0, 10, width - 20, 0, 180);
    g1.addColorStop(0, 'rgba(15, 122, 90, 0.18)');
    g1.addColorStop(1, 'rgba(15, 122, 90, 0)');
    ctx.fillStyle = g1;
    ctx.fillRect(0, 0, width, height);

    const g2 = ctx.createRadialGradient(30, height, 8, 30, height, 160);
    g2.addColorStop(0, 'rgba(196, 150, 80, 0.14)');
    g2.addColorStop(1, 'rgba(196, 150, 80, 0)');
    ctx.fillStyle = g2;
    ctx.fillRect(0, 0, width, height);

    let y = padTop;

    ctx.fillStyle = '#1a221c';
    ctx.font = `800 ${brandSize}px Syne, Outfit, sans-serif`;
    ctx.fillText('hwshare', padX, y + brandSize * 0.82);
    y += brandSize + 12;

    ctx.fillStyle = '#5c6b60';
    ctx.font = `500 ${tagSize}px Outfit, sans-serif`;
    ctx.fillText('硬體規格', padX, y + tagSize * 0.85);
    y += tagSize + 24;

    const valueX = padX + labelWidth + gap;
    const valueMax = width - padX - valueX;

    for (const row of rows) {
        const isCont = !row.label;
        if (!isCont) {
            ctx.strokeStyle = 'rgba(26, 34, 28, 0.10)';
            ctx.beginPath();
            ctx.moveTo(padX, y);
            ctx.lineTo(width - padX, y);
            ctx.stroke();
            y += 14;

            ctx.fillStyle = '#5c6b60';
            ctx.font = `600 ${labelSize}px Outfit, sans-serif`;
            ctx.fillText(row.label.toUpperCase(), padX, y + valueSize * 0.75);
        } else {
            y += 4;
        }

        ctx.fillStyle = '#1a221c';
        ctx.font = `500 ${valueSize}px Outfit, sans-serif`;
        const lines = wrapText(ctx, row.value, valueMax);
        for (let li = 0; li < lines.length; li++) {
            ctx.fillText(lines[li], valueX, y + valueSize * 0.75 + li * (valueSize + 4));
        }
        y += Math.max(valueSize + 4, lines.length * (valueSize + 4)) + (isCont ? 4 : 8);
    }

    ctx.strokeStyle = 'rgba(26, 34, 28, 0.10)';
    ctx.beginPath();
    ctx.moveTo(padX, y);
    ctx.lineTo(width - padX, y);
    ctx.stroke();

    return canvas.toDataURL('image/png');
}

load();
