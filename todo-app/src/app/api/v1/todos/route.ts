import { NextRequest } from 'next/server';
import { getAuth, listTodos, createTodo, ok, error } from '@/app/api/_mock/store';

export async function GET(req: NextRequest) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const url = new URL(req.url);
  return ok(listTodos(u.id, url.searchParams));
}

export async function POST(req: NextRequest) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const body = await req.json();
  const { title, description, priority } = body ?? {};
  if (!title || !priority) return error('Missing title or priority', 400);
  try {
    return ok(createTodo(u.id, { title, description, priority }));
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to create todo';
    return error(message, 400);
  }
}
