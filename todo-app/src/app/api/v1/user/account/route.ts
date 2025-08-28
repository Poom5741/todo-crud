import { NextRequest } from 'next/server';
import { getAuth, deactivateAccount, ok, error } from '@/app/api/_mock/store';

export async function DELETE(req: NextRequest) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  try {
    deactivateAccount(u.id);
    return ok({});
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to deactivate account';
    return error(message, 400);
  }
}
