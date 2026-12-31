'use strict';
const $ = selector => document.querySelector(selector);
const sharing = $('#sharing'), preview = $('#preview'), mobile = $('.mobile');
const deviceButtons = document.querySelectorAll('[data-device]');
const posters = Array.from(document.querySelectorAll('.poster'));
let current = 0;
function selectDevice(platform) {
  mobile.dataset.platform = platform;
  for (const b of deviceButtons) b.setAttribute('aria-pressed', b.dataset.device === platform);
  for (const b of mobile.querySelectorAll('.poster')) {
    b.dataset.img = 'assets/' + platform + '-' + b.dataset.page + '.png';
    b.querySelector('img').src = b.dataset.img;
  }
  mobile.scrollLeft = 0;
}
for (const b of deviceButtons) b.onclick = () => selectDevice(b.dataset.device);
if (/Android/i.test(navigator.userAgent)) selectDevice('android');
else if (/iPad/i.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)) selectDevice('ipad');
function showImage(index) {
  current = (index + posters.length) % posters.length;
  const target = posters[current];
  $('#full').src = target.dataset.img;
  $('#full').alt = target.querySelector('img').alt;
  if (!preview.open) preview.showModal();
}
posters.forEach((card, i) => card.onclick = () => showImage(i));
$('#prev').onclick = () => showImage(current - 1);
$('#next').onclick = () => showImage(current + 1);
preview.onkeydown = e => {
  if (e.key === 'ArrowRight') showImage(current + 1);
  if (e.key === 'ArrowLeft') showImage(current - 1);
};
let origin;
preview.ontouchstart = e => {origin = e.touches.length === 1 ? e.touches[0] : null};
preview.ontouchend = e => {
  if (!origin) return;
  const dx = e.changedTouches[0].clientX - origin.clientX;
  const dy = e.changedTouches[0].clientY - origin.clientY;
  if (Math.abs(dx) > Math.max(48, Math.abs(dy) * 2)) showImage(current + (dx > 0 ? -1 : 1));
  origin = null;
};
for (const dlg of [preview, sharing]) {
  dlg.querySelector('.close').onclick = () => dlg.close();
  dlg.addEventListener('click', e => {
    const r = dlg.getBoundingClientRect();
    if (e.target === dlg && (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom)) dlg.close();
  });
}
$('#share').onclick = () => { $('output').textContent = ''; sharing.showModal() };
$('#copy').onclick = async () => {
  const url = $('#url');
  let ok = false;
  if (window.isSecureContext && navigator.clipboard) {
    try { await navigator.clipboard.writeText(url.value); ok = true } catch {}
  }
  if (!ok) {
    url.focus();
    url.select();
    url.setSelectionRange(0, url.value.length);
    try { ok = document.execCommand('copy') } catch {}
  }
  $('output').textContent = ok ? '链接已复制' : '已选中网址，请手动复制';
};
