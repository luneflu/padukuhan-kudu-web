<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '../../lib/api';
	import type { User } from '../../lib/types';
	import InstallPrompt from './InstallPrompt.svelte';

	let totalUsers = $state<number | null>(null);
	let error = $state('');

	onMount(async () => {
		const res = await api<{ data: User[] }>('/api/users', { auth: true, fallback: 'Gagal memuat data.' });
		if (!res.ok) {
			error = res.error;
			return;
		}
		totalUsers = res.data?.data?.length ?? 0;
	});
</script>

<InstallPrompt />

{#if error}
	<p class="ed-alert-error mb-6" role="alert">{error}</p>
{/if}

<div class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
	<div class="ed-well p-5 space-y-1">
		<p class="ed-label text-xs text-muted">Total pengguna</p>
		<p class="text-3xl font-display font-semibold text-ink num">{totalUsers ?? '—'}</p>
		<p class="text-sm text-ink-2">Akun aktif di panel admin.</p>
	</div>
	<a href="/admin/users" class="ed-well block p-5 space-y-1 no-underline hover:border-accent transition-colors">
		<p class="ed-label text-xs text-muted">Kelola pengguna</p>
		<p class="text-base text-ink">Tambah, ubah, atau hapus akun</p>
	</a>
</div>
