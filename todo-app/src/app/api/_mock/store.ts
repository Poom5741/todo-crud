import { NextRequest } from 'next/server';
import type { User, Todo, AuthResponse, ApiResponse, TodoListResponse, Priority, TodoStatus } from '@/types/api';

type InternalUser = User & { password: string };

const users = new Map<string, InternalUser>();
const todos = new Map<string, Todo[]>(); // key: userId

function nowISO() {
  return new Date().toISOString();
}

function generateId() {
  return typeof crypto !== 'undefined' && 'randomUUID' in crypto
    ? crypto.randomUUID()
    : Math.random().toString(36).slice(2);
}

export function ok<T>(data: T): Response {
  const body: ApiResponse<T> = { success: true, data };
  return new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });
}

export function created<T>(data: T): Response {
  const body: ApiResponse<T> = { success: true, data };
  return new Response(JSON.stringify(body), { status: 201, headers: { 'Content-Type': 'application/json' } });
}

export function error(message: string, status = 400): Response {
  const body: ApiResponse = { success: false, error: message, message };
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

export function health(): Response {
  return new Response(JSON.stringify({ status: 'ok' }), { status: 200, headers: { 'Content-Type': 'application/json' } });
}

export function getAuth(req: NextRequest): InternalUser | null {
  const auth = req.headers.get('authorization') || '';
  const token = auth.startsWith('Bearer ')
    ? auth.slice('Bearer '.length)
    : null;
  if (!token) return null;
  // token format: mock-<userId>
  const userId = token.startsWith('mock-') ? token.slice('mock-'.length) : null;
  if (!userId) return null;
  const user = users.get(userId);
  return user || null;
}

export function makeToken(userId: string): string {
  return `mock-${userId}`;
}

export function registerUser(email: string, password: string, firstName: string, lastName: string): AuthResponse {
  const existing = Array.from(users.values()).find(u => u.email.toLowerCase() === email.toLowerCase());
  if (existing) throw new Error('Email already registered');
  const id = generateId();
  const user: InternalUser = {
    id,
    email,
    firstName,
    lastName,
    role: 'user',
    isActive: true,
    createdAt: nowISO(),
    updatedAt: nowISO(),
    password,
  };
  users.set(id, user);
  todos.set(id, []);
  return { user, token: makeToken(id) };
}

export function loginUser(email: string, password: string): AuthResponse {
  const user = Array.from(users.values()).find(u => u.email.toLowerCase() === email.toLowerCase());
  if (!user) {
    // For dev convenience, auto-register on first login
    const name = email.split('@')[0];
    return registerUser(email, password, name, 'User');
  }
  if (user.password !== password) {
    throw new Error('Invalid credentials');
  }
  user.updatedAt = nowISO();
  users.set(user.id, user);
  return { user, token: makeToken(user.id) };
}

export function getProfile(userId: string): User {
  const u = users.get(userId);
  if (!u) throw new Error('User not found');
  return u;
}

export function updateProfile(userId: string, firstName: string, lastName: string): User {
  const u = users.get(userId);
  if (!u) throw new Error('User not found');
  u.firstName = firstName;
  u.lastName = lastName;
  u.updatedAt = nowISO();
  users.set(userId, u);
  return u;
}

export function changePassword(userId: string, _current: string, next: string): void {
  const u = users.get(userId);
  if (!u) throw new Error('User not found');
  // Skip current check in mock for simplicity
  u.password = next;
  u.updatedAt = nowISO();
  users.set(userId, u);
}

export function deactivateAccount(userId: string): void {
  users.delete(userId);
  todos.delete(userId);
}

export function listTodos(userId: string, q: URLSearchParams): TodoListResponse {
  const items = todos.get(userId) || [];
  const page = Number(q.get('page') || '1');
  const limit = Number(q.get('limit') || '20');
  const status = q.get('status') as TodoStatus | null;
  const priority = q.get('priority') as Priority | null;
  const search = (q.get('search') || '').toLowerCase();

  let filtered = items;
  if (status) {
    if (status === 'completed') filtered = filtered.filter(t => t.completed);
    if (status === 'pending') filtered = filtered.filter(t => !t.completed);
  }
  if (priority) filtered = filtered.filter(t => t.priority === priority);
  if (search) filtered = filtered.filter(t => (t.title + ' ' + (t.description || '')).toLowerCase().includes(search));

  const total = filtered.length;
  const totalPages = Math.max(1, Math.ceil(total / limit));
  const start = (page - 1) * limit;
  const pageItems = filtered.slice(start, start + limit);
  return { todos: pageItems, total, page, limit, totalPages };
}

export function getTodo(userId: string, id: string): Todo {
  const items = todos.get(userId) || [];
  const t = items.find(x => x.id === id);
  if (!t) throw new Error('Todo not found');
  return t;
}

export function createTodo(userId: string, data: Pick<Todo, 'title' | 'description' | 'priority'>): Todo {
  const t: Todo = {
    id: generateId(),
    title: data.title,
    description: data.description || '',
    priority: data.priority,
    completed: false,
    userId,
    createdAt: nowISO(),
    updatedAt: nowISO(),
  };
  const items = todos.get(userId) || [];
  todos.set(userId, [t, ...items]);
  return t;
}

export function updateTodo(userId: string, id: string, updates: Partial<Todo>): Todo {
  const items = todos.get(userId) || [];
  const idx = items.findIndex(x => x.id === id);
  if (idx === -1) throw new Error('Todo not found');
  const merged: Todo = { ...items[idx], ...updates, updatedAt: nowISO() };
  const newItems = [...items];
  newItems[idx] = merged;
  todos.set(userId, newItems);
  return merged;
}

export function deleteTodo(userId: string, id: string): void {
  const items = todos.get(userId) || [];
  todos.set(userId, items.filter(t => t.id !== id));
}

export function toggleTodo(userId: string, id: string): Todo {
  const items = todos.get(userId) || [];
  const idx = items.findIndex(x => x.id === id);
  if (idx === -1) throw new Error('Todo not found');
  const item = items[idx];
  const updated = { ...item, completed: !item.completed, updatedAt: nowISO() };
  const newItems = [...items];
  newItems[idx] = updated;
  todos.set(userId, newItems);
  return updated;
}
