import { NextRequest } from 'next/server';
import { loginUser, ok, error } from '@/app/api/_mock/store';

export async function POST(req: NextRequest) {
  try {
    const body = await req.json();
    const { email, password } = body ?? {};
    if (!email || !password) return error('Email and password are required', 400);
    const auth = loginUser(email, password);
    return ok(auth);
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Login failed';
    return error(message, 401);
  }
}
