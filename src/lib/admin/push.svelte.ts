import { api } from '../api';

const DAYS = [
	{ iso: 1, label: 'Sen' },
	{ iso: 2, label: 'Sel' },
	{ iso: 3, label: 'Rab' },
	{ iso: 4, label: 'Kam' },
	{ iso: 5, label: 'Jum' },
	{ iso: 6, label: 'Sab' },
	{ iso: 7, label: 'Min' },
];

export const dayOptions = DAYS;

type SubJSON = {
	endpoint: string;
	keys: { p256dh: string; auth: string };
};

/** Admin push subscription + reminder schedule. No markup. */
export class PushSettings {
	days = $state<number[]>([]);
	timeHM = $state('08:00');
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
			const res = await api('/api/push/subscribe', {
				method: 'POST',
				auth: true,
				fallback: 'Gagal menyimpan jadwal notifikasi.',
				body: JSON.stringify({
					endpoint: this.endpoint,
					keys: { p256dh: '', auth: '' },
					days: this.days.join(','),
					time_hm: this.timeHM,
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
