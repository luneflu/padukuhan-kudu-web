<script lang="ts">
	import { onMount } from 'svelte';
	import Select from './admin/Select.svelte';
	import BirthDateInput from './BirthDateInput.svelte';

	const start = Date.now();

	type Mine = { id: number; nomor: string; nama: string; keperluan: string; created_at: string };

	let mine = $state<Mine[]>([]);
	let mineLoading = $state(true);
	let cancelling = $state<number | null>(null);

	const fmtDate = (v: string) =>
		new Date(v).toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });

	async function loadMine() {
		mineLoading = true;
		try {
			const res = await fetch('/api/surat-pengantar/saya');
			if (res.ok) mine = (await res.json()).data ?? [];
		} finally {
			mineLoading = false;
		}
	}

	async function cancel(id: number) {
		cancelling = id;
		try {
			const res = await fetch(`/api/surat-pengantar/saya/${id}`, { method: 'DELETE' });
			if (res.ok || res.status === 404) await loadMine();
		} finally {
			cancelling = null;
		}
	}

	onMount(loadMine);

	let form = $state({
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
	});

	let sending = $state(false);
	let error = $state('');
	let nomor = $state('');

	const opts = {
		jk: [
			{ value: 'Laki-laki', label: 'Laki-laki' },
			{ value: 'Perempuan', label: 'Perempuan' },
		],
		status: [
			{ value: 'Belum Kawin', label: 'Belum Kawin' },
			{ value: 'Kawin', label: 'Kawin' },
			{ value: 'Cerai Hidup', label: 'Cerai Hidup' },
			{ value: 'Cerai Mati', label: 'Cerai Mati' },
		],
		agama: [
			{ value: 'Islam', label: 'Islam' },
			{ value: 'Kristen', label: 'Kristen' },
			{ value: 'Katholik', label: 'Katholik' },
			{ value: 'Hindu', label: 'Hindu' },
			{ value: 'Budha', label: 'Budha' },
			{ value: 'Penghayat Kepercayaan', label: 'Penghayat Kepercayaan' },
		],
		pendidikan: [
			{ value: 'SD', label: 'SD' },
			{ value: 'SLTP', label: 'SLTP' },
			{ value: 'SLTA', label: 'SLTA' },
			{ value: 'Diploma', label: 'Diploma' },
			{ value: 'S1', label: 'S1' },
			{ value: 'S2', label: 'S2' },
			{ value: 'S3', label: 'S3' },
		],
		darah: [
			{ value: '-', label: 'Tidak tahu' },
			{ value: 'A', label: 'A' },
			{ value: 'B', label: 'B' },
			{ value: 'AB', label: 'AB' },
			{ value: 'O', label: 'O' },
		],
	};

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		sending = true;
		try {
			const res = await fetch('/api/surat-pengantar', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'X-Form-Start': String(start),
				},
				body: JSON.stringify(form),
			});
			const body = await res.json().catch(() => ({}));
			if (!res.ok) {
				error = body.error ?? 'Gagal mengirim permohonan';
				return;
			}
			nomor = body.nomor ?? '';
			await loadMine();
			window.scrollTo({ top: 0, behavior: 'smooth' });
		} finally {
			sending = false;
		}
	}
</script>

{#if nomor}
	<div class="ed-well p-6 space-y-3">
		<h2 class="text-xl font-display font-semibold text-ink">
			<i class="fa-solid fa-circle-check text-green mr-2" aria-hidden="true"></i>
			Permohonan terkirim
		</h2>
		<p class="text-sm text-ink-2">
			Nomor surat Anda: <strong class="text-ink num">{nomor}</strong>
		</p>
		<p class="text-sm text-muted">
			Silakan hubungi pengurus RT atau balai padukuhan untuk mengambil surat yang sudah ditandatangani.
		</p>
		<div class="flex flex-wrap gap-2">
			<a href="/" class="ed-btn-secondary min-h-10 px-4 text-sm gap-2 inline-flex">
				<i class="fa-solid fa-arrow-left" aria-hidden="true"></i>
				<span>Kembali ke beranda</span>
			</a>
			<button
				type="button"
				class="ed-btn-primary min-h-10 px-4 text-sm gap-2"
				onclick={() => (nomor = '')}
			>
				<i class="fa-solid fa-plus" aria-hidden="true"></i>
				<span>Ajukan surat lain</span>
			</button>
		</div>
	</div>
{:else}
	<form onsubmit={submit} class="space-y-8">
		{#if error}
			<p class="ed-alert-error" role="alert">{error}</p>
		{/if}

		<fieldset class="space-y-4">
			<legend class="ed-label text-xs text-muted uppercase tracking-wide">Wilayah</legend>
			<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
				<label class="block">
					<span class="ed-label text-xs text-muted">RT</span>
					<input bind:value={form.rt} required class="ed-input w-full mt-1" />
				</label>
				<label class="block">
					<span class="ed-label text-xs text-muted">RW</span>
					<input bind:value={form.rw} required class="ed-input w-full mt-1" />
				</label>
			</div>
		</fieldset>

		<fieldset class="space-y-4">
			<legend class="ed-label text-xs text-muted uppercase tracking-wide">Data pemohon</legend>
			<div class="grid gap-4 sm:grid-cols-2">
				<label class="block sm:col-span-2">
					<span class="ed-label text-xs text-muted">Nama</span>
					<input bind:value={form.nama} required class="ed-input w-full mt-1" />
				</label>
				<label class="block">
					<span class="ed-label text-xs text-muted">Tempat lahir</span>
					<input bind:value={form.tempat_lahir} required class="ed-input w-full mt-1" />
				</label>
				<div class="block">
					<span class="ed-label text-xs text-muted">Tanggal lahir</span>
					<div class="mt-1"><BirthDateInput bind:value={form.tanggal_lahir} label="Tanggal lahir" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-xs text-muted">Jenis kelamin</span>
					<div class="mt-1"><Select bind:value={form.jenis_kelamin} options={opts.jk} label="Jenis kelamin" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-xs text-muted">Status perkawinan</span>
					<div class="mt-1"><Select bind:value={form.status_perkawinan} options={opts.status} label="Status perkawinan" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-xs text-muted">Agama</span>
					<div class="mt-1"><Select bind:value={form.agama} options={opts.agama} label="Agama" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-xs text-muted">Pendidikan</span>
					<div class="mt-1"><Select bind:value={form.pendidikan} options={opts.pendidikan} label="Pendidikan" /></div>
				</div>
				<div class="block">
					<span class="ed-label text-xs text-muted">Golongan darah</span>
					<div class="mt-1"><Select bind:value={form.golongan_darah} options={opts.darah} label="Golongan darah" /></div>
				</div>
				<label class="block">
					<span class="ed-label text-xs text-muted">Pekerjaan</span>
					<input bind:value={form.pekerjaan} required class="ed-input w-full mt-1" />
				</label>
				<label class="block sm:col-span-2">
					<span class="ed-label text-xs text-muted">Alamat</span>
					<textarea bind:value={form.alamat} required rows="3" class="ed-input ed-textarea w-full mt-1"></textarea>
				</label>
				<label class="block">
					<span class="ed-label text-xs text-muted">No. KK</span>
					<input
						bind:value={form.no_kk}
						required
						inputmode="numeric"
						maxlength="16"
						placeholder="16 digit"
						class="ed-input w-full mt-1 num"
					/>
				</label>
				<label class="block">
					<span class="ed-label text-xs text-muted">NIK</span>
					<input
						bind:value={form.nik}
						required
						inputmode="numeric"
						maxlength="16"
						placeholder="16 digit"
						class="ed-input w-full mt-1 num"
					/>
				</label>
				<label class="block sm:col-span-2">
					<span class="ed-label text-xs text-muted">Keperluan</span>
					<textarea bind:value={form.keperluan} required rows="3" class="ed-input ed-textarea w-full mt-1"></textarea>
				</label>
			</div>
		</fieldset>

		<!-- honeypot -->
		<div class="hidden" aria-hidden="true">
			<label>Website <input bind:value={form.website} tabindex="-1" autocomplete="off" /></label>
		</div>

		<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-rule">
			<p class="text-xs text-muted ed-label">
				<i class="fa-solid fa-lock mr-1" aria-hidden="true"></i>
				Data hanya dipakai untuk pembuatan surat.
			</p>
			<button type="submit" class="ed-btn-primary min-h-10 px-5 text-sm gap-2" disabled={sending}>
				<i class="fa-solid fa-paper-plane" aria-hidden="true"></i>
				<span>{sending ? 'Mengirim…' : 'Kirim permohonan'}</span>
			</button>
		</div>
	</form>
{/if}

{#if mine.length > 0}
	<section class="mt-10 pt-6 border-t border-rule space-y-4">
		<h2 class="text-lg font-display font-semibold text-ink">Permohonan saya</h2>
		<p class="text-xs text-muted">
			Permohonan yang dikirim dari perangkat ini. Batalkan bila salah isi.
		</p>
		<ul class="space-y-2 list-none p-0 m-0">
			{#each mine as m (m.id)}
				<li class="ed-well p-4 flex flex-wrap items-center justify-between gap-3">
					<div class="space-y-0.5">
						<p class="text-sm text-ink num">{m.nomor}</p>
						<p class="text-xs text-muted">
							{m.nama} · {m.keperluan} · {fmtDate(m.created_at)}
						</p>
					</div>
					<button
						type="button"
						class="ed-btn-danger-ghost min-h-9 px-3 text-xs gap-1.5"
						onclick={() => cancel(m.id)}
						disabled={cancelling === m.id}
					>
						<i class="fa-solid fa-trash" aria-hidden="true"></i>
						<span>{cancelling === m.id ? 'Membatalkan…' : 'Batalkan'}</span>
					</button>
				</li>
			{/each}
		</ul>
	</section>
{/if}
