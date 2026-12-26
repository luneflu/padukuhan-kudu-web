<script lang="ts">
	import { onMount } from 'svelte';
	import InstallPrompt from './InstallPrompt.svelte';
	import { Dashboard } from '../../lib/admin/dashboard.svelte';

	const vm = new Dashboard();
	onMount(() => vm.load());

	// Shortcuts to the daily-use sections. Pengaturan stays in the navbar only.
	// bg tint per icon so the chip colour matches the icon's own palette.
	const tiles = [
		{ href: '/admin/surat-pengantar', label: 'Surat', bg: 'bg-blue-soft' },
		{ href: '/admin/agenda', label: 'Agenda', bg: 'bg-error/10' },
		{ href: '/admin/wilayah', label: 'Wilayah', bg: 'bg-marigold/20' },
		{ href: '/admin/users', label: 'Pengguna', bg: 'bg-blue-soft' },
	];
</script>


<InstallPrompt />

{#if vm.error}
	<p class="ed-alert-error" role="alert">{vm.error}</p>
{/if}

<nav aria-label="Menu cepat" class="mb-6">
	<h2 class="ed-label text-xs text-muted mb-3">Menu cepat</h2>
	<ul class="grid grid-cols-4 gap-2 list-none p-0 m-0">
		{#each tiles as t (t.href)}
			<li>
				<a href={t.href} class="flex flex-col items-center gap-1.5 no-underline group">
					<span
						class={`${t.bg} h-14 w-14 rounded-[14px] flex items-center justify-center border border-rule transition-colors group-hover:border-ink`}
					>
						<img
							src="/icons/{t.label.toLowerCase()}.png"
							alt=""
							width="48"
							height="48"
							class="h-9 w-9 object-contain"
						/>
					</span>
					<span class="text-xs font-medium text-ink leading-tight text-center">{t.label}</span>
				</a>
			</li>
		{/each}
	</ul>
</nav>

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

