<script lang="ts">
	import Modal from '../ui/Modal.svelte';
	import { fmtDate } from '../../lib/format';
	import { Riwayat } from '../../lib/surat/riwayat.svelte';
	import { statusMeta } from '../../lib/admin/surat.svelte';
	import type { Mine } from '../../lib/types';

	interface Props {
		items?: Mine[];
		loading?: boolean;
		nomor?: string;
		onBackToForm?: () => void;
		onChanged?: () => void;
	}

	let { items = $bindable([]), loading = false, nomor = '', onBackToForm, onChanged }: Props = $props();

	const vm = new Riwayat();

	async function cancel() {
		if (await vm.confirm()) await onChanged?.();
	}
</script>

{#if nomor}
	<div class="border border-rule rounded-card p-5 space-y-3 mb-4 bg-paper-2">
		<h2 class="text-xl font-display font-semibold text-ink">
			<i class="fa-solid fa-circle-check text-green mr-2" aria-hidden="true"></i>
			Permohonan terkirim
		</h2>
		<p class="text-base text-ink-2">
			Nomor surat Anda: <strong class="text-ink num">{nomor}</strong>
		</p>
		<p class="text-sm text-muted">
			Silakan hubungi pengurus RT atau balai padukuhan untuk mengambil surat yang sudah
			ditandatangani.
		</p>
		<button type="button" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" onclick={onBackToForm}>
			<i class="fa-solid fa-plus" aria-hidden="true"></i>
			<span>Ajukan surat lain</span>
		</button>
	</div>
{/if}

<section class="space-y-3">
	<div class="space-y-1">
		<h2 class="text-lg font-display font-semibold text-ink">Riwayat permohonan</h2>
		<p class="m-0 text-sm text-muted">
			Permohonan yang dikirim dari perangkat ini. Ketuk kartu untuk melihat detail.
		</p>
	</div>

	{#if loading}
		<p class="text-sm text-muted">Memuat…</p>
	{:else if items.length === 0}
		<div class="border border-rule rounded-card p-5 space-y-3">
			<p class="m-0 text-base text-ink-2">Belum ada permohonan dari perangkat ini.</p>
			<button type="button" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" onclick={onBackToForm}>
				<i class="fa-solid fa-pen-to-square" aria-hidden="true"></i>
				<span>Ajukan surat</span>
			</button>
		</div>
	{/if}

	<ul class="grid gap-3 list-none p-0 m-0">
		{#each items as m (m.id)}
			<li>
				<article class="border border-rule rounded-card bg-paper-2 p-4 space-y-2">
					<div class="flex items-center justify-between gap-2">
						<span class="truncate text-xs text-muted num">{m.nomor}</span>
						<span class="flex shrink-0 items-center gap-2">
							<span class={`${statusMeta(m.status).cls} text-xs`}>{statusMeta(m.status).label}</span>
							<span class="text-xs text-muted num">{fmtDate(m.created_at)}</span>
						</span>
					</div>
					<button
						type="button"
						class="block w-full text-left bg-transparent border-0 p-0 cursor-pointer"
						onclick={() => vm.open(m)}
					>
						<span class="block text-base font-medium text-ink">{m.nama}</span>
						<span class="block text-sm text-ink-2 line-clamp-2">{m.keperluan}</span>
					</button>
					<div class="flex flex-wrap items-center justify-end gap-2 pt-1">
						<div class="flex gap-2">
							<button
								type="button"
								class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5"
								onclick={() => vm.open(m)}
							>
								<i class="fa-solid fa-eye" aria-hidden="true"></i>
								<span>Detail</span>
							</button>
							<button
								type="button"
								class="ed-btn-danger-ghost min-h-11 px-3 text-xs gap-1.5"
								onclick={() => vm.ask(m)}
								disabled={vm.cancelling === m.id}
							>
								<i class="fa-solid fa-trash" aria-hidden="true"></i>
								<span>{vm.cancelling === m.id ? 'Membatalkan…' : 'Batalkan'}</span>
							</button>
						</div>
					</div>
				</article>
			</li>
		{/each}
	</ul>
</section>

<Modal bind:open={vm.detailOpen} title="Detail permohonan">
	{#if vm.detail}
		<dl class="grid gap-3 sm:grid-cols-2 text-sm">
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Nomor</dt>
				<dd class="m-0 text-ink num">{vm.detail.nomor}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Nama</dt>
				<dd class="m-0 text-ink">{vm.detail.nama}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Tempat, tanggal lahir</dt>
				<dd class="m-0 text-ink">{vm.detail.tempat_lahir}, {vm.detail.tanggal_lahir}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Jenis kelamin</dt>
				<dd class="m-0 text-ink">{vm.detail.jenis_kelamin}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Status perkawinan</dt>
				<dd class="m-0 text-ink">{vm.detail.status_perkawinan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Agama</dt>
				<dd class="m-0 text-ink">{vm.detail.agama}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Pendidikan</dt>
				<dd class="m-0 text-ink">{vm.detail.pendidikan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Pekerjaan</dt>
				<dd class="m-0 text-ink">{vm.detail.pekerjaan}</dd>
			</div>
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Alamat</dt>
				<dd class="m-0 text-ink">{vm.detail.alamat}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">No. KK</dt>
				<dd class="m-0 text-ink num">{vm.detail.no_kk || '—'}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">NIK</dt>
				<dd class="m-0 text-ink num">{vm.detail.nik || '—'}</dd>
			</div>
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Keperluan</dt>
				<dd class="m-0 text-ink">{vm.detail.keperluan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Wilayah</dt>
				<dd class="m-0 text-ink">RT {vm.detail.rt} / RW {vm.detail.rw} — {vm.detail.padukuhan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Diajukan</dt>
				<dd class="m-0 text-ink">{fmtDate(vm.detail.created_at)}</dd>
			</div>
		</dl>
	{/if}

	{#snippet footer()}
		<div class="flex flex-wrap justify-end gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => (vm.detailOpen = false)}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Tutup</span>
			</button>
		</div>
	{/snippet}
</Modal>

<Modal bind:open={vm.confirmOpen} title="Batalkan permohonan?">
	{#if vm.confirmTarget}
		<p class="text-base text-ink-2">
			Permohonan <strong class="text-ink num">{vm.confirmTarget.nomor}</strong> atas nama
			<strong class="text-ink">{vm.confirmTarget.nama}</strong> akan dihapus dan tidak bisa
			dikembalikan.
		</p>
	{/if}

	{#snippet footer()}
		<div class="flex flex-wrap justify-end gap-2">
			<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => (vm.confirmOpen = false)}>
				<i class="fa-solid fa-arrow-left" aria-hidden="true"></i>
				<span>Jangan hapus</span>
			</button>
			<button
				type="button"
				class="ed-btn-danger min-h-11 px-4 text-sm gap-2"
				onclick={cancel}
				disabled={vm.cancelling !== null}
			>
				<i class="fa-solid fa-trash" aria-hidden="true"></i>
				<span>{vm.cancelling !== null ? 'Menghapus…' : 'Ya, batalkan'}</span>
			</button>
		</div>
	{/snippet}
</Modal>
