<script lang="ts">
	import { onMount } from 'svelte';
	import Modal from '../ui/Modal.svelte';
	import Select from '../ui/Select.svelte';
	import SuratCard from './SuratCard.svelte';
	import { SuratTable, STATUSES, statusMeta } from '../../lib/admin/surat.svelte';
	import type { SuratStatus } from '../../lib/types';
	import { fmtDate } from '../../lib/format';

	const vm = new SuratTable();
	onMount(() => vm.load());

	// Select binds strings; per_page is a number.
	let perPageValue = $state(String(vm.perPage));

	$effect(() => {
		const n = Number(perPageValue);
		if (n !== vm.perPage) void vm.setPerPage(n);
	});

	const perPageOpts = [1, 10, 25, 50, 100].map((n) => ({ value: String(n), label: String(n) }));

	const statusOpts = STATUSES.map((s) => ({ value: s.value, label: s.label, icon: s.icon }));

	// Filter as one Select: 4 chips wrapped and looked cluttered on phones.
	let filterValue = $state(vm.filter);
	$effect(() => {
		if (filterValue !== vm.filter) void vm.setFilter(filterValue as SuratStatus | '');
	});

	const filterOpts = $derived([
		{ value: '', label: `Semua (${vm.meta.total})` },
		...STATUSES.map((s) => ({
			value: s.value,
			label: `${s.label} (${vm.counts[s.value] ?? 0})`,
			icon: s.icon,
		})),
	]);
</script>

<section class="space-y-5">
	<div class="flex items-center gap-2">
		<span class="text-sm text-muted shrink-0">Status</span>
		<div class="w-full sm:w-56">
			<Select bind:value={filterValue} options={filterOpts} label="Saring status surat" />
		</div>
	</div>

	{#if vm.error}<p class="ed-alert-error" role="alert">{vm.error}</p>{/if}

	<ul class="grid gap-3 list-none p-0 m-0 md:hidden">
		{#if vm.loading}
			<li class="ed-well bg-paper-2 px-4 py-8 text-center text-muted">Memuat…</li>
		{:else if vm.items.length === 0}
			<li class="ed-well bg-paper-2 px-4 py-8 text-center text-muted">Belum ada permohonan.</li>
		{:else}
			{#each vm.items as s (s.id)}
				<li>
					<SuratCard
						surat={s}
						onopen={() => vm.open(s)}
						onstatus={(next) => vm.setStatus(s, next)}
					/>
				</li>
			{/each}
		{/if}
	</ul>

	<div class="ed-well overflow-x-auto hidden md:block">
		<table class="w-full text-sm">
			<thead>
				<tr class="border-b border-rule text-left ed-label text-xs text-muted">
					<th class="px-4 py-3 font-medium">Nomor</th>
					<th class="px-4 py-3 font-medium">Nama</th>
					<th class="px-4 py-3 font-medium">Keperluan</th>
					<th class="px-4 py-3 font-medium">Status</th>
					<th class="px-4 py-3 font-medium">Tanggal</th>
					<th class="px-4 py-3 font-medium text-right">Aksi</th>
				</tr>
			</thead>
			<tbody>
				{#if vm.loading}
					<tr><td colspan="6" class="px-4 py-8 text-center text-muted">Memuat…</td></tr>
				{:else if vm.items.length === 0}
					<tr><td colspan="6" class="px-4 py-8 text-center text-muted">Belum ada permohonan.</td></tr>
				{:else}
					{#each vm.items as s (s.id)}
						<tr class="border-b border-rule/60 last:border-0">
							<td class="px-4 py-3 num text-muted">{s.nomor}</td>
							<td class="px-4 py-3 text-ink">{s.nama}</td>
							<td class="px-4 py-3 text-ink-2 max-w-xs truncate">{s.keperluan}</td>
							<td class="px-4 py-3">
								<Select
									value={s.status}
									options={statusOpts}
									label={`Status ${s.nomor}`}
									triggerClass={`${statusMeta(s.status).cls} cursor-pointer whitespace-nowrap text-xs`}
									onchange={(v) => vm.setStatus(s, v as SuratStatus)}
								/>
							</td>
							<td class="px-4 py-3 text-muted">{fmtDate(s.created_at)}</td>
							<td class="px-4 py-3">
								<div class="flex justify-end gap-2">
									<button
										type="button"
										class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5"
										onclick={() => vm.open(s)}
									>
										<i class="fa-solid fa-eye" aria-hidden="true"></i>
										<span>Detail</span>
									</button>
									<a
										href={`/api/surat-pengantar/${s.id}/pdf`}
										class="ed-btn-primary min-h-11 px-3 text-xs gap-1.5"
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

	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-2 text-sm text-muted">
			<span class="shrink-0">Baris</span>
			<div class="w-24">
				<Select bind:value={perPageValue} options={perPageOpts} label="Baris per halaman" />
			</div>
		</div>

		{#if vm.meta.last > 1}
			<nav class="flex items-center gap-1 w-full justify-between sm:w-auto sm:justify-end" aria-label="Navigasi halaman">
				<button
					type="button"
					class="ed-btn-secondary min-h-11 px-3 text-xs"
					onclick={() => vm.go(vm.meta.page - 1)}
					disabled={vm.meta.page <= 1}
					aria-label="Halaman sebelumnya"
				>
					<i class="fa-solid fa-chevron-left" aria-hidden="true"></i>
				</button>

				<!-- One row on phones: numbers would wrap into 2-3 lines. -->
				<span class="num text-sm text-muted sm:hidden">
					Halaman {vm.meta.page} dari {vm.meta.last}
				</span>

				<span class="hidden sm:flex items-center gap-1">
					{#each vm.pages as p, i (i)}
						{#if p === '…'}
							<span class="px-1 text-sm text-muted" aria-hidden="true">…</span>
						{:else}
							<button
								type="button"
								class={p === vm.meta.page ? 'ed-btn-primary min-h-11 px-3 text-xs num' : 'ed-btn-secondary min-h-11 px-3 text-xs num'}
								onclick={() => vm.go(p)}
								aria-current={p === vm.meta.page ? 'page' : undefined}
							>
								{p}
							</button>
						{/if}
					{/each}
				</span>

				<button
					type="button"
					class="ed-btn-secondary min-h-11 px-3 text-xs"
					onclick={() => vm.go(vm.meta.page + 1)}
					disabled={vm.meta.page >= vm.meta.last}
					aria-label="Halaman berikutnya"
				>
					<i class="fa-solid fa-chevron-right" aria-hidden="true"></i>
				</button>
			</nav>
		{/if}
	</div>
</section>

<Modal bind:open={vm.detailOpen} title="Detail permohonan">
	{#if vm.detail}
		<dl class="grid gap-3 sm:grid-cols-2 text-sm">
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Nomor</dt>
				<dd class="text-ink num">{vm.detail.nomor}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Nama</dt>
				<dd class="text-ink">{vm.detail.nama}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Tempat, tanggal lahir</dt>
				<dd class="text-ink">{vm.detail.tempat_lahir}, {vm.detail.tanggal_lahir}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Jenis kelamin</dt>
				<dd class="text-ink">{vm.detail.jenis_kelamin}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Status perkawinan</dt>
				<dd class="text-ink">{vm.detail.status_perkawinan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Agama</dt>
				<dd class="text-ink">{vm.detail.agama}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Pendidikan</dt>
				<dd class="text-ink">{vm.detail.pendidikan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Golongan darah</dt>
				<dd class="text-ink">{vm.detail.golongan_darah}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Pekerjaan</dt>
				<dd class="text-ink">{vm.detail.pekerjaan}</dd>
			</div>
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Alamat</dt>
				<dd class="text-ink">{vm.detail.alamat}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">No. KK</dt>
				<dd class="text-ink num">{vm.mask(vm.detail.no_kk)}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">NIK</dt>
				<dd class="text-ink num">{vm.mask(vm.detail.nik)}</dd>
			</div>
			<div class="sm:col-span-2">
				<dt class="ed-label text-xs text-muted">Keperluan</dt>
				<dd class="text-ink">{vm.detail.keperluan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Wilayah</dt>
				<dd class="text-ink">RT {vm.detail.rt} / RW {vm.detail.rw} — {vm.detail.padukuhan}</dd>
			</div>
			<div>
				<dt class="ed-label text-xs text-muted">Diajukan</dt>
				<dd class="text-ink">{fmtDate(vm.detail.created_at)}</dd>
			</div>
		</dl>
	{/if}

	{#snippet footer()}
		<div class="flex flex-wrap justify-between gap-2">
			<button
				type="button"
				class="ed-btn-danger-ghost min-h-11 px-4 text-sm gap-2"
				onclick={() => vm.confirmDelete()}
			>
				<i class="fa-solid fa-trash" aria-hidden="true"></i>
				<span>Hapus</span>
			</button>
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
				onclick={() => (vm.detailOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Tutup</span>
			</button>
		</div>
	{/snippet}
</Modal>

<Modal bind:open={vm.deleteOpen} title="Hapus permohonan">
	<p class="text-sm text-ink-2">
		Hapus permohonan <strong class="text-ink">{vm.detail?.nomor}</strong> atas nama
		<strong class="text-ink">{vm.detail?.nama}</strong>?
	</p>

	{#snippet footer()}
		<div class="flex flex-wrap justify-end gap-2">
			<button
				type="button"
				class="ed-btn-secondary min-h-11 px-4 text-sm gap-2"
				onclick={() => (vm.deleteOpen = false)}
			>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Batal</span>
			</button>
			<button
				type="button"
				class="ed-btn-danger min-h-11 px-4 text-sm gap-2"
				onclick={() => vm.remove()}
				disabled={vm.deleting}
			>
				<i class="fa-solid fa-trash" aria-hidden="true"></i>
				<span>{vm.deleting ? 'Menghapus…' : 'Hapus'}</span>
			</button>
		</div>
	{/snippet}
</Modal>
