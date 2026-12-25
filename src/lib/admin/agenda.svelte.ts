import { api } from '../api';
import type { Acara, AcaraInput } from '../types';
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
} from '../agenda/month';
import type { DayCell } from '../agenda/month';

function blank(tanggal = isoDate(new Date())): AcaraInput {
	return { tanggal, mulai: '08:00', selesai: '10:00', seharian: false, judul: '', lokasi: '', deskripsi: '' };
}

/** State + rules for the admin agenda table. No markup. */
export class AcaraTable {
	/** First day of the shown month. */
	month = $state(startOfMonth(new Date()));
	/** Day picked in the grid; today by default. */
	picked = $state(isoDate(new Date()));

	items = $state<Acara[]>([]);
	loading = $state(true);
	error = $state('');

	formOpen = $state(false);
	editing = $state<number | null>(null);
	form = $state<AcaraInput>(blank());
	saving = $state(false);

	deleteOpen = $state(false);
	deleteTarget = $state<Acara | null>(null);
	deleting = $state(false);

	async load() {
		this.loading = true;
		this.error = '';
		try {
			const { from, to } = monthRange(this.month);
			const res = await api<{ data: Acara[] }>(`/api/admin/acara?from=${from}&to=${to}`, {
				auth: true,
				fallback: 'Gagal memuat agenda.',
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.items = res.data?.data ?? [];
		} finally {
			this.loading = false;
		}
	}

	create(tanggal?: string) {
		this.editing = null;
		this.form = blank(tanggal);
		this.formOpen = true;
	}

	edit(a: Acara) {
		this.editing = a.id;
		this.form = {
			tanggal: a.tanggal,
			mulai: a.mulai || '08:00',
			selesai: a.selesai || '10:00',
			seharian: a.seharian,
			judul: a.judul,
			lokasi: a.lokasi,
			deskripsi: a.deskripsi,
		};
		this.formOpen = true;
	}

	async save(e: SubmitEvent) {
		e.preventDefault();
		this.saving = true;
		try {
			const body = JSON.stringify(this.form);
			const res = this.editing
				? await api<Acara>(`/api/acara/${this.editing}`, { method: 'PUT', auth: true, body })
				: await api<Acara>('/api/acara', { method: 'POST', auth: true, body });
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.formOpen = false;
			await this.load();
		} finally {
			this.saving = false;
		}
	}

	confirmDelete(a: Acara) {
		this.deleteTarget = a;
		this.deleteOpen = true;
	}

	async remove() {
		if (!this.deleteTarget) return;
		this.deleting = true;
		try {
			const res = await api(`/api/acara/${this.deleteTarget.id}`, { method: 'DELETE', auth: true });
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.deleteOpen = false;
			this.deleteTarget = null;
			await this.load();
		} finally {
			this.deleting = false;
		}
	}

	async shiftMonth(delta: number) {
		this.picked = '';
		this.month = new Date(this.month.getFullYear(), this.month.getMonth() + delta, 1);
		await this.load();
	}

	pick(iso: string) {
		this.picked = this.picked === iso ? '' : iso;
	}

	get days() {
		return groupByDay(this.items);
	}

	/** Days the list shows: the picked day, or the whole month. */
	get shownDays() {
		return this.picked ? this.days.filter((d) => d.iso === this.picked) : this.days;
	}

	get cells(): DayCell[] {
		return buildCells(this.month, this.items);
	}

	get weekdays() {
		return WEEKDAYS;
	}

	get monthLabel() {
		return this.month.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' });
	}

	hint(iso: string) {
		return dayHint(iso);
	}

	dayLabel(iso: string) {
		return labelOf(iso);
	}

	time(a: Acara) {
		return acaraTime(a);
	}
}
