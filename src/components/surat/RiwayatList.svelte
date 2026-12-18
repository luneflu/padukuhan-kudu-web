<script lang="ts">
	import Modal from '../ui/Modal.svelte';
	import { api } from '../../lib/api';
	import { fmtDate } from '../../lib/format';
	import type { Mine } from '../../lib/types';

	interface Props {
		items: Mine[];
		loading?: boolean;
		nomor?: string;
		onBackToForm?: () => void;
		onChanged?: () => void;
	}

	let { items = $bindable([]), loading = false, nomor = '', onBackToForm, onChanged }: Props = $props();

	let cancelling = $state<number | null>(null);
	let confirmTarget = $state<Mine | null>(null);
	let confirmOpen = $state(false);

	async function confirmCancel() {
		if (!confirmTarget) return;
		const id = confirmTarget.id;
		cancelling = id;
		try {
			// 404 means it is already gone — treat as success.
			await api(`/api/surat-pengantar/saya/${id}`, { method: 'DELETE', silent: [404] });
			await onChanged?.();
		} finally {
			cancelling = null;
			confirmOpen = false;
			confirmTarget = null;
		}
	}
</script>

{#if nomor}
	<div class="ed-well p-6 space-y-3">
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

<section class="space-y-4">
	<h2 class="text-lg font-display font-semibold text-ink">Riwayat permohonan</h2>
	<p class="text-sm text-muted">Permohonan yang dikirim dari perangkat ini. Batalkan bila salah isi.</p>

	{#if loading}
		<p class="text-sm text-muted">Memuat…</p>
	{:else if items.length === 0}
		<div class="ed-well p-6 space-y-3">
			<p class="text-base text-ink-2">Belum ada permohonan dari perangkat ini.</p>
			<button type="button" class="ed-btn-primary min-h-11 px-4 text-sm gap-2" onclick={onBackToForm}>
				<i class="fa-solid fa-pen-to-square" aria-hidden="true"></i>
				<span>Ajukan surat</span>
			</button>
		</div>
	{/if}

	<ul class="space-y-2 list-none p-0 m-0">
		{#each items as m (m.id)}
			<li class="ed-well p-4 flex flex-wrap items-center justify-between gap-3">
				<div class="space-y-0.5">
					<p class="text-sm text-ink num">{m.nomor}</p>
					<p class="text-xs text-muted">{m.nama} · {m.keperluan} · {fmtDate(m.created_at)}</p>
				</div>
				<button
					type="button"
					class="ed-btn-danger-ghost min-h-9 px-3 text-xs gap-1.5"
					onclick={() => {
						confirmTarget = m;
						confirmOpen = true;
					}}
					disabled={cancelling === m.id}
				>
					<i class="fa-solid fa-trash" aria-hidden="true"></i>
					<span>{cancelling === m.id ? 'Membatalkan…' : 'Batalkan'}</span>
				</button>
			</li>
		{/each}
	</ul>
</section>

<Modal bind:open={confirmOpen} title="Batalkan permohonan?">
	{#if confirmTarget}
		<p class="text-base text-ink-2">
			Permohonan <strong class="text-ink num">{confirmTarget.nomor}</strong> atas nama
			<strong class="text-ink">{confirmTarget.nama}</strong> akan dihapus dan tidak bisa
			dikembalikan.
		</p>
	{/if}
	<div class="flex flex-wrap justify-end gap-2">
		<button type="button" class="ed-btn-secondary min-h-11 px-4 text-sm gap-2" onclick={() => (confirmOpen = false)}>
			<i class="fa-solid fa-arrow-left" aria-hidden="true"></i>
			<span>Jangan hapus</span>
		</button>
		<button
			type="button"
			class="ed-btn-danger min-h-11 px-4 text-sm gap-2"
			onclick={confirmCancel}
			disabled={cancelling !== null}
		>
			<i class="fa-solid fa-trash" aria-hidden="true"></i>
			<span>{cancelling !== null ? 'Menghapus…' : 'Ya, batalkan'}</span>
		</button>
	</div>
</Modal>
