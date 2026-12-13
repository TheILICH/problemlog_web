import { api } from '../api.js';
import { esc, showError, showLoading, statusBadge, submitForm, tagsFromText } from '../ui.js';

export async function render(root) {
  showLoading(root, 'Loading your problems...');
  let problems;
  try {
    problems = await api('GET', '/problems');
  } catch (err) {
    showError(root, err);
    return;
  }

  const rows = problems.map((p) => `
    <tr>
      <td>${esc(p.platform)} ${esc(p.external_id)}</td>
      <td><a href="#/problems/${p.id}">${esc(p.title)}</a></td>
      <td>${p.rating ?? '<span class="muted">-</span>'}</td>
      <td>${p.tags.map((t) => `<span class="badge">${esc(t)}</span>`).join('')}</td>
      <td>${statusBadge(p.status)}</td>
      <td><button class="small danger" data-delete="${p.id}" data-title="${esc(p.title)}">Delete</button></td>
    </tr>`).join('');

  const solved = problems.filter((p) => p.status === 'solved').length;

  root.innerHTML = `
    <section class="card">
      <h1>My problems</h1>
      <p class="muted">${problems.length} problems, ${solved} solved</p>
      <table>
        <thead><tr><th>Problem</th><th>Title</th><th>Rating</th><th>Tags</th><th>Status</th><th></th></tr></thead>
        <tbody>${rows || '<tr><td colspan="6" class="muted">No problems yet, add your first one below.</td></tr>'}</tbody>
      </table>
      <p class="form-msg" id="list-msg"></p>
    </section>

    <section class="card">
      <h2>Add problem</h2>
      <form id="add-form">
        <div class="grid">
          <label>Platform <input name="platform" value="codeforces" maxlength="30"></label>
          <label>Problem id <input name="external_id" required maxlength="50" placeholder="4A"></label>
          <label>Title <input name="title" required maxlength="200" placeholder="Watermelon"></label>
          <label>Rating <input name="rating" type="number" min="800" max="3500" step="100" placeholder="800"></label>
        </div>
        <label>Tags, comma separated <input name="tags" placeholder="math, brute force"></label>
        <label>Notes <textarea name="notes" maxlength="2000"></textarea></label>
        <button type="submit">Add problem</button>
        <p class="form-msg"></p>
      </form>
    </section>`;

  const form = root.querySelector('#add-form');
  form.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(form, async (fd) => {
      const rating = fd.get('rating');
      const p = await api('POST', '/problems', {
        platform: fd.get('platform'),
        external_id: fd.get('external_id'),
        title: fd.get('title'),
        rating: rating ? Number(rating) : null,
        tags: tagsFromText(fd.get('tags')),
        notes: fd.get('notes'),
      });
      location.hash = `#/problems/${p.id}`;
    });
  });

  root.querySelectorAll('[data-delete]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!confirm(`Delete "${btn.dataset.title}" and all its attempts?`)) return;
      btn.disabled = true;
      btn.textContent = 'Deleting...';
      try {
        await api('DELETE', `/problems/${btn.dataset.delete}`);
        await render(root);
      } catch (err) {
        btn.disabled = false;
        btn.textContent = 'Delete';
        root.querySelector('#list-msg').textContent = err.message;
        root.querySelector('#list-msg').className = 'form-msg err';
      }
    });
  });
}
