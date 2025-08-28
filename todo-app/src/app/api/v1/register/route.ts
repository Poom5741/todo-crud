import { NextRequest } from 'next/server';
import { registerUser, ok, error } from '@/app/api/_mock/store';

export async function POST(req: NextRequest) {
  try {
    const body = await req.json();
    const { email, password, firstName, lastName } = body ?? {};
    if (!email || !password || !firstName || !lastName) {
      return error('Missing required fields', 400);
    }
    const auth = registerUser(email, password, firstName, lastName);
    return ok(auth);
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Registration failed';
    return error(message, 400);
  }
}
