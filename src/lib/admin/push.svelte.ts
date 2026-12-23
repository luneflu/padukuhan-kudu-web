import { api } from '../api';

const DAYS = [
	{ iso: 1, label: 'Senin' },
	{ iso: 2, label: 'Selasa' },
	{ iso: 3, label: 'Rabu' },
	{ iso: 4, label: 'Kamis' },
	{ iso: 5, label: 'Jumat' },
	{ iso: 6, label: 'Sabtu' },
	{ iso: 7, label: 'Minggu' },
];

export const dayOptions = DAYS;

/** Quick picks; "custom" keeps whatever the user toggled. */
export const presets = [
	{ value: 'all', label: 'Setiap hari', days: [1, 2, 3, 4, 5, 6, 7] },
	{ value: 'work', label: 'Hari kerja', days: [1, 2, 3, 4, 5] },
	{ value: 'weekend', label: 'Akhir pekan', days: [6, 7] },
	{ value: 'custom', label: 'Pilih sendiri', days: [] },
] as const;

type SubJSON = {
	endpoint: string;
	keys: { p256dh: string; auth: string };
};

/** Admin push subscription + reminder schedule. No markup. */
export class PushSettings {
	days = $state<number[]>([]);
	timeHM = $state('08:00');
	endHM = $state('17:00');
	enabled = $state(false);
	supported = $state(true);
	busy = $state(false);
	error = $state('');
	info = $state('');

	private endpoint = $state('');

	/** Reads the current subscription state from the browser. */
	async load() {
		if (!('serviceWorker' in navigator) || !('PushManager' in window)) {
			this.supported = false;
			return;
		}
		try {
			const reg = await navigator.serviceWorker.ready;
			const sub = await reg.pushManager.getSubscription();
			if (!sub) return;

			this.endpoint = sub.endpoint;
			// The schedule itself lives server side; ask for it back.
			this.enabled = true;
		} catch {
			this.supported = false;
		}
	}

	toggleDay(iso: number) {
		this.days = this.days.includes(iso) ? this.days.filter((d) => d !== iso) : [...this.days, iso].sort();
	}

	/** Preset matching the current day set, or "custom". */
	get preset(): string {
		const key = this.days.join(',');
		const hit = presets.find((p) => p.value !== 'custom' && p.days.join(',') === key);
		return hit?.value ?? 'custom';
	}

	applyPreset(value: string) {
		const p = presets.find((x) => x.value === value);
		if (!p) return;
		if (p.value === 'custom') return;
		this.days = [...p.days];
	}

	/** "Senin–Jumat, 08.00–17.00 WIB" for the summary card. */
	get summary(): string {
		const names: Record<number, string> = {
			1: 'Senin', 2: 'Selasa', 3: 'Rabu', 4: 'Kamis', 5: 'Jumat', 6: 'Sabtu', 7: 'Minggu',
		};
		let dayText = 'Setiap hari';
		if (this.days.length === 0) {
			dayText = 'Tidak ada hari dipilih — notifikasi tidak akan dikirim';
		} else if (this.days.join(',') === '1,2,3,4,5') {
			dayText = 'Setiap hari kerja';
		} else if (this.days.join(',') === '6,7') {
			dayText = 'Setiap akhir pekan';
		} else if (this.days.length === 7) {
			dayText = 'Setiap hari';
		} else {
			dayText = this.days.map((d) => names[d]).join(', ');
		}
		const tz = Intl.DateTimeFormat().resolvedOptions().timeZone === 'Asia/Jakarta' ? 'WIB' : '';
		return `${dayText}, pukul ${this.timeHM}–${this.endHM} ${tz}`.trim();
	}

	get rangeInvalid(): boolean {
		return this.endHM <= this.timeHM;
	}

	async enable() {
		this.error = '';
		this.info = '';
		this.busy = true;
		try {
			const permission = await Notification.requestPermission();
			if (permission !== 'granted') {
				this.error = 'Izin notifikasi ditolak. Ubah lewat pengaturan browser.';
				return;
			}

			const keyRes = await api<{ public_key: string }>('/api/push/key', { auth: true });
			if (!keyRes.ok || !keyRes.data?.public_key) {
				this.error = keyRes.error || 'Server belum menyiapkan kunci notifikasi.';
				return;
			}

			const reg = await navigator.serviceWorker.ready;
			const existing = await reg.pushManager.getSubscription();
			const sub =
				existing ??
				(await reg.pushManager.subscribe({
					userVisibleOnly: true,
					applicationServerKey: urlBase64ToUint8Array(keyRes.data.public_key) as BufferSource,
				}));

			const json = sub.toJSON() as SubJSON;
			this.endpoint = sub.endpoint;

			const res = await api('/api/push/subscribe', {
				method: 'POST',
				auth: true,
				fallback: 'Gagal menyimpan langganan notifikasi.',
				body: JSON.stringify({
					endpoint: json.endpoint,
					keys: json.keys,
					days: this.days.join(','),
					time_hm: this.timeHM,
					end_hm: this.endHM,
					tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
					enabled: true,
				}),
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.enabled = true;
			this.info = 'Notifikasi aktif.';
		} finally {
			this.busy = false;
		}
	}

	async saveSchedule() {
		if (!this.endpoint) return;
		this.error = '';
		this.info = '';
		this.busy = true;
		try {
			// Resend the real keys so a missing server row can be re-created.
			const reg = await navigator.serviceWorker.ready;
			const sub = await reg.pushManager.getSubscription();
			const keys = (sub?.toJSON() as SubJSON | undefined)?.keys ?? { p256dh: '', auth: '' };

			const res = await api('/api/push/subscribe', {
				method: 'POST',
				auth: true,
				fallback: 'Gagal menyimpan jadwal notifikasi.',
				body: JSON.stringify({
					endpoint: this.endpoint,
					keys,
					days: this.days.join(','),
					time_hm: this.timeHM,
					end_hm: this.endHM,
					tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
					enabled: this.enabled,
				}),
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.info = 'Jadwal notifikasi disimpan.';
		} finally {
			this.busy = false;
		}
	}

	async sendTest() {
		if (!this.endpoint) return;
		this.error = '';
		this.info = '';
		this.busy = true;
		try {
			const res = await api('/api/push/test', {
				method: 'POST',
				auth: true,
				fallback: 'Notifikasi uji gagal dikirim.',
				body: JSON.stringify({ endpoint: this.endpoint }),
			});
			if (!res.ok) {
				this.error = res.error;
				return;
			}
			this.info = 'Notifikasi uji dikirim.';
		} finally {
			this.busy = false;
		}
	}

	async disable() {
		if (!this.endpoint) return;
		this.error = '';
		this.info = '';
		this.busy = true;
		try {
			const reg = await navigator.serviceWorker.ready;
			const sub = await reg.pushManager.getSubscription();
			await sub?.unsubscribe();

			await api('/api/push/subscribe', {
				method: 'DELETE',
				auth: true,
				silent: [404],
				body: JSON.stringify({ endpoint: this.endpoint }),
			});
			this.endpoint = '';
			this.enabled = false;
			this.info = 'Notifikasi dimatikan.';
		} finally {
			this.busy = false;
		}
	}
}

/** VAPID keys are base64url; PushManager wants bytes. */
function urlBase64ToUint8Array(base64String: string): Uint8Array {
	const padding = '='.repeat((4 - (base64String.length % 4)) % 4);
	const base64 = (base64String + padding).replace(/-/g, '+').replace(/_/g, '/');
	const raw = atob(base64);
	const out = new Uint8Array(raw.length);
	for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i);
	return out;
}
