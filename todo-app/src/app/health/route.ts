import { health } from '@/app/api/_mock/store';

export async function GET() {
  return health();
}

