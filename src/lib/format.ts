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
