import { apiList } from '../api';
import { isoDate, parseISODate } from '../format';
import type { Acara } from '../types';

export type AgendaView = 'agenda' | 'grid';

/** One day cell: either a day of the month or padding for the first week. */
export type DayCell = {
	iso: string;
	day: number;
	inMonth: boolean;
	isToday: boolean;
	isSunday: boolean;
	count: number;
};

const DAY_MS = 86_400_000;

/** State + rules for the public agenda page. No markup. */
export class AgendaCalendar {
	view = $state<AgendaView>('grid');
	/** First day of the shown month. */
	month = $state(startOfMonth(new Date()));
	items = $state<Acara[]>([]);
	loading = $state(true);
	error = $state('');
	/** Day picked in the grid view; "" shows the whole month. */
	picked = $state(isoDate(new Date()));

	detail = $state<Acara | null>(null);
	detailOpen = $state(false);

	async load() {
		this.loading = true;
		this.error = '';
		const from = isoDate(this.month);
		const to = isoDate(new Date(this.month.getFullYear(), this.month.getMonth() + 1, 0));
		try {
			const res = await apiList<Acara>(`/api/acara?from=${from}&to=${to}`, {
				fallback: 'Gagal memuat agenda.',
			});
			this.items = res;
		} finally {
			this.loading = false;
		}
	}

	async shiftMonth(delta: number) {
		this.picked = '';
		this.month = new Date(this.month.getFullYear(), this.month.getMonth() + delta, 1);
		await this.load();
	}

	async today() {
		this.picked = '';
		this.month = startOfMonth(new Date());
		await this.load();
	}

	setView(v: AgendaView) {
		this.view = v;
		this.picked = '';
	}

	pick(iso: string) {
		this.picked = this.picked === iso ? '' : iso;
	}

	open(a: Acara) {
		this.detail = a;
		this.detailOpen = true;
	}

	/** Acara grouped by day, ascending, only days that have events. */
	get days(): { iso: string; items: Acara[] }[] {
		const map = new Map<string, Acara[]>();
		for (const a of this.items) {
			const list = map.get(a.tanggal) ?? [];
			list.push(a);
			map.set(a.tanggal, list);
		}
		return [...map.entries()]
			.sort((a, b) => a[0].localeCompare(b[0]))
			.map(([iso, items]) => ({ iso, items }));
	}

	/** Days shown in the agenda list: the picked day, or the whole month. */
	get shownDays() {
		return this.picked ? this.days.filter((d) => d.iso === this.picked) : this.days;
	}

	/** 7 weekday headers starting Monday. */
	get weekdays() {
		return ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];
	}

	/** Full month grid, Monday-first, padded with neighbouring days. */
	get cells(): DayCell[] {
		const first = this.month;
		const lead = (first.getDay() + 6) % 7;
		const start = new Date(first.getTime() - lead * DAY_MS);
		const todayISO = isoDate(new Date());
		const counts = new Map(this.days.map((d) => [d.iso, d.items.length]));

		return Array.from({ length: 42 }, (_, i) => {
			const d = new Date(start.getTime() + i * DAY_MS);
			const iso = isoDate(d);
			return {
				iso,
				day: d.getDate(),
				inMonth: d.getMonth() === first.getMonth(),
				isToday: iso === todayISO,
				isSunday: d.getDay() === 0,
				count: counts.get(iso) ?? 0,
			};
		});
	}

	get monthLabel() {
		return this.month.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' });
	}

	/** "Hari ini" / "Besok" / "" for a given day. */
	hint(iso: string) {
		const today = new Date();
		const t = isoDate(today);
		if (iso === t) return 'Hari ini';
		if (iso === isoDate(new Date(today.getTime() + DAY_MS))) return 'Besok';
		return '';
	}

	/** "08:00–10:00" / "08:00" / "Seharian". */
	time(a: Acara) {
		if (a.seharian) return 'Seharian';
		if (!a.mulai) return '';
		if (!a.selesai || a.selesai === a.mulai) return a.mulai;
		return `${a.mulai}–${a.selesai}`;
	}

	/** Short day label for a group heading. */
	dayLabel(iso: string) {
		return parseISODate(iso).toLocaleDateString('id-ID', {
			weekday: 'long',
			day: 'numeric',
			month: 'short',
		});
	}
}

function startOfMonth(d: Date) {
	return new Date(d.getFullYear(), d.getMonth(), 1);
}
