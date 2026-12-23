<script lang="ts">
	import { onMount } from 'svelte';
	import InstallPrompt from './InstallPrompt.svelte';
	import { Dashboard } from '../../lib/admin/dashboard.svelte';
	import { statusMeta } from '../../lib/admin/surat.svelte';
	import { fmtDate } from '../../lib/format';

	const vm = new Dashboard();
	onMount(() => vm.load());
</script>


<InstallPrompt />

{#if vm.error}
	<p class="ed-alert-error" role="alert">{vm.error}</p>
{/if}

<a
	href="/admin/surat-pengantar"
	class="ed-well block p-5 sm:p-6 no-underline hover:border-accent transition-colors"
>
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div class="space-y-1">
			<p class="ed-label text-xs text-muted">Perlu ditindaklanjuti</p>
			<p class="text-4xl font-display font-semibold text-ink num">{vm.loading ? '—' : vm.perlu}</p>
			<p class="text-sm text-ink-2">Permohonan surat berstatus menunggu.</p>
		</div>
		<span class="ed-btn-primary min-h-11 px-4 text-sm gap-2">
			<i class="fa-solid fa-envelope-open-text" aria-hidden="true"></i>
			<span>Lihat surat</span>
		</span>
	</div>
</a>

<div class="grid gap-6 sm:grid-cols-2 mt-6">
	<section class="ed-well p-5 space-y-3">
		<div class="flex items-center justify-between gap-2">
			<h2 class="ed-label text-xs text-muted">Permohonan terbaru</h2>
			<a href="/admin/surat-pengantar" class="text-sm text-accent">Semua</a>
		</div>
		{#if vm.loading}
			<p class="text-sm text-muted">Memuat…</p>
		{:else if vm.recent.length === 0}
			<p class="text-sm text-muted">Belum ada permohonan.</p>
		{:else}
			<ul class="space-y-2 list-none p-0 m-0">
				{#each vm.recent as s (s.id)}
					<li class="flex flex-wrap items-baseline justify-between gap-2 border-b border-rule/60 pb-2 last:border-0 last:pb-0">
						<span class="min-w-0">
							<span class="block text-sm text-ink truncate">{s.nama}</span>
							<span class="block text-xs text-muted truncate">{s.keperluan}</span>
						</span>
						<span class="shrink-0 text-right space-y-1">
							<span class={`${statusMeta(s.status).cls} block text-xs`}>{statusMeta(s.status).label}</span>
							<span class="block text-xs text-muted">{fmtDate(s.created_at)}</span>
						</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section class="ed-well p-5 space-y-3">
		<div class="flex items-center justify-between gap-2">
			<h2 class="ed-label text-xs text-muted">Agenda terdekat</h2>
			<a href="/admin/agenda" class="text-sm text-accent">Kelola</a>
		</div>
		{#if vm.loading}
			<p class="text-sm text-muted">Memuat…</p>
		{:else if vm.agenda.length === 0}
			<p class="text-sm text-muted">Belum ada agenda mendatang.</p>
		{:else}
			<ul class="space-y-2 list-none p-0 m-0">
				{#each vm.agenda as a (a.id)}
					<li class="border-b border-rule/60 pb-2 last:border-0 last:pb-0">
						<span class="block text-sm text-ink">{a.judul}</span>
						<span class="block text-xs text-muted num">{vm.when(a)}{a.lokasi ? ` · ${a.lokasi}` : ''}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>

