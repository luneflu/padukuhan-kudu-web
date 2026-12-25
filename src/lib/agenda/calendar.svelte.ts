import { apiList } from '../api';
import { isoDate } from '../format';
import {
	WEEKDAYS,
	acaraTime,
	buildCells,
	dayHint,
	dayLabel as labelOf,
	groupByDay,
	monthRange,
	startOfMonth,
} from './month';
import type { DayCell } from './month';
import type { Acara } from '../types';

export type AgendaView = 'agenda' | 'grid';

/** One day cell: either a day of the month or padding for the first week. */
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
		const { from, to } = monthRange(this.month);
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
	get days() {
		return groupByDay(this.items);
	}

	/** Days shown in the agenda list: the picked day, or the whole month. */
	get shownDays() {
		return this.picked ? this.days.filter((d) => d.iso === this.picked) : this.days;
	}

	/** 7 weekday headers starting Monday. */
	get weekdays() {
		return WEEKDAYS;
	}

	/** Full month grid, Monday-first, padded with neighbouring days. */
	get cells(): DayCell[] {
		return buildCells(this.month, this.items);
	}

	get monthLabel() {
		return this.month.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' });
	}

	hint(iso: string) {
		return dayHint(iso);
	}

	time(a: Acara) {
		return acaraTime(a);
	}

	dayLabel(iso: string) {
		return labelOf(iso);
	}
}
