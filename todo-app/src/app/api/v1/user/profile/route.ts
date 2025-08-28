import { NextRequest } from 'next/server';
import { getAuth, getProfile, updateProfile, ok, error } from '@/app/api/_mock/store';

export async function GET(req: NextRequest) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  try {
    return ok(getProfile(u.id));
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to load profile';
    return error(message, 400);
  }
}

export async function PUT(req: NextRequest) {
  const u = getAuth(req);
  if (!u) return error('Unauthorized', 401);
  const body = await req.json();
  const { firstName, lastName } = body ?? {};
  if (!firstName || !lastName) return error('Invalid payload', 400);
  try {
    return ok(updateProfile(u.id, firstName, lastName));
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Failed to update profile';
    return error(message, 400);
  }
}
