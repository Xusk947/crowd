'use server';

import { getAPIs as getAPIsFromAPI } from '@/app/_api/apis';

export async function getAPIs(offset: number, limit: number, query?: string) {
    return getAPIsFromAPI(offset, limit, query);
}
