import { navigate } from 'astro:transitions/client';

export type ApiCode = string;

export type ApiResult<T> = {
	ok: boolean;
	status: number;
	data: T | null;
	error: string;
	code: ApiCode;
};

type Options = RequestInit & {
	/** Navigate to the admin login page on 401. Default false. */
	auth?: boolean;
	/** Fallback message when the server sends none. */
	fallback?: string;
	/** Server error code, checked after `ok`. */
	silent?: number[];
};

const FALLBACK = 'Terjadi kesalahan. Coba lagi.';

/**
 * Single fetch wrapper: JSON in, JSON out, never throws.
 * `auth: true` redirects to /admin/login on 401.
 */
export async function api<T = unknown>(path: string, options: Options = {}): Promise<ApiResult<T>> {
	const { auth = false, fallback = FALLBACK, silent = [], ...init } = options;

	let res: Response;
	try {
		res = await fetch(path, {
			credentials: 'include',
			headers: init.body ? { 'Content-Type': 'application/json' } : undefined,
			...init,
		});
	} catch {
		return { ok: false, status: 0, data: null, error: 'Tidak dapat terhubung ke server. Periksa koneksi internet.', code: 'NETWORK' };
	}

	if (res.status === 401 && auth) {
		await navigate('/admin/login');
		return { ok: false, status: 401, data: null, error: 'Sesi berakhir.', code: 'UNAUTHORIZED' };
	}

	if (silent.includes(res.status)) {
		return { ok: res.ok, status: res.status, data: null, error: '', code: '' };
	}

	const body = await res.json().catch(() => null);

	if (!res.ok) {
		return {
			ok: false,
			status: res.status,
			data: null,
			error: body?.error ?? fallback,
			code: body?.code ?? '',
		};
	}

	return { ok: true, status: res.status, data: (body ?? null) as T | null, error: '', code: '' };
}

/** Shorthand for the common `{ data: T[] }` list envelope. */
export async function apiList<T>(path: string, options: Options = {}): Promise<T[]> {
	const res = await api<{ data: T[] }>(path, options);
	return res.data?.data ?? [];
}
