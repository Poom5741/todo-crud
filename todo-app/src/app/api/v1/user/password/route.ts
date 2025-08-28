import { NextRequest } from 'next/server';
import { getAuth, changePassword, ok, error } from '@/app/api/_mock/store';

export async function PUT(req: NextRequest) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const body = await req.json();
  try {
    await changePassword(u.id, body?.currentPassword, body?.newPassword);
    return ok({});
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to change password';
    return error(message, 400);
  }
}
