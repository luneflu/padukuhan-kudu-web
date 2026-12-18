import { api } from '../api';
import { useDraft } from '../draft';
import type { Mine } from '../types';

const DRAFT_KEY = 'surat-pengantar-draft';

export type SuratFields = Record<string, string>;

function blankFields(): SuratFields {
	return {
		rt: '',
		rw: '',
		padukuhan: 'Kudu',
		desa: 'Kudu',
		kecamatan: 'Tanjungsari',
		kabupaten: 'Gunungkidul',
		agama: 'Islam',
		nama: '',
		tempat_lahir: '',
		tanggal_lahir: '',
		jenis_kelamin: 'Laki-laki',
		status_perkawinan: 'Belum Kawin',
		pendidikan: 'SLTA',
		golongan_darah: '-',
		pekerjaan: '',
		alamat: '',
		no_kk: '',
		nik: '',
		keperluan: '',
		website: '',
	};
}

/** Form state, draft autosave, submit and riwayat loading for the public form. */
export class SuratForm {
	form = $state<SuratFields>(blankFields());
	sending = $state(false);
	error = $state('');
	nomor = $state('');
	tab = $state<'form' | 'riwayat'>('form');

	mine = $state<Mine[]>([]);
	mineLoading = $state(true);

	private start = Date.now();
	private draft = useDraft(DRAFT_KEY, () => this.form);
	private timer: ReturnType<typeof setTimeout> | undefined;

	/** Call from a $effect; debounces the draft write. */
	scheduleSave() {
		clearTimeout(this.timer);
		this.timer = setTimeout(() => this.draft.save(), 400);
	}

	loadDraft() {
		this.draft.load();
	}

	async loadMine() {
		this.mineLoading = true;
		try {
			const res = await api<{ data: Mine[] }>('/api/surat-pengantar/saya');
			this.mine = res.data?.data ?? [];
		} finally {
			this.mineLoading = false;
		}
	}

	async submit(event: SubmitEvent) {
		event.preventDefault();
		this.error = '';
		this.sending = true;
		try {
			const res = await api<{ nomor: string }>('/api/surat-pengantar', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'X-Form-Start': String(this.start),
				},
				body: JSON.stringify(this.form),
				fallback: 'Permohonan gagal dikirim. Periksa koneksi internet lalu coba lagi.',
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.nomor = res.data?.nomor ?? '';
			this.draft.clear();
			await this.loadMine();
			this.tab = 'riwayat';
			window.scrollTo({ top: 0, behavior: 'smooth' });
		} finally {
			this.sending = false;
		}
	}

	backToForm() {
		this.nomor = '';
		this.tab = 'form';
	}

	openRiwayatFromUrl() {
		if (new URLSearchParams(location.search).get('tab') === 'riwayat') this.tab = 'riwayat';
	}
}
