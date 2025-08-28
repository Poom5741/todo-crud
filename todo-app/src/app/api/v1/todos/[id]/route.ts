import { NextRequest } from 'next/server';
import { getAuth, getTodo, updateTodo, deleteTodo, ok, error } from '@/app/api/_mock/store';

export async function GET(req: NextRequest, context: { params: Promise<{ id: string }> }) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const { id } = await context.params;
  try {
    return ok(getTodo(u.id, id));
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Not found';
    return error(message, 404);
  }
}

export async function PUT(req: NextRequest, context: { params: Promise<{ id: string }> }) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const { id } = await context.params;
  const body = await req.json();
  try {
    return ok(updateTodo(u.id, id, body ?? {}));
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to update';
    return error(message, 400);
  }
}

export async function DELETE(req: NextRequest, context: { params: Promise<{ id: string }> }) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const { id } = await context.params;
  try {
    deleteTodo(u.id, id);
    return ok({});
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to delete';
    return error(message, 400);
  }
}
