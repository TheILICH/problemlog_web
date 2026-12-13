// escape api data before innerHTML, otherwise it could run as html (xss)
export function esc(value) {
  return String(value ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  })[c]);
}

export function showLoading(root, text = 'Loading...') {
  root.innerHTML = `<p class="muted">${esc(text)}</p>`;
}

export function showError(root, err, backLink = '') {
  root.innerHTML = `<div class="error">${esc(err.message)}</div>${backLink}`;
}

export function setFlash(text) {
  sessionStorage.setItem('flash', text);
}

export function takeFlash() {
  const text = sessionStorage.getItem('flash');
  sessionStorage.removeItem('flash');
  return text ? `<div class="flash">${esc(text)}</div>` : '';
}

export function formatDate(iso) {
  return new Date(iso).toLocaleString();
}

export function statusBadge(status) {
  return `<span class="badge status-${esc(status)}">${esc(status)}</span>`;
}

export function tagsFromText(text) {
  return text.split(',').map((t) => t.trim()).filter(Boolean);
}

export async function submitForm(form, action) {
  const button = form.querySelector('button[type="submit"]');
  const msg = form.querySelector('.form-msg');
  const label = button.textContent;
  button.disabled = true;
  button.textContent = 'Please wait...';
  msg.textContent = '';
  msg.className = 'form-msg';
  try {
    const okText = await action(new FormData(form));
    if (okText) {
      msg.textContent = okText;
      msg.classList.add('ok');
    }
  } catch (err) {
    msg.textContent = err.message;
    msg.classList.add('err');
  } finally {
    button.disabled = false;
    button.textContent = label;
  }
}
