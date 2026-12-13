import { api, isLoggedIn } from '../api.js';
import { esc, showError, showLoading, submitForm } from '../ui.js';

export async function render(root) {
  showLoading(root);
  let tags;
  try {
    tags = await api('GET', '/tags');
  } catch (err) {
    showError(root, err);
    return;
  }

  const rows = tags.map((t) => `
    <tr>
      <td><span class="badge">${esc(t.name)}</span></td>
      <td>${esc(t.description) || '<span class="muted">-</span>'}</td>
      <td>${t.problem_count}</td>
    </tr>`).join('');

  const createForm = isLoggedIn()
    ? `<section class="card">
        <h2>New tag</h2>
        <form id="tag-form" class="inline">
          <label>Name <input name="name" required maxlength="40"></label>
          <label>Description <input name="description" maxlength="200"></label>
          <button type="submit">Add tag</button>
          <p class="form-msg"></p>
        </form>
      </section>`
    : '<p class="muted"><a href="#/login">Log in</a> to add tags and track your problems.</p>';

  root.innerHTML = `
    <section class="card">
      <h1>Tags</h1>
      <table>
        <thead><tr><th>Name</th><th>Description</th><th>Problems</th></tr></thead>
        <tbody>${rows || '<tr><td colspan="3" class="muted">No tags yet</td></tr>'}</tbody>
      </table>
    </section>
    ${createForm}`;

  const form = root.querySelector('#tag-form');
  if (form) {
    form.addEventListener('submit', (e) => {
      e.preventDefault();
      submitForm(form, async (fd) => {
        await api('POST', '/tags', { name: fd.get('name'), description: fd.get('description') });
        await render(root);
      });
    });
  }
}
