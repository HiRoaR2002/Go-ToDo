'use strict';

let allTodos = [];
let activeFilter = 'all';

const todoList = document.getElementById('todoList');
const todoInput = document.getElementById('todoInput');
const emptyMsg = document.getElementById('emptyMsg');
const countText = document.getElementById('countText');
const clearBtn = document.getElementById('clearBtn');

// Enter key support
todoInput.addEventListener('keydown', e => {
  if (e.key === 'Enter') addTodo();
});

// ── API ──────────────────────────────────────────────────────

async function apiFetch(url, opts = {}) {
  const res = await fetch(url, opts);
  if (!res.ok) throw new Error('Request failed');
  const text = await res.text();
  return text ? JSON.parse(text) : null;
}

// ── Fetch ────────────────────────────────────────────────────

async function fetchTodos() {
  try {
    const data = await apiFetch('/api/todos');
    allTodos = Array.isArray(data) ? data : [];
  } catch {
    allTodos = [];
  }
  render();
}

// ── Render ───────────────────────────────────────────────────

function visible() {
  if (activeFilter === 'active') return allTodos.filter(t => !t.completed);
  if (activeFilter === 'completed') return allTodos.filter(t => t.completed);
  return allTodos;
}

function render() {
  const list = visible();
  todoList.innerHTML = '';

  const remaining = allTodos.filter(t => !t.completed).length;
  const doneCount = allTodos.filter(t => t.completed).length;

  countText.textContent = allTodos.length === 0
    ? ''
    : `${remaining} item${remaining !== 1 ? 's' : ''} left`;

  clearBtn.disabled = doneCount === 0;

  if (list.length === 0) {
    emptyMsg.classList.remove('hidden');
    emptyMsg.textContent = activeFilter === 'completed'
      ? 'No completed tasks.'
      : activeFilter === 'active'
        ? 'No active tasks.'
        : 'Nothing here yet.';
    return;
  }

  emptyMsg.classList.add('hidden');

  list.forEach(todo => {
    const li = document.createElement('li');

    const cb = document.createElement('input');
    cb.type = 'checkbox';
    cb.className = 'check';
    cb.checked = todo.completed;
    cb.addEventListener('change', () => toggleTodo(todo.id, todo.completed));

    const span = document.createElement('span');
    span.className = 'task-title' + (todo.completed ? ' done' : '');
    span.textContent = todo.title;
    span.addEventListener('click', () => toggleTodo(todo.id, todo.completed));

    const del = document.createElement('button');
    del.className = 'del';
    del.textContent = '×';
    del.title = 'Delete';
    del.addEventListener('click', () => deleteTodo(todo.id, li));

    li.append(cb, span, del);
    todoList.appendChild(li);
  });
}

// ── Add ──────────────────────────────────────────────────────

async function addTodo() {
  const title = todoInput.value.trim();
  if (!title) { todoInput.focus(); return; }

  document.getElementById('addBtn').disabled = true;
  try {
    await apiFetch('/api/todos', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title }),
    });
    todoInput.value = '';
    await fetchTodos();
  } catch {
    alert('Could not add task.');
  } finally {
    document.getElementById('addBtn').disabled = false;
    todoInput.focus();
  }
}

// ── Toggle ───────────────────────────────────────────────────

async function toggleTodo(id, current) {
  try {
    await apiFetch('/api/todos/update', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id, completed: !current }),
    });
    const t = allTodos.find(x => x.id === id);
    if (t) t.completed = !current;
    render();
  } catch {
    alert('Could not update task.');
  }
}

// ── Delete ───────────────────────────────────────────────────

async function deleteTodo(id, li) {
  li.style.opacity = '0.4';
  try {
    await apiFetch(`/api/todos/delete?id=${id}`, { method: 'DELETE' });
    allTodos = allTodos.filter(t => t.id !== id);
    render();
  } catch {
    li.style.opacity = '';
    alert('Could not delete task.');
  }
}

// ── Clear done ───────────────────────────────────────────────

async function clearCompleted() {
  const done = allTodos.filter(t => t.completed);
  clearBtn.disabled = true;
  try {
    await Promise.all(
      done.map(t => apiFetch(`/api/todos/delete?id=${t.id}`, { method: 'DELETE' }))
    );
    allTodos = allTodos.filter(t => !t.completed);
    render();
  } catch {
    await fetchTodos();
  }
}

// ── Filter ───────────────────────────────────────────────────

function setFilter(f) {
  activeFilter = f;
  document.querySelectorAll('.filter').forEach(btn => {
    btn.classList.toggle('active', btn.id === `filter-${f}`);
  });
  render();
}

// ── Boot ─────────────────────────────────────────────────────
fetchTodos();