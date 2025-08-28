import { Todo } from '@/types/todo';

const STORAGE_KEY = 'todos';

function reviveDates(todo: unknown): Todo {
  const obj = (todo as unknown) as Record<string, unknown>;
  const c = obj?.['createdAt'];
  const u = obj?.['updatedAt'];
  const d = obj?.['dueDate'];

  const toDate = (v: unknown): Date | undefined => {
    if (typeof v === 'string') return new Date(v);
    if (v instanceof Date) return new Date(v.getTime());
    return undefined;
  };

  return {
    ...(todo as object),
    createdAt: toDate(c) ?? new Date(),
    updatedAt: toDate(u) ?? new Date(),
    dueDate: toDate(d),
  } as Todo;
}

export function loadTodos(): Todo[] {
  if (typeof window === 'undefined') return [];
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed.map(reviveDates);
  } catch {
    return [];
  }
}

export function saveTodos(todos: Todo[]): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(todos));
  } catch {
    // ignore write failures
  }
}
