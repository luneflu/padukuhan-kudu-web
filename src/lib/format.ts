/** Formatting helpers shared by public and admin components. */

/** ISO timestamp -> "18 Des 2026". */
export function fmtDate(value: string): string {
	if (!value) return '—';
	return new Date(value).toLocaleDateString('id-ID', {
		day: '2-digit',
		month: 'short',
		year: 'numeric',
	});
}

/** Keep digits only, capped at `max`. */
export function digitsOnly(value: string, max = 16): string {
	return value.replace(/\D/g, '').slice(0, max);
}

/** "1" -> "001". */
export function padCode(value: string | number): string {
	return String(value).padStart(3, '0');
}

/** "2026-12-24" -> Date at local midnight (no UTC shift). */
export function parseISODate(iso: string): Date {
	const [y, m, d] = iso.split('-').map(Number);
	return new Date(y, (m ?? 1) - 1, d ?? 1);
}

/** Date -> "2026-12-24". */
export function isoDate(d: Date): string {
	const m = String(d.getMonth() + 1).padStart(2, '0');
	const day = String(d.getDate()).padStart(2, '0');
	return `${d.getFullYear()}-${m}-${day}`;
}

/** "2026-12-24" -> "Kamis, 24 Desember 2026". */
export function fmtLongDate(iso: string): string {
	return parseISODate(iso).toLocaleDateString('id-ID', {
		weekday: 'long',
		day: 'numeric',
		month: 'long',
		year: 'numeric',
	});
}

/** "Desember 2026". */
export function fmtMonth(d: Date): string {
	return d.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' });
}
