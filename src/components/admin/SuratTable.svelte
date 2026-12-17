<script lang="ts">
	import { onMount } from 'svelte';
	import { navigate } from 'astro:transitions/client';
	import Modal from './Modal.svelte';

	type Surat = {
		id: number;
		nomor: string;
		rt: string;
		rw: string;
		padukuhan: string;
		desa: string;
		kecamatan: string;
		kabupaten: string;
		nama: string;
		tempat_lahir: string;
		tanggal_lahir: string;
		jenis_kelamin: string;
		status_perkawinan: string;
		agama: string;
		pendidikan: string;
		golongan_darah: string;
		pekerjaan: string;
		alamat: string;
		no_kk: string;
		nik: string;
		keperluan: string;
		created_at: string;
	};

	let items = $state<Surat[]>([]);
	let loading = $state(true);
	let error = $state('');

	let detailOpen = $state(false);
	let detail = $state<Surat | null>(null);
	let deleteOpen = $state(false);
	let deleting = $state(false);

	const api = (path: string, init?: RequestInit) =>
		fetch(path, { credentials: 'include', headers: { 'Content-Type': 'application/json' }, ...init });

	async function load() {
		loading = true;
		error = '';
		try {
			const res = await api('/api/surat-pengantar');
			if (res.status === 401) return void (await navigate('/admin/login'));
			if (!res.ok) {
				error = 'Gagal memuat data';
				return;
			}
			items = (await res.json()).data ?? [];
		} finally {
			loading = false;
		}
	}

	function openDetail(s: Surat) {
		detail = s;
		detailOpen = true;
	}

	async function confirmDelete() {
		if (!detail) return;
		deleting = true;
		try {
			const res = await api(`/api/surat-pengantar/${detail.id}`, { method: 'DELETE' });
			if (!res.ok) {
				error = 'Gagal menghapus';
				return;
			}
			deleteOpen = false;
			detailOpen = false;
			await load();
		} finally {
			deleting = false;
		}
	}

	const mask = (v: string) => (v ? v.slice(0, 4) + '••••••••' + v.slice(-4) : '—');
	const fmtDate = (v: string) =>
		new Date(v).toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });

	onMount(load);
</script>

<section class="space-y-5">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<h2 class="text-xl font-display font-semibold text-ink">Surat pengantar</h2>
		<span class="text-sm text-muted ed-label">{items.length} permohonan</span>
	</div>

	{#if error}<p class="ed-alert-error" role="alert">{error}</p>{/if}

	<div class="ed-well overflow-x-auto">
		<table class="w-full text-sm">
			<thead>
				<tr class="border-b border-rule text-left ed-label text-xs text-muted">
					<th class="px-4 py-3 font-medium">Nomor</th>
					<th class="px-4 py-3 font-medium">Nama</th>
					<th class="px-4 py-3 font-medium">Keperluan</th>
					<th class="px-4 py-3 font-medium">Tanggal</th>
					<th class="px-4 py-3 font-medium text-right">Aksi</th>
				</tr>
			</thead>
			<tbody>
				{#if loading}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Memuat…</td></tr>
				{:else if items.length === 0}
					<tr><td colspan="5" class="px-4 py-8 text-center text-muted">Belum ada permohonan.</td></tr>
				{:else}
					{#each items as s (s.id)}
						<tr class="border-b border-rule/60 last:border-0">
							<td class="px-4 py-3 num text-muted">{s.nomor}</td>
							<td class="px-4 py-3 text-ink">{s.nama}</td>
							<td class="px-4 py-3 text-ink-2 max-w-xs truncate">{s.keperluan}</td>
							<td class="px-4 py-3 text-muted">{fmtDate(s.created_at)}</td>
							<td class="px-4 py-3">
								<div class="flex justify-end gap-2">
									<button
										type="button"
										class="ed-btn-secondary min-h-9 px-3 text-xs gap-1.5"
										onclick={() => openDetail(s)}
									>
										<i class="fa-solid fa-eye" aria-hidden="true"></i>
										<span>Detail</span>
									</button>
									<a
										href={`/api/surat-pengantar/${s.id}/pdf`}
										class="ed-btn-primary min-h-9 px-3 text-xs gap-1.5"
									>
										<i class="fa-solid fa-file-pdf" aria-hidden="true"></i>
										<span>PDF</span>
									</a>
								</div>
							</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>
</section>

<Modal bind:open={detailOpen} title="Detail permohonan">
	{#if detail}
		<dl class="grid gap-3 sm:grid-cols-2 text-sm">
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Nomor</dt>
				<dd class="text-ink num">{detail.nomor}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Nama</dt>
				<dd class="text-ink">{detail.nama}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Tempat, tanggal lahir</dt>
				<dd class="text-ink">{detail.tempat_lahir}, {detail.tanggal_lahir}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Jenis kelamin</dt>
				<dd class="text-ink">{detail.jenis_kelamin}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Status perkawinan</dt>
				<dd class="text-ink">{detail.status_perkawinan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Agama</dt>
				<dd class="text-ink">{detail.agama}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Pendidikan</dt>
				<dd class="text-ink">{detail.pendidikan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Golongan darah</dt>
				<dd class="text-ink">{detail.golongan_darah}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Pekerjaan</dt>
				<dd class="text-ink">{detail.pekerjaan}</dd>
			</div>
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Alamat</dt>
				<dd class="text-ink">{detail.alamat}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">No. KK</dt>
				<dd class="text-ink num">{mask(detail.no_kk)}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">NIK</dt>
				<dd class="text-ink num">{mask(detail.nik)}</dd>
			</div>
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Keperluan</dt>
				<dd class="text-ink">{detail.keperluan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Wilayah</dt>
				<dd class="text-ink">RT {detail.rt} / RW {detail.rw} — {detail.padukuhan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Diajukan</dt>
				<dd class="text-ink">{fmtDate(detail.created_at)}</dd>
			</div>
		</dl>

		<div class="flex flex-wrap justify-between gap-2 pt-2">
			<button
				type="button"
				class="ed-btn-danger-ghost min-h-10 px-4 text-sm gap-2"
				onclick={() => (deleteOpen = true)}
			>
				<i class="fa-solid fa-trash" aria-hidden="true"></i>
				<span>Hapus</span>
			</button>
			<div class="flex gap-2">
				<button
					type="button"
					class="ed-btn-secondary min-h-10 px-4 text-sm gap-2"
					onclick={() => (detailOpen = false)}
				>
					<i class="fa-solid fa-xmark" aria-hidden="true"></i>
					<span>Tutup</span>
				</button>
				<!-- <a
					href={`/api/surat-pengantar/${detail.id}/pdf`}
					class="ed-btn-primary min-h-10 px-4 text-sm gap-2"
				>
					<i class="fa-solid fa-file-pdf" aria-hidden="true"></i>
					<span>Unduh PDF</span>
				</a> -->
			</div>
		</div>
	{/if}
</Modal>

<Modal bind:open={deleteOpen} title="Hapus permohonan">
	<p class="text-sm text-ink-2">
		Hapus permohonan <strong class="text-ink">{detail?.nomor}</strong> atas nama
		<strong class="text-ink">{detail?.nama}</strong>?
	</p>
	<div class="flex flex-wrap justify-end gap-2">
		<button
			type="button"
			class="ed-btn-secondary min-h-10 px-4 text-sm gap-2"
			onclick={() => (deleteOpen = false)}
		>
			<i class="fa-solid fa-xmark" aria-hidden="true"></i>
			<span>Batal</span>
		</button>
		<button
			type="button"
			class="ed-btn-danger min-h-10 px-4 text-sm gap-2"
			onclick={confirmDelete}
			disabled={deleting}
		>
			<i class="fa-solid fa-trash" aria-hidden="true"></i>
			<span>{deleting ? 'Menghapus…' : 'Hapus'}</span>
		</button>
	</div>
</Modal>
