import { api } from '../api';
import type { Acara, AcaraInput } from '../types';
import { isoDate } from '../format';

function blank(tanggal = isoDate(new Date())): AcaraInput {
	return { tanggal, mulai: '08:00', selesai: '10:00', seharian: false, judul: '', lokasi: '', deskripsi: '', published: true };
}

/** State + rules for the admin agenda table. No markup. */
export class AcaraTable {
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
			const res = await api<{ data: Acara[] }>('/api/admin/acara', {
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
			published: a.published,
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

	/** Flip a row between tampil and draf without opening the form. */
	async togglePublish(a: Acara) {
		const next = !a.published;
		a.published = next;
		const res = await api(`/api/acara/${a.id}/publish`, {
			method: 'POST',
			auth: true,
			fallback: 'Gagal mengubah tampilan agenda.',
			body: JSON.stringify({ published: next }),
		});
		if (!res.ok) {
			a.published = !next;
			this.error = res.error;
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

	time(a: Acara) {
		if (a.seharian) return 'Seharian';
		if (!a.selesai || a.selesai === a.mulai) return a.mulai;
		return `${a.mulai}–${a.selesai}`;
	}
}
