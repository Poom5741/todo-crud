import { NextRequest } from 'next/server';
import { getAuth, toggleTodo, ok, error } from '@/app/api/_mock/store';

export async function PATCH(req: NextRequest, context: { params: Promise<{ id: string }> }) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const { id } = await context.params;
  try {
    return ok(toggleTodo(u.id, id));
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to toggle';
    return error(message, 400);
  }
}
