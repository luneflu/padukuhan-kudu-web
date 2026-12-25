import { isoDate, parseISODate } from '../format';
import type { Acara } from '../types';

/** Shared month-grid math for the public agenda and the admin agenda page. */

export type DayCell = {
	iso: string;
	day: number;
	inMonth: boolean;
	isToday: boolean;
	isSunday: boolean;
	count: number;
};

/** Anything a MonthGrid needs. Both the public and admin view models conform. */
export type CalendarSource = {
	month: Date;
	/** Selected day (YYYY-MM-DD). */
	picked: string;
	readonly cells: DayCell[];
	readonly weekdays: string[];
	pick(iso: string): void;
	dayLabel(iso: string): string;
};

const DAY_MS = 86_400_000;

export function startOfMonth(d: Date): Date {
	return new Date(d.getFullYear(), d.getMonth(), 1);
}

export function monthRange(month: Date): { from: string; to: string } {
	return {
		from: isoDate(month),
		to: isoDate(new Date(month.getFullYear(), month.getMonth() + 1, 0)),
	};
}

/** "Sen".."Min", Monday first. */
export const WEEKDAYS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

/** Events grouped by day, ascending, only days that have events. */
export function groupByDay(items: Acara[]): { iso: string; items: Acara[] }[] {
	const map = new Map<string, Acara[]>();
	for (const a of items) {
		const list = map.get(a.tanggal) ?? [];
		list.push(a);
		map.set(a.tanggal, list);
	}
	return [...map.entries()]
		.sort((a, b) => a[0].localeCompare(b[0]))
		.map(([iso, list]) => ({ iso, items: list }));
}

/** 42 Monday-first cells covering the shown month, padded with neighbours. */
export function buildCells(month: Date, items: Acara[]): DayCell[] {
	const lead = (month.getDay() + 6) % 7;
	const start = new Date(month.getTime() - lead * DAY_MS);
	const todayISO = isoDate(new Date());

	const counts = new Map<string, number>();
	for (const a of items) counts.set(a.tanggal, (counts.get(a.tanggal) ?? 0) + 1);

	return Array.from({ length: 42 }, (_, i) => {
		const d = new Date(start.getTime() + i * DAY_MS);
		const iso = isoDate(d);
		return {
			iso,
			day: d.getDate(),
			inMonth: d.getMonth() === month.getMonth(),
			isToday: iso === todayISO,
			isSunday: d.getDay() === 0,
			count: counts.get(iso) ?? 0,
		};
	});
}

export function dayLabel(iso: string): string {
	return parseISODate(iso).toLocaleDateString('id-ID', {
		weekday: 'long',
		day: 'numeric',
		month: 'short',
	});
}

/** "08:00–10:00" / "08:00" / "Seharian". */
export function acaraTime(a: Acara): string {
	if (a.seharian) return 'Seharian';
	if (!a.mulai) return '';
	if (!a.selesai || a.selesai === a.mulai) return a.mulai;
	return `${a.mulai}–${a.selesai}`;
}

/** "Hari ini" / "Besok" / "". */
export function dayHint(iso: string): string {
	const today = new Date();
	if (iso === isoDate(today)) return 'Hari ini';
	if (iso === isoDate(new Date(today.getTime() + DAY_MS))) return 'Besok';
	return '';
}
