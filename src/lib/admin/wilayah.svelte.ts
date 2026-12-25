import { api } from '../api';
import type { Option, RW, RT, Wilayah } from '../types';

export type DeleteTarget = { kind: 'rw' | 'rt'; id: number; label: string };

/** State + rules for the admin wilayah page (dukuh, RW, RT). No markup. */
export class WilayahTable {
	rws = $state<RW[]>([]);
	rts = $state<RT[]>([]);
	dukuh = $state('');
	loading = $state(true);
	error = $state('');

	rwOpen = $state(false);
	rwForm = $state({ id: 0, kode: '', ketua: '' });

	rtOpen = $state(false);
	rtForm = $state({ id: 0, kode: '', rw_id: '', ketua: '' });

	dukuhOpen = $state(false);
	dukuhInput = $state('');

	delOpen = $state(false);
	delTarget = $state<DeleteTarget | null>(null);

	/** RW options for the RT modal; Select emits strings, so rw_id stays a string. */
	get rwOpts(): Option[] {
		return this.rws.map((w) => ({ value: String(w.id), label: `RW ${w.kode}` }));
	}

	rtsOf(rwId: number): RT[] {
		return this.rts.filter((t) => t.rw_id === rwId);
	}

	async load() {
		this.loading = true;
		try {
			const res = await api<Wilayah>('/api/wilayah', {
				auth: true,
				fallback: 'Gagal memuat data wilayah.',
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.rws = res.data?.rw ?? [];
			this.rts = res.data?.rt ?? [];
			this.dukuh = res.data?.dukuh ?? '';
		} finally {
			this.loading = false;
		}
	}

	editRW(w: RW | null) {
		this.rwForm = w ? { id: w.id, kode: w.kode, ketua: w.ketua } : { id: 0, kode: '', ketua: '' };
		this.rwOpen = true;
	}

	async saveRW(event: SubmitEvent) {
		event.preventDefault();
		this.error = '';
		const res = await api('/api/wilayah/rw', {
			method: 'POST',
			body: JSON.stringify(this.rwForm),
			auth: true,
			fallback: 'Gagal menyimpan RW.',
		});
		if (!res.ok) {
			this.error = res.error;
			return;
		}
		this.rwOpen = false;
		await this.load();
	}

	editRT(t: RT | null) {
		this.rtForm = t
			? { id: t.id, kode: t.kode, rw_id: String(t.rw_id), ketua: t.ketua }
			: { id: 0, kode: '', rw_id: String(this.rws[0]?.id ?? ''), ketua: '' };
		this.rtOpen = true;
	}

	async saveRT(event: SubmitEvent) {
		event.preventDefault();
		this.error = '';
		// rw_id is a string in the form; the API wants an int.
		const payload = { ...this.rtForm, rw_id: Number(this.rtForm.rw_id) };
		const res = await api('/api/wilayah/rt', {
			method: 'POST',
			body: JSON.stringify(payload),
			auth: true,
			fallback: 'Gagal menyimpan RT.',
		});
		if (!res.ok) {
			this.error = res.error;
			return;
		}
		this.rtOpen = false;
		await this.load();
	}

	editDukuh() {
		this.dukuhInput = this.dukuh;
		this.dukuhOpen = true;
	}

	async saveDukuh(event: SubmitEvent) {
		event.preventDefault();
		this.error = '';
		const res = await api('/api/wilayah/dukuh', {
			method: 'POST',
			body: JSON.stringify({ dukuh: this.dukuhInput }),
			auth: true,
			fallback: 'Gagal menyimpan nama kepala dukuh.',
		});
		if (!res.ok) {
			this.error = res.error;
			return;
		}
		this.dukuhOpen = false;
		await this.load();
	}

	confirmDelete(target: DeleteTarget) {
		this.delTarget = target;
		this.delOpen = true;
	}

	async remove() {
		if (!this.delTarget) return;
		const { kind, id } = this.delTarget;
		const path = kind === 'rw' ? `/api/wilayah/rw/${id}` : `/api/wilayah/rt/${id}`;
		const res = await api(path, { method: 'DELETE', auth: true, fallback: 'Gagal menghapus wilayah.' });
		if (!res.ok) {
			this.error = res.error;
			return;
		}
		this.delOpen = false;
		this.delTarget = null;
		await this.load();
	}
}
